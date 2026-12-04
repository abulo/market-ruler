# Market Ruler

基于 **Wails v3** 的跨平台桌面股票数据客户端：Go 负责数据与业务，Vue 3 + TypeScript 负责界面，本地同时落地 **SQLite（业务库）** 与 **嵌入式 DuckDB（分析库）**。

当前阶段聚焦数据模型与基础设施：股票基础/扩展信息、地区、行业、概念（产品）及其关联表，配合 GORM 自动迁移；前端仍是可替换的演示视图。

---

## 技术栈

| 层 | 选型 |
|---|---|
| 桌面框架 | [Wails v3](https://v3.wails.io/) `v3.1.0`（WebView + Go 服务绑定） |
| 后端语言 | Go `1.27`（module `market-ruler`） |
| ORM / 数据库 | GORM `v1.31.2` + `gorm.io/driver/sqlite` `v1.6.0`；嵌入式 DuckDB 走 `github.com/alifiroozi80/duckdb` |
| 前端框架 | Vue `3.5` + TypeScript `6.0`（样式为组件内 CSS，Tailwind 依赖已装但尚未接入） |
| 构建工具 | Vite `8.4`（Rolldown 打包 + Oxc 转译/压缩，`minify: 'oxc'`） |
| 代码质量 | ESLint `10`（含内联本地规则）+ Prettier `3` + Stylelint `18` + vue-tsc |
| 包管理 / 任务 | pnpm；[Task](https://taskfile.dev/)（`Taskfile.yml` 驱动构建与打包） |
| 提交规范 | Commitlint（Conventional Commits） |

---

## 目录结构

```text
market-ruler/
├── main.go                     # 应用入口：注册事件、初始化后端、创建窗口、广播时间事件
├── greetservice.go             # 暴露给前端的示例服务（GreetService）
├── Taskfile.yml                # 顶层任务：build / package / run / dev
├── backend/
│   ├── initial/init.go         # 单例初始化：路径计算、目录创建、SQLite/DuckDB 连接
│   └── pkg/
│       ├── migrator/migrator.go# AutoMigrate 入口，统一迁移全部模型
│       ├── model/              # GORM 模型：stock / stock_ext / area / industry / product 及关联表
│       └── null/               # 可空类型工具包（null.String、null.DateTime…），实现 Scanner/Valuer
├── frontend/
│   ├── src/                    # Vue 源码；@ 别名指向 src
│   │   ├── bindings/           # wails3 生成的 Go 绑定（.gitignore，不入库）
│   │   ├── components/         # 视图组件
│   │   ├── App.vue / main.ts   # 根组件与入口
│   ├── scripts/                # strip-binding-extensions.mjs：生成后去除 bindings 的导入后缀
│   ├── vite.config.ts          # 别名、端口、Oxc 压缩、wails 插件
│   └── eslint.config.js        # 内联本地规则：去文件后缀 + 相对路径改别名
├── build/                      # Wails 各平台构建/打包资产（Taskfile、图标、安装器模板）
└── bin/                        # 构建产物（.gitignore）
```

---

## 环境要求

- **Go ≥ 1.27**，且 `CGO_ENABLED=1`（`mattn/go-sqlite3` 与 DuckDB 静态库都依赖 cgo）
- **Wails CLI v3**（`wails3` 在 PATH 中）
- **Node.js 20.19+ / 22.12+** + **pnpm**（Vite 8 的要求）
- macOS 需 Xcode Command Line Tools；Windows 需 WebView2 与 C 编译器；Linux 需 webkit2gtk 等依赖
- [Task](https://taskfile.dev/)（可选，`task` 封装了 `wails3` 的各平台任务）

---

## 快速开始

```bash
git clone https://github.com/abulo/MarketRuler.git
cd market-ruler

# 1) 安装前端依赖
cd frontend && pnpm install && cd ..

# 2) 开发模式（前端热更新 + Go 自动重启）
wails3 dev            # 或：task dev
```

构建生产版本：

```bash
wails3 build          # 或：task build，产物输出到 bin/
task package          # 生成各平台安装包
```

> ⚠️ 前端产物是**内嵌**进二进制的（`//go:embed all:frontend/dist`）。直接 `go build .` 之前必须先执行 `pnpm build` 生成 `frontend/dist`，否则会报 `embed ... no such file or directory`。

---

## 常用命令

### 顶层（Taskfile）

| 命令 | 说明 |
|---|---|
| `task dev` / `wails3 dev` | 开发模式，默认 Vite 端口 `9245`（可用 `WAILS_VITE_PORT` 覆盖） |
| `task build` | 构建当前平台可执行程序 |
| `task package` | 打包安装包（dmg / nsis+msix / deb+appimage…） |
| `task run` | 运行已构建产物 |
| `task build:server` | 以 server 模式构建（无 GUI，仅 HTTP） |
| `task setup:docker` | 准备跨平台编译的 Docker 环境（约 800MB） |

### 前端（`frontend/`）

| 命令 | 说明 |
|---|---|
| `pnpm dev` | 单独启动 Vite 调试（一般由 Wails 托管，不必手工起） |
| `pnpm build` | `vue-tsc` 类型检查 + Vite 生产构建到 `dist/` |
| `pnpm type:check` | 仅做类型检查（`vue-tsc --noEmit`） |
| `pnpm lint` | 完整链路：去 bindings 后缀 → lint-staged → prettier → stylelint → 类型检查 → eslint --fix |
| `pnpm fix:bindings` | 去除 `src/bindings` 中导入路径的 `.js` 后缀 |

### 重新生成前后端绑定

```bash
wails3 generate bindings -d frontend/src/bindings
```

生成后执行 `pnpm fix:bindings`（`pnpm lint` 已包含），保证 bindings 内部导入不带后缀。

---

## 数据与存储

### 数据目录

启动时（`backend/initial`）一次性算好路径，运行期只读：

| 内容 | 路径 |
|---|---|
| 可执行文件目录 | `Paths.Base` |
| 用户数据根 | `$HOME/market-ruler/` |
| SQLite 业务库 | `$HOME/market-ruler/data/stock.db` |
| DuckDB 分析库 | `$HOME/market-ruler/data/duck.ddb` |
| 日志目录 | `$HOME/market-ruler/logs/` |

嵌入式 DuckDB 的连接池被限制为 `MaxOpen=2 / MaxIdle=1`，避免多连接各自持有内存；SQLite 通过 `DisableForeignKeyConstraintWhenMigrating` 兼容历史表结构。

### 数据表

| 表 | 模型 | 说明 |
|---|---|---|
| `stock` | `model.Stock` | 股票主表（代码、简码、名称、类型、状态） |
| `stock_ext` | `model.StockExt` | 扩展信息（拼音、国家、交易所、板块、风险、上市/退市、实控人、主营…） |
| `area` | `model.Area` | 地区（`parent_id` 组织层级） |
| `industry` | `model.Industry` | 行业（含 `level` 层级） |
| `product` | `model.Product` | 概念/产品 |
| `stock_area` | `model.StockArea` | 股票 ↔ 地区 关联 |
| `stock_industry` | `model.StockIndustry` | 股票 ↔ 行业 关联 |
| `stock_product` | `model.StockProduct` | 股票 ↔ 概念 关联 |

可空字段统一用 `backend/pkg/null`（`null.String`、`null.Int`、`null.DateTime`…），它们同时实现 `sql.Scanner` / `driver.Valuer` 以及 JSON、文本编解码，并用 `Valid` + `Set` 区分「未赋值 / 赋值为 null / 有值」。

### 迁移

`init()` 阶段依次执行 `initial.MustGet()` 与 `migrator.Migrate()`，后者对上面 8 个模型调用 `AutoMigrate`：

- 表不存在 → 建表
- 表已存在 → **只补缺失列/索引**，不删列、不改列
- 重复执行幂等

> 不要用 `Migrator().CreateTable()` 做升级：它生成的是不带 `IF NOT EXISTS` 的 `CREATE TABLE`，已有表会直接报 `table ... already exists`，也不会补列。

---

## 前后端通信

1. Go 侧把结构体注册为 Wails Service（`application.NewService(&GreetService{})`），导出方法即前端可调用方法。
2. `wails3 generate bindings` 在 `frontend/src/bindings` 生成 TS 客户端，前端以别名导入：
   ```ts
   import { GreetService } from '@/bindings/market-ruler'
   GreetService.Greet('hello')
   ```
3. Go 侧事件通过 `app.Event.Emit("time", ...)` 广播，前端用 `Events.On('time', cb)` 订阅（事件类型需在 `init()` 中 `RegisterEvent` 注册）。

`frontend/src/bindings` 是生成物，**不纳入版本控制**；克隆后需重新生成，否则前端导入会失败。

---

## 代码规范

- **导入路径**：统一走 `@/` 别名（指向 `frontend/src`），禁止深层相对路径；导入路径不带文件后缀，唯 `.vue` / `.json` 必须保留（由 `eslint.config.js` 中的两条内联规则自动修复）。
- **格式化 / 样式**：Prettier + Stylelint，`pnpm lint` 自动修复；类型错误会中断 lint。
- **提交信息**：遵循 Conventional Commits（`feat:` / `fix:` / `refactor:` / `chore:` …），由 Commitlint 校验。
- **Go 注释**：包/类型/函数使用中文 Godoc，说明意图、约束与性能取舍，不复述代码本身。

---

## 常见问题

**`go mod tidy` 报 `malformed module path "errors": missing dot in first path element`**
`go.mod` 里被手工加了非法模块路径（如 `errors v0.9.1`）。标准库不能被声明为依赖，删掉该行后重新 `go mod tidy` 即可。

**`go build` 报 `missing go.sum entry`**
`go.sum` 缺失或不完整，执行 `go mod tidy` 重新生成；`go.sum` 需要提交。

**迁移时报 `table stock already exists`**
误用了 `CreateTable`，改用 `migrator.Migrate()`（内部为 `AutoMigrate`）。

**`pnpm lint` 在 lint-staged 阶段报 `Failed to restore unstaged changes`**
这发生在「已暂存重命名 + 仍有未暂存改动」的半暂存状态，先 `git stash` 或提交干净后再跑，或将 `lint:lint-staged` 交给 pre-commit 钩子。

**开发时前端连不上**
Wails 通过 `WAILS_VITE_PORT` 注入端口，`vite.config.ts` 设置了 `strictPort: true`——端口被占用时 Vite 会直接失败而不会静默换端口，先释放 `9245` 或显式指定其他端口。

---

## 参考

- Wails v3 文档：<https://v3.wails.io/>
- GORM 文档：<https://gorm.io/docs/>
- Vite 8 / Rolldown / Oxc：<https://vite.dev/>
