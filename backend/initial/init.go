package initial

import (
	"os"
	"path/filepath"
	"sync"

	"gorm.io/gorm"
)

// AppName 用户数据根目录名称
const AppName = "market-ruler"

// Paths 全部路径预计算，初始化后仅内存读取，无重复系统调用
type Paths struct {
	Base       string // Base exe所在目录，读取程序自带资源
	DataDir    string // DataDir $HOME/AppName/data 用户数据目录
	LogDir     string // LogDir $HOME/AppName/logs 日志目录
	SQLitePath string // SQLitePath sqlite数据库完整路径
	DuckPath   string // DuckPath duckdb数据库完整路径
}

// Manager 路径管理器，懒加载，并发安全
type Manager struct {
	paths      Paths
	initOnce   sync.Once
	ensureOnce sync.Once
	initErr    error
}

// DBProxy 数据库实例代理池；启动阶段Set注册，运行时只读Get；并发安全
type DBProxy struct {
	m sync.Map // key:group(string), value:*gorm.DB
}

// NewDBProxy 创建数据库代理池
func NewDBProxy() *DBProxy {
	return &DBProxy{}
}

// Set 按分组保存db实例，程序启动阶段调用
func (p *DBProxy) Set(group string, db *gorm.DB) {
	p.m.Store(group, db)
}

// Get 获取分组db实例；不存在返回nil
func (p *DBProxy) Get(group string) *gorm.DB {
	val, ok := p.m.Load(group)
	if !ok {
		return nil
	}
	return val.(*gorm.DB)
}

var global Manager

// Get 获取路径管理器，懒加载；错误通过 m.initErr 判断
func Get() *Manager {
	global.initOnce.Do(global.init)
	return &global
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

// EnsureDir 创建data、logs目录；Once保证仅执行一次；路径解析阶段不做IO
func (m *Manager) EnsureDir() error {
	var err error
	m.ensureOnce.Do(func() {
		if err = os.MkdirAll(m.paths.DataDir, 0o755); err != nil {
			return
		}
		err = os.MkdirAll(m.paths.LogDir, 0o755)
	})
	return err
}

// init 仅执行一次；纯字符串路径计算，无文件IO
func (m *Manager) init() {
	exe, err := os.Executable()
	if err != nil {
		m.initErr = err
		return
	}
	exeBase := filepath.Dir(exe)

	userHome, err := os.UserHomeDir()
	if err != nil {
		m.initErr = err
		return
	}
	userRoot := filepath.Join(userHome, AppName)

	m.paths.Base = exeBase
	m.paths.DataDir = filepath.Join(userRoot, "data")
	m.paths.LogDir = filepath.Join(userRoot, "logs")
	m.paths.SQLitePath = filepath.Join(m.paths.DataDir, "stock.db")
	m.paths.DuckPath = filepath.Join(m.paths.DataDir, "duck.db")
}
