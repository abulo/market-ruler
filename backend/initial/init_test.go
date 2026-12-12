package initial

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// newTempManager 在临时 HOME 下构建一个干净的 Manager。
// Manager 的初始化依赖 os.UserHomeDir()，因此必须先把 HOME 指向临时目录，
// 避免测试污染真实的 ~/market-ruler。
func newTempManager(t *testing.T) (*Manager, string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	m := &Manager{}
	m.init()
	if m.initErr != nil {
		t.Fatalf("初始化失败: %v", m.initErr)
	}
	// 测试结束先关连接再删临时目录，否则 duckdb 的文件句柄会阻碍清理
	t.Cleanup(func() {
		if p := m.Proxy(); p != nil {
			_ = p.CloseAll()
		}
	})
	return m, home
}

// TestManagerInitPathsAndDirs 校验路径计算规则与目录创建。
func TestManagerInitPathsAndDirs(t *testing.T) {
	m, home := newTempManager(t)
	root := filepath.Join(home, AppName)
	got := m.Paths()

	want := Paths{
		DataDir:    filepath.Join(root, "data"),
		LogDir:     filepath.Join(root, "logs"),
		ConfigDir:  filepath.Join(root, "config"),
		SQLitePath: filepath.Join(root, "data", "stock.db"),
		DuckPath:   filepath.Join(root, "data", "duck.ddb"),
		ConfigPath: filepath.Join(root, "config", "config.json"),
	}
	if got.DataDir != want.DataDir || got.LogDir != want.LogDir || got.ConfigDir != want.ConfigDir {
		t.Fatalf("目录不符: %+v", got)
	}
	if got.SQLitePath != want.SQLitePath || got.DuckPath != want.DuckPath || got.ConfigPath != want.ConfigPath {
		t.Fatalf("文件路径不符: %+v", got)
	}
	if got.Base == "" {
		t.Fatalf("Base（可执行文件目录）不应为空")
	}

	for _, dir := range []string{got.DataDir, got.LogDir, got.ConfigDir} {
		info, err := os.Stat(dir)
		if err != nil || !info.IsDir() {
			t.Fatalf("目录未创建 %s: %v", dir, err)
		}
	}

	// EnsureDir 幂等：重复调用不应报错
	if err := m.EnsureDir(); err != nil {
		t.Fatalf("EnsureDir 重复调用失败: %v", err)
	}
}

// TestManagerInitDB 校验 sqlite 与嵌入式 duckdb 都能打开并执行查询（依赖 CGO_ENABLED=1）。
func TestManagerInitDB(t *testing.T) {
	m, home := newTempManager(t)

	db := m.Proxy().GetSQLite()
	if db == nil {
		t.Fatalf("sqlite 未初始化")
	}
	var n int
	if err := db.Raw("SELECT 1").Scan(&n).Error; err != nil || n != 1 {
		t.Fatalf("sqlite 查询失败: err=%v n=%d", err, n)
	}

	if !m.Proxy().IsEmbeddedDuckDBAvailable() {
		t.Fatalf("嵌入式 duckdb 不可用")
	}
	duck := m.Proxy().GetDuck()
	if err := duck.Raw("SELECT 41 + 1").Scan(&n).Error; err != nil || n != 42 {
		t.Fatalf("duckdb 查询失败: err=%v n=%d", err, n)
	}

	// 库文件必须真实落盘到 data 目录
	for _, p := range []string{m.Paths().SQLitePath, m.Paths().DuckPath} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("数据库文件未生成 %s: %v", p, err)
		}
	}
	if filepath.Dir(m.Paths().SQLitePath) != filepath.Join(home, AppName, "data") {
		t.Fatalf("sqlite 未落在 data 目录: %s", m.Paths().SQLitePath)
	}
}

// TestProxyOnEmptyPool 校验未登记的分组返回 nil，快捷方法不 panic。
func TestProxyOnEmptyPool(t *testing.T) {
	p := NewProxy()
	if p.GetSQLite() != nil || p.GetDuck() != nil || p.Get("nope") != nil {
		t.Fatalf("空代理池应返回 nil")
	}
	if p.IsEmbeddedDuckDBAvailable() {
		t.Fatalf("未初始化时 duckdb 应判为不可用")
	}
	if err := p.CloseAll(); err != nil {
		t.Fatalf("空池 CloseAll 不应报错: %v", err)
	}
}

// TestEnvProbes 只是确认探测函数不 panic；结果取决于本机环境，不做断言。
func TestEnvProbes(t *testing.T) {
	t.Logf("duckdb cli: %v, redis cli: %v", IsSystemDuckDBInstalled(), IsSystemRedisInstalled())
	if IsRedisServiceReachable("127.0.0.1:6399", 50*time.Millisecond) {
		t.Fatalf("不存在的端口应判定不可达")
	}
}
