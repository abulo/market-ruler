// Package initial 负责应用启动期的基础设施初始化：计算标准目录、创建目录、
// 建立 SQLite 与嵌入式 DuckDB 的 GORM 连接，并以全局单例（Global）供业务层取用。
//
// 目录约定：程序资源随可执行文件走（Paths.Base），用户数据统一落在
// $HOME/market-ruler/{data,logs}，卸载应用时删除该目录即可清理全部数据。
// 初始化只执行一次（sync.Once），并发调用 Get/MustGet 是安全的。
package initial

import (
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"market-ruler/backend/pkg/logger"

	"github.com/alifiroozi80/duckdb"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// AppName 用户数据根目录名称
const AppName = "market-ruler"

const (
	// GroupSQLite sqlite 在代理池中的分组键
	GroupSQLite = "sqlite"
	// GroupDuck 嵌入式 duckdb 在代理池中的分组键
	GroupDuck = "duck"

	// 性能：提取常量，消除硬编码
	// 嵌入式 duckdb 连接池上限压到 2/1，避免多连接各自持有内存导致占用膨胀
	duckMaxOpenConns = 2
	duckMaxIdleConns = 1
)

// Paths 全部路径预计算，初始化后仅内存读取，无重复系统调用
type Paths struct {
	Base       string // Base exe所在目录，读取程序自带资源
	DataDir    string // DataDir $HOME/AppName/data 用户数据目录
	LogDir     string // LogDir $HOME/AppName/logs 日志目录
	ConfigDir  string // ConfigDir $HOME/AppName/config 配置目录（预留，暂未使用）
	SQLitePath string // SQLitePath sqlite数据库完整路径
	DuckPath   string // DuckPath duckdb数据库完整路径
	ConfigPath string // ConfigPath 配置文件完整路径（预留，暂未使用）
}

// Manager 路径管理器，懒加载，并发安全
type Manager struct {
	paths      Paths     // 预计算后的路径集合，只读
	initOnce   sync.Once // 保证 init 只执行一次
	ensureOnce sync.Once // 保证目录创建只执行一次
	initErr    error     // init 失败原因，Get 后由调用方判断
	proxy      *Proxy    // 数据库代理实例
}

// Proxy 数据库实例代理池；启动阶段少量写，运行阶段大量并发读，sync.Map适合该场景
type Proxy struct {
	m sync.Map // key:group(string), value:*gorm.DB
}

// NewProxy 创建数据库代理池
func NewProxy() *Proxy {
	return &Proxy{}
}

// Set 按分组保存db实例，仅程序启动阶段调用
func (p *Proxy) Set(group string, db *gorm.DB) {
	p.m.Store(group, db)
}

// Get 获取分组db实例；不存在返回nil
func (p *Proxy) Get(group string) *gorm.DB {
	val, ok := p.m.Load(group)
	if !ok {
		return nil
	}
	return val.(*gorm.DB)
}

// GetSQLite 快捷获取sqlite实例
func (p *Proxy) GetSQLite() *gorm.DB {
	return p.Get(GroupSQLite)
}

// GetDuck 快捷获取duckdb实例
func (p *Proxy) GetDuck() *gorm.DB {
	return p.Get(GroupDuck)
}

// IsEmbeddedDuckDBAvailable 判断【程序内部嵌入式duckdb】是否初始化成功
// 业务层优先使用此方法；编译需要CGO_ENABLED=1；不等于系统安装了duckdb cli
func (p *Proxy) IsEmbeddedDuckDBAvailable() bool {
	return p.GetDuck() != nil
}

// CloseAll 关闭所有底层数据库连接，程序退出调用
// 优化：循环中缓存db实例，减少多次sync.Map.Load
func (p *Proxy) CloseAll() error {
	var firstErr error
	groups := []string{GroupSQLite, GroupDuck}
	for _, g := range groups {
		db := p.Get(g)
		if db == nil {
			continue
		}
		sqlDB, err := db.DB()
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		if err = sqlDB.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

// IsSystemDuckDBInstalled 检测操作系统是否安装 DuckDB CLI客户端
// 使用exec.LookPath，不fork子进程，直接遍历PATH环境变量，性能更高
// 参考文档：https://duckdb.org.cn/install
// 注意：本项目使用嵌入式duckdb，不依赖系统cli，此函数仅用于信息展示
func IsSystemDuckDBInstalled() bool {
	_, err := exec.LookPath("duckdb")
	return err == nil
}

// IsSystemRedisInstalled 检测系统是否存在 redis‑cli 可执行客户端
// 仅代表安装了redis客户端，不代表redis‑server服务已经启动运行
func IsSystemRedisInstalled() bool {
	_, err := exec.LookPath("redis‑cli")
	return err == nil
}

// IsRedisServiceReachable TCP探测redis服务是否可连通（业务实际判断用）
// addr 示例 "127.0.0.1:6379"，timeout 连接超时
func IsRedisServiceReachable(addr string, timeout time.Duration) bool {
	conn, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

var Global Manager

// Get 获取路径管理器，懒加载；错误通过 m.initErr 判断
func Get() *Manager {
	Global.initOnce.Do(Global.init)
	return &Global
}

// MustGet 启动阶段使用，初始化失败直接panic
func MustGet() *Manager {
	m := Get()
	if m.initErr != nil {
		panic(m.initErr)
	}
	return m
}

// Paths 返回预计算路径集合
func (m *Manager) Paths() Paths {
	return m.paths
}

// Proxy 返回数据库代理实例
func (m *Manager) Proxy() *Proxy {
	return m.proxy
}

// EnsureDir 创建data、logs目录；Once保证仅执行一次
func (m *Manager) EnsureDir() error {
	var err error
	m.ensureOnce.Do(func() {
		if err = os.MkdirAll(m.paths.DataDir, 0o755); err != nil {
			return
		}
		if err = os.MkdirAll(m.paths.ConfigDir, 0o755); err != nil {
			return
		}
		err = os.MkdirAll(m.paths.LogDir, 0o755)
	})
	return err
}

// init 仅执行一次；【逻辑完全不变】：路径计算 → EnsureDir → new proxy → InitDB
// 任一步失败都会写入 initErr 并终止后续步骤，错误由 Get/MustGet 透出。
func (m *Manager) init() {
	// 步骤 1：可执行文件所在目录，用于读取程序自带资源（图标、模板等）
	exe, err := os.Executable()
	if err != nil {
		m.initErr = err
		return
	}
	exeBase := filepath.Dir(exe)

	// 步骤 2：用户主目录 → $HOME/market-ruler，作为全部用户数据的根
	userHome, err := os.UserHomeDir()
	if err != nil {
		m.initErr = err
		return
	}
	userRoot := filepath.Join(userHome, AppName)

	// 步骤 3：一次性算好所有路径，运行期只读内存字段，避免重复系统调用
	m.paths.Base = exeBase
	m.paths.DataDir = filepath.Join(userRoot, "data")
	m.paths.LogDir = filepath.Join(userRoot, "logs")
	m.paths.ConfigDir = filepath.Join(userRoot, "config")
	m.paths.SQLitePath = filepath.Join(m.paths.DataDir, "stock.db")
	m.paths.DuckPath = filepath.Join(m.paths.DataDir, "duck.ddb")
	m.paths.ConfigPath = filepath.Join(m.paths.ConfigDir, "config.json")

	// 步骤 4：目录必须先存在，否则 sqlite/duckdb 打开文件会直接失败
	if err = m.EnsureDir(); err != nil {
		m.initErr = err
		return
	}

	// 步骤 5：建立数据库代理并初始化 sqlite / duckdb 连接
	m.proxy = NewProxy()
	if err = m.InitDB(); err != nil {
		m.initErr = err
		return
	}
}

// InitDB 初始化 sqlite + duckdb gorm实例
// 【逻辑不变】：使用内部默认DuckPath，不支持外部入参，维持原有调用
func (m *Manager) InitDB() error {
	proxy := m.proxy
	paths := m.paths

	// sqlite 为业务主库：单文件、低并发写；迁移阶段由 GORM 建表，
	// 关闭外键约束检查以兼容历史表结构。
	// SQL 日志交给项目自研的 logger.GormLogger，与业务日志同文件（默认只记失败与慢查询）
	sqliteDB, err := gorm.Open(sqlite.Open(paths.SQLitePath), &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true,
		Logger:                                   logger.NewGorm(),
	})
	if err != nil {
		return err
	}
	proxy.Set(GroupSQLite, sqliteDB)

	// 嵌入式 duckdb 用于分析型查询（列存、聚合快），与 sqlite 并存互不影响
	duckDB, err := gorm.Open(duckdb.Open(paths.DuckPath), &gorm.Config{
		Logger: logger.NewGorm(),
	})
	if err != nil {
		return err
	}

	rawDuck, err := duckDB.DB()
	if err != nil {
		return err
	}
	// 嵌入式duckdb，限制连接池，降低内存开销
	rawDuck.SetMaxOpenConns(duckMaxOpenConns)
	rawDuck.SetMaxIdleConns(duckMaxIdleConns)

	proxy.Set(GroupDuck, duckDB)
	return nil
}
