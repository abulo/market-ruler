package logger

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// 跨天写入应落到两个不同的日期文件，且内容不丢
func TestDailyFileRotatesByDate(t *testing.T) {
	dir := t.TempDir()
	day := time.Date(2026, 12, 11, 23, 59, 0, 0, time.Local)
	d := &dailyFile{dir: dir, prefix: "app", now: func() time.Time { return day }}
	if err := d.init(); err != nil {
		t.Fatalf("init: %v", err)
	}

	if _, err := d.Write([]byte("first\n")); err != nil {
		t.Fatalf("write: %v", err)
	}
	// 时钟跨到第二天，应自动切换到新文件
	day = day.Add(2 * time.Minute)
	if _, err := d.Write([]byte("second\n")); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := d.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	assertFile := func(name, want string) {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		if string(b) != want {
			t.Fatalf("%s = %q, want %q", name, b, want)
		}
	}
	assertFile("app-2026-12-11.log", "first\n")
	assertFile("app-2026-12-12.log", "second\n")
}

// 超出保留天数的历史日志应被清理，其它文件不受影响
func TestCleanupOld(t *testing.T) {
	dir := t.TempDir()
	files := []string{"app-2026-11-01.log", "app-2026-12-11.log", "other-2026-11-01.log", "app-keep.txt"}
	for _, f := range files {
		if err := os.WriteFile(filepath.Join(dir, f), []byte("x"), 0o644); err != nil {
			t.Fatalf("write %s: %v", f, err)
		}
	}
	cleanupOld(dir, "app", 7, time.Date(2026, 12, 12, 9, 0, 0, 0, time.Local))

	if _, err := os.Stat(filepath.Join(dir, "app-2026-11-01.log")); !os.IsNotExist(err) {
		t.Fatalf("过期日志未被删除")
	}
	for _, f := range []string{"app-2026-12-11.log", "other-2026-11-01.log", "app-keep.txt"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Fatalf("%s 不应被删除: %v", f, err)
		}
	}
}

// New 产出的 logger 应真正写文件，且能通过全局入口被业务代码使用
func TestNewWritesToFileAndGlobal(t *testing.T) {
	dir := t.TempDir()
	l, err := New(Option{Dir: dir, Prefix: "market-ruler", Level: slog.LevelInfo, KeepDays: 7})
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	Set(l)
	Info("业务日志", "module", "test")
	if err := l.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	name := "market-ruler-" + time.Now().Format("2006-01-02") + ".log"
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	if !strings.Contains(string(b), "业务日志") || !strings.Contains(string(b), "module=test") {
		t.Fatalf("日志内容不符: %q", b)
	}
}
