package logger

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm/logger"
)

// sqlSlowThreshold 慢查询阈值，超过该耗时即使成功也按 Warn 记录
const sqlSlowThreshold = 200 * time.Millisecond

// GormLogger 把 GORM 的 SQL 日志接入全局日志文件。
//
// 默认级别为 Warn：只记失败与慢查询，避免生产环境日志被建表 SQL 刷屏；
// 设置环境变量 LOG_SQL=1 后打开 Info 级别，成功 SQL 以 Debug 级别写入
// （配合 LOG_LEVEL=debug 即可在开发期看到完整语句）。
type GormLogger struct {
	level logger.LogLevel
}

// NewGorm 创建 SQL 日志适配器，级别由 LOG_SQL 环境变量决定
func NewGorm() *GormLogger {
	lv := logger.Warn
	if EnvTrue("LOG_SQL") {
		lv = logger.Info
	}
	return &GormLogger{level: lv}
}

// LogMode 实现 logger.Interface：返回修改级别后的副本，不影响其他连接
func (g *GormLogger) LogMode(level logger.LogLevel) logger.Interface {
	c := *g
	c.level = level
	return &c
}

func (g *GormLogger) Info(_ context.Context, msg string, args ...any) {
	if g.level >= logger.Info {
		L().Info("gorm: " + fmt.Sprintf(msg, args...))
	}
}

func (g *GormLogger) Warn(_ context.Context, msg string, args ...any) {
	if g.level >= logger.Warn {
		L().Warn("gorm: " + fmt.Sprintf(msg, args...))
	}
}

func (g *GormLogger) Error(_ context.Context, msg string, args ...any) {
	if g.level >= logger.Error {
		L().Error("gorm: " + fmt.Sprintf(msg, args...))
	}
}

// Trace 实现 logger.Interface：按耗时与错误分级记录单条 SQL
func (g *GormLogger) Trace(_ context.Context, begin time.Time, fc func() (string, int64), err error) {
	if g.level <= logger.Silent {
		return
	}
	elapsed := time.Since(begin)
	switch {
	case err != nil && g.level >= logger.Error:
		sql, rows := fc()
		L().Error("sql 执行失败", "err", err.Error(), "elapsed", elapsed.String(), "rows", rows, "sql", sql)
	case elapsed > sqlSlowThreshold && g.level >= logger.Warn:
		sql, rows := fc()
		L().Warn("sql 执行缓慢", "elapsed", elapsed.String(), "rows", rows, "sql", sql)
	case g.level >= logger.Info:
		sql, rows := fc()
		L().Debug("sql", "elapsed", elapsed.String(), "rows", rows, "sql", sql)
	}
}
