package logger

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	glogger "gorm.io/gorm/logger"
)

// TestLevelFromEnv 校验日志级别的环境变量解析（大小写、别名、非法值回落）。
func TestLevelFromEnv(t *testing.T) {
	cases := map[string]slog.Level{
		"debug":   slog.LevelDebug,
		"DEBUG":   slog.LevelDebug,
		" info ":  slog.LevelInfo,
		"warning": slog.LevelWarn,
		"Warn":    slog.LevelWarn,
		"error":   slog.LevelError,
		"":        slog.LevelInfo, // 缺省用传入默认值
		"bogus":   slog.LevelInfo,
	}
	for raw, want := range cases {
		t.Setenv("LOG_LEVEL", raw)
		if got := LevelFromEnv("LOG_LEVEL", slog.LevelInfo); got != want {
			t.Fatalf("LOG_LEVEL=%q 解析为 %v, want %v", raw, got, want)
		}
	}
}

// TestEnvTrue 校验布尔型开关的宽松写法。
func TestEnvTrue(t *testing.T) {
	trues := []string{"1", "true", "TRUE", "yes", "on", " true "}
	for _, v := range trues {
		t.Setenv("PROBE", v)
		if !EnvTrue("PROBE") {
			t.Fatalf("%q 应判定为真", v)
		}
	}
	falses := []string{"", "0", "false", "no", "off", "bogus"}
	for _, v := range falses {
		t.Setenv("PROBE", v)
		if EnvTrue("PROBE") {
			t.Fatalf("%q 应判定为假", v)
		}
	}
}

// TestLevelFiltering 校验低于阈值的记录被丢弃、高优先级的落盘。
func TestLevelFiltering(t *testing.T) {
	dir := t.TempDir()
	l, err := New(Option{Dir: dir, Prefix: "filter", Level: slog.LevelWarn})
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	Set(l)
	Debug("调试日志应被丢弃")
	Info("信息日志应被丢弃")
	Warn("警告应保留")
	if err := l.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	body := readLog(t, dir, "filter")
	if strings.Contains(body, "调试日志") || strings.Contains(body, "信息日志") {
		t.Fatalf("低级别日志不应写入: %s", body)
	}
	if !strings.Contains(body, "警告应保留") {
		t.Fatalf("Warn 日志缺失: %s", body)
	}
}

// TestNewFailsOnMissingDir 目录不存在时应返回错误而不是静默丢日志。
func TestNewFailsOnMissingDir(t *testing.T) {
	if _, err := New(Option{Dir: filepath.Join(t.TempDir(), "not-exist"), Prefix: "x"}); err == nil {
		t.Fatalf("目录不存在应报错")
	}
}

// TestGormLoggerTrace 校验 SQL 日志分级：错误 → Error，慢查询 → Warn，
// 成功语句仅在 Info 级别下以 Debug 落盘，避免生产日志被建表 SQL 刷屏。
func TestGormLoggerTrace(t *testing.T) {
	dir := t.TempDir()
	l, err := New(Option{Dir: dir, Prefix: "gorm", Level: slog.LevelDebug})
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	Set(l)
	defer func() { _ = l.Close() }()

	ctx := context.Background()
	fc := func() (string, int64) { return "SELECT 1", 1 }

	// 错误：默认 Warn 级别下也应记录
	g := NewGorm()
	g.Trace(ctx, time.Now(), fc, errors.New("no such table"))

	// 慢查询：构造一个超过阈值的耗时
	g.Trace(ctx, time.Now().Add(-time.Second), fc, nil)

	// 成功且很快：默认级别下不记录
	g.Trace(ctx, time.Now(), fc, nil)

	// 打开 Info 级别后成功语句以 debug 记录
	info := g.LogMode(glogger.Info)
	info.Trace(ctx, time.Now(), fc, nil)

	if err := l.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	body := readLog(t, dir, "gorm")
	if !strings.Contains(body, "sql 执行失败") || !strings.Contains(body, "no such table") {
		t.Fatalf("错误 SQL 未记录: %s", body)
	}
	if !strings.Contains(body, "sql 执行缓慢") {
		t.Fatalf("慢查询未记录: %s", body)
	}
	// 默认级别下快速的成功 SQL 不应出现；打开 Info 后应出现（debug 级别）
	if strings.Count(body, "SELECT 1") != 3 { // 错误 1 + 慢查询 1 + Info 1
		t.Fatalf("SQL 记录条数不符: %s", body)
	}
}

// TestGormLoggerSilent 校验 Silent 级别完全不落盘，用于压测/批量导入场景。
func TestGormLoggerSilent(t *testing.T) {
	dir := t.TempDir()
	l, err := New(Option{Dir: dir, Prefix: "silent", Level: slog.LevelDebug})
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	Set(l)
	defer func() { _ = l.Close() }()

	silent := NewGorm().LogMode(glogger.Silent)
	silent.Trace(context.Background(), time.Now(), func() (string, int64) { return "SELECT 1", 1 }, errors.New("boom"))
	if err := l.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	if body := readLog(t, dir, "silent"); strings.Contains(body, "SELECT 1") {
		t.Fatalf("Silent 级别不应记录 SQL: %s", body)
	}
}

// readLog 读取指定前缀当天日志文件内容。
func readLog(t *testing.T, dir, prefix string) string {
	t.Helper()
	name := prefix + "-" + time.Now().Format("2006-01-02") + ".log"
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatalf("读取日志 %s 失败: %v", name, err)
	}
	return string(b)
}
