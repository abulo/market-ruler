// Package logger 提供应用统一的日志出口。
//
// 设计目标（与 Wails v3 的日志机制对接）：
//  1. 按日期切分文件：写入 $HOME/market-ruler/logs/<prefix>-YYYY-MM-DD.log，
//     跨天自动切换新文件，并清理超过保留天数的历史文件；
//  2. 返回标准库 *slog.Logger，可直接赋给 application.Options.Logger，
//     从而接管 Wails runtime 的底层日志（未赋值时 Release 构建的 runtime 日志会被丢弃）；
//  3. 暴露 Writer() 给标准库 log 使用，接管 Wails / 第三方库里少量 log.Println 输出；
//  4. 业务代码通过 Info/Warn/Error/Debug/With 记录日志，与 runtime 日志同源同文件。
package logger

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Option 日志初始化参数
type Option struct {
	// Dir 日志目录，必须已存在（initial.EnsureDir 已创建 LogDir）
	Dir string
	// Prefix 文件名前缀，最终形如 market-ruler-2026-12-12.log
	Prefix string
	// Level 最低输出级别，默认 slog.LevelInfo
	Level slog.Level
	// Console 是否同时输出到 stderr（开发期看终端，打包后无副作用）
	Console bool
	// KeepDays 日志保留天数，<=0 时取默认 14 天
	KeepDays int
}

const defaultKeepDays = 14

// Logger 封装 slog 实例与其底层写入器，保证业务与标准库 log 写到同一份文件
type Logger struct {
	slog *slog.Logger // 对外暴露给 Wails / 业务层
	out  io.Writer    // 与 slog 同源的写入器，供标准库 log 复用
	file *dailyFile   // 按日期切分的文件写入器，Close 时关闭句柄
}

// New 创建日志实例；目录不存在会报错，交由调用方决定是否致命
func New(opt Option) (*Logger, error) {
	if opt.Prefix == "" {
		opt.Prefix = "app"
	}
	if opt.KeepDays <= 0 {
		opt.KeepDays = defaultKeepDays
	}
	df := &dailyFile{dir: opt.Dir, prefix: opt.Prefix, now: time.Now}
	if err := df.init(); err != nil {
		return nil, err
	}
	// 启动时清理过期日志，避免目录无限增长
	cleanupOld(opt.Dir, opt.Prefix, opt.KeepDays, time.Now())

	var out io.Writer = df
	if opt.Console {
		out = io.MultiWriter(df, os.Stderr)
	}
	handler := slog.NewTextHandler(out, &slog.HandlerOptions{Level: opt.Level})
	return &Logger{slog: slog.New(handler), out: out, file: df}, nil
}

// Slog 返回底层 slog.Logger，用于赋值 application.Options.Logger
func (l *Logger) Slog() *slog.Logger { return l.slog }

// Writer 返回与日志文件同源的 io.Writer，用于 log.SetOutput 接管标准库日志
func (l *Logger) Writer() io.Writer { return l.out }

// Close 关闭当前日志文件句柄，程序退出前调用
func (l *Logger) Close() error { return l.file.Close() }

// ---------- 全局单例：让业务代码无需层层传参 ----------

var current atomic.Pointer[Logger]

// discard 未初始化时的兜底，避免业务代码调用 panic
var discard = &Logger{
	slog: slog.New(slog.NewTextHandler(io.Discard, nil)),
	out:  io.Discard,
	file: &dailyFile{},
}

// Set 设置全局日志实例，仅在启动阶段调用一次
func Set(l *Logger) {
	if l == nil {
		return
	}
	current.Store(l)
}

// Get 获取全局日志实例，未设置时返回丢弃日志的兜底实例
func Get() *Logger {
	if l := current.Load(); l != nil {
		return l
	}
	return discard
}

// L 获取全局 slog.Logger，业务层需要传 logger 时使用
func L() *slog.Logger { return Get().slog }

// Writer 全局写入器，供标准库 log 使用
func Writer() io.Writer { return Get().out }

// With 派生带固定字段的 logger，如 logger.With("module", "migrator")
func With(args ...any) *slog.Logger { return Get().slog.With(args...) }

// Debug / Info / Warn / Error 业务日志快捷入口
func Debug(msg string, args ...any) { Get().slog.Debug(msg, args...) }
func Info(msg string, args ...any)  { Get().slog.Info(msg, args...) }
func Warn(msg string, args ...any)  { Get().slog.Warn(msg, args...) }
func Error(msg string, args ...any) { Get().slog.Error(msg, args...) }

// ---------- 按日期切分的文件写入器 ----------

// dailyFile 每次写入前比对日期，跨天自动切换文件；按天切分天然限制了单文件体积
type dailyFile struct {
	dir    string
	prefix string
	now    func() time.Time // 便于单测注入假时钟

	mu   sync.Mutex
	day  string
	file *os.File
}

// init 提前建好当天的文件，让启动后立刻能看到文件（而非等第一条日志）
func (d *dailyFile) init() error {
	if d.dir == "" || d.prefix == "" {
		return nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.rotateLocked()
}

func (d *dailyFile) Write(p []byte) (int, error) {
	if d.dir == "" || d.prefix == "" {
		return len(p), nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.rotateLocked(); err != nil {
		return 0, err
	}
	return d.file.Write(p)
}

// rotateLocked 日期变化时关闭旧文件并打开新文件；调用方需持有锁
func (d *dailyFile) rotateLocked() error {
	day := d.now().Format("2006-01-02")
	if d.file != nil && d.day == day {
		return nil
	}
	if d.file != nil {
		_ = d.file.Close()
		d.file = nil
	}
	name := d.prefix + "-" + day + ".log"
	f, err := os.OpenFile(filepath.Join(d.dir, name), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	d.file, d.day = f, day
	return nil
}

func (d *dailyFile) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.file == nil {
		return nil
	}
	err := d.file.Close()
	d.file = nil
	return err
}

// cleanupOld 删除超过保留天数的 <prefix>-YYYY-MM-DD.log
func cleanupOld(dir, prefix string, keepDays int, now time.Time) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	cutoff := now.AddDate(0, 0, -keepDays)
	head, tail := prefix+"-", ".log"
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !strings.HasPrefix(name, head) || !strings.HasSuffix(name, tail) {
			continue
		}
		datePart := strings.TrimSuffix(strings.TrimPrefix(name, head), tail)
		day, err := time.ParseInLocation("2006-01-02", datePart, time.Local)
		if err != nil {
			continue
		}
		if day.Before(cutoff) {
			_ = os.Remove(filepath.Join(dir, name))
		}
	}
}

// LevelFromEnv 从环境变量读取日志级别（debug/info/warn/error），非法或缺省时用 def
func LevelFromEnv(key string, def slog.Level) slog.Level {
	raw := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	switch raw {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	}
	return def
}

// EnvTrue 判断布尔型环境变量（1/true/yes/on 视为真）
func EnvTrue(key string) bool {
	raw := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	if raw == "" {
		return false
	}
	if b, err := strconv.ParseBool(raw); err == nil {
		return b
	}
	switch raw {
	case "yes", "on":
		return true
	}
	return false
}
