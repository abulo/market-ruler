package initial

import (
	"os"
	"path/filepath"
	"sync"
)

// AppName 应用名称，用来构造用户数据根目录
const AppName = "market-ruler"

// Paths 预计算全部路径，一次解析，后续仅内存读取
type Paths struct {
	Base       string // Base exe所在目录，用于读取程序自带资源
	DataDir    string // DataDir $HOME/AppName/data 用户数据目录
	LogDir     string // LogDir $HOME/AppName/logs 日志目录
	SQLitePath string // SQLitePath sqlite数据库完整路径
	DuckPath   string // DuckPath duckdb数据库完整路径
}

// Manager 路径管理器单例；懒加载、并发安全
type Manager struct {
	paths      Paths
	initOnce   sync.Once
	ensureOnce sync.Once
	initErr    error
}

var global Manager

// Get 获取管理器，懒加载。初始化失败可通过 m.initErr 判断
func Get() *Manager {
	global.initOnce.Do(global.init)
	return &global
}

// MustGet 启动期使用，初始化失败直接panic
func MustGet() *Manager {
	m := Get()
	if m.initErr != nil {
		panic(m.initErr)
	}
	return m
}

// Paths 返回预计算的路径集合
func (m *Manager) Paths() Paths {
	return m.paths
}

// EnsureDir 创建数据、日志目录；仅执行一次；解析阶段不创建任何目录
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

// init 只执行一次，纯路径字符串计算，无IO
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
