package migrator

import (
	"os"
	"testing"

	"market-ruler/backend/initial"
)

// TestMain 把 HOME 指到临时目录，让 initial 的全局单例在测试库里建库，
// 避免污染真实的 ~/market-ruler。
func TestMain(m *testing.M) {
	home, err := os.MkdirTemp("", "market-ruler-migrator-*")
	if err != nil {
		panic("创建临时 HOME 失败: " + err.Error())
	}
	if err := os.Setenv("HOME", home); err != nil {
		panic("设置 HOME 失败: " + err.Error())
	}

	code := m.Run()

	if p := initial.MustGet().Proxy(); p != nil {
		_ = p.CloseAll()
	}
	_ = os.RemoveAll(home)
	os.Exit(code)
}

// TestMigrateCreatesAllTables 校验迁移后 13 张业务表全部存在。
func TestMigrateCreatesAllTables(t *testing.T) {
	db := initial.MustGet().Proxy().GetSQLite()
	if db == nil {
		t.Fatalf("sqlite 未初始化")
	}

	if err := Migrate(); err != nil {
		t.Fatalf("迁移失败: %v", err)
	}

	want := []string{
		"stock", "stock_ext", "area", "stock_area", "industry", "stock_industry",
		"product", "stock_product", "block", "stock_block", "stock_compete",
		"company", "stock_company",
	}

	var names []string
	if err := db.Raw("SELECT name FROM sqlite_master WHERE type = 'table'").Scan(&names).Error; err != nil {
		t.Fatalf("查询表清单失败: %v", err)
	}
	exist := make(map[string]bool, len(names))
	for _, n := range names {
		exist[n] = true
	}
	for _, w := range want {
		if !exist[w] {
			t.Fatalf("缺少表 %s，实际表：%v", w, names)
		}
	}
	if len(want) != 13 {
		t.Fatalf("预期表数量应为 13，实际用例写了 %d", len(want))
	}
}

// TestMigrateIsIdempotent 校验重复迁移不报错、表数量不增长。
// 应用每次启动都会调 Migrate，幂等是硬要求。
func TestMigrateIsIdempotent(t *testing.T) {
	db := initial.MustGet().Proxy().GetSQLite()

	countTable := func() int {
		var n int
		if err := db.Raw("SELECT count(*) FROM sqlite_master WHERE type = 'table'").Scan(&n).Error; err != nil {
			t.Fatalf("统计表数量失败: %v", err)
		}
		return n
	}

	before := countTable()
	if err := Migrate(); err != nil {
		t.Fatalf("第二次迁移失败: %v", err)
	}
	if after := countTable(); after != before {
		t.Fatalf("重复迁移后表数量变化：%d → %d", before, after)
	}
}
