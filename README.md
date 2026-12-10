# market-ruler

基于 **Wails v3 + Go + Vue 3 + TypeScript** 的跨平台桌面金融客户端（Windows / macOS / Linux）。
后端用 GORM 管理 SQLite 与嵌入式 DuckDB 两套数据库，前端用 Vue 3 + Vue Router + Pinia + Tailwind CSS v4
构建，最终打包成单文件可执行程序（前端资源通过 `go:embed` 内嵌）。

> 当前处于脚手架 / 数据层搭建阶段：后端已完成初始化、模型定义与自动迁移，
> 前端保留了 Wails 模板的示例页面（HelloWorld + Pinia 计数器）作为路由与状态管理的活样例。

## 技术栈

| 层次 | 选型 |
| --- | --- |
| 桌面框架 | Wails v3.1.0（`github.com/wailsapp/wails/v3`） |
| 后端语言 | Go 1.27 |
| 数据库 | SQLite（`gorm.io/driver/sqlite`）+ 嵌入式 DuckDB（`github.com/alifiroozi80/duckdb`），两者均为 **cgo** |
| ORM / 迁移 | GORM v1.31 + `AutoMigrate` |
| 前端框架 | Vue 3.5 + TypeScript 6 + Vue Router 5（hash 模式）+ Pinia 4 |
| 样式 | Tailwind CSS v4（`@tailwindcss/vite`，设计令牌写在 `@theme`） |
| 构建 | Vite 8（Rolldown 打包 + Oxc 转译/压缩 + lightningcss） |
| 包管理 | pnpm 12（前端）、Go Modules（后端） |
| 质量工具 | ESLint 10（flat config）+ Stylelint 18 + Prettier 3 + vue-tsc |
| 交叉编译 | Docker 双镜像（`wails-cross` / `wails-cross-arm64`） |
| CI / 发布 | GitHub Actions（`ci.yml` / `release.yml`） |

## 目录结构

```
market-ruler/
├── main.go                    # 应用入口：创建 Wails 应用、窗口、内嵌前端资源
├── greetservice.go            # 示例服务（暴露给前端调用的 Go 方法）
├── Taskfile.yml               # 顶层任务入口（build/run/dev/package/build:cross/setup:docker）
├── backend/
│   ├── initial/init.go        # 启动期初始化：目录、SQLite/DuckDB 连接、全局单例
│   ├── pkg/migrator/          # GORM AutoMigrate
│   ├── pkg/model/             # 数据模型（stock / area / industry / product / block 及其关联表）
│   └── pkg/null/              # 可空基础类型（null.String / null.Int64 / null.DateTime ...）
├── build/
│   ├── config.yml             # 应用元信息、dev 模式配置
│   ├── Taskfile.yml           # 公共任务：生成 bindings、构建前端、构建镜像
│   ├── darwin|windows|linux/  # 各平台构建与打包任务（dmg / nsis / appimage / deb ...）
│   ├── docker/                # 交叉编译镜像（Dockerfile.cross / Dockerfile.arm64）
│   └── appicon.png|.icon      # 图标源文件
├── frontend/
│   ├── src/
│   │   ├── main.ts            # 挂载 Vue + Pinia + Router
│   │   ├── App.vue            # 应用外壳（背景层 + 导航 + RouterView）
│   │   ├── router/            # 路由（hash 模式，含懒加载与兜底重定向）
│   │   ├── stores/            # Pinia 仓库
│   │   ├── views/             # 页面（HomeView / AboutView）
│   │   ├── components/        # 组件
│   │   ├── assets/main.css    # Tailwind 入口 + @theme 设计令牌 + @layer base 外壳
│   │   └── bindings/          # 后端生成的 TS 绑定（不入库，构建时生成）
│   ├── scripts/strip-binding-ext.mjs   # 去掉 bindings 中相对导入的 .js 后缀
│   ├── eslint.config.js / .stylelintrc.json / .prettierrc.json
│   └── vite.config.ts
├── scripts/cross-build.sh     # 五目标交叉编译（宿主编排 + 容器内编译）
├── .github/workflows/         # ci.yml / release.yml
└── dist/                      # 交叉编译产物（不入库）
```

应用元信息（产品名 / 公司 / bundle id / 版本 / 版权）**只在 `build/config.yml` 维护**：

| 字段 | 当前值 |
| --- | --- |
| `companyName` | `quant` |
| `productName` | `Market Ruler` |
| `productIdentifier` | `com.abulo.marketruler` |
| `version` | `0.1.0` |

改完执行 `wails3 task common:update:build-assets`，会重新生成 `build/windows/info.json`、
`build/darwin/Info*.plist`、`build/ios/*`、`build/linux/desktop`、`build/linux/nfpm/nfpm.yaml`
——这些文件由生成器覆盖，不要手改。

macOS 的 `.app` 包名（Finder 里显示的名字）取 `productName`，由
`build/darwin/Taskfile.yml` 的 `APP_BUNDLE_NAME` 控制（默认 `Market Ruler`，可用
`APP_BUNDLE_NAME=xxx wails3 task darwin:package` 覆盖）；包内的可执行文件与命令行产物
仍叫 `market-ruler`，避免出现带空格的二进制名。改 `productName` 时两处要一起改。

## 环境要求

| 依赖 | 版本 | 说明 |
| --- | --- | --- |
| Go | 1.27+ | `go.mod` 声明 `go 1.27.0` |
| Node.js | 22+ | 建议与 CI 一致 |
| pnpm | 12.26.0 | 由 `frontend/package.json` 的 `packageManager` 锁定 |
| Wails CLI | v3.1.0 | `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0` |
| Docker | 任意近期版本 | 仅交叉编译 / 打镜像时需要 |
| 平台依赖 | macOS: Xcode CLT；Linux: GTK3/GTK4 + WebKitGTK 开发包；Windows: WebView2 | 本机 `wails3 build` 需要 |

## 快速开始

```bash
# 1) 安装 Wails CLI（确保 $(go env GOPATH)/bin 在 PATH 中）
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0

# 2) 安装前端依赖（Task 任务会自动执行，也可手动）
cd frontend && pnpm install && cd ..

# 3) 开发模式（热重载，前端 dev server 默认 127.0.0.1:9245）
wails3 task dev
# 换个端口：WAILS_VITE_PORT=9300 wails3 task dev

# 4) 本机构建产物
wails3 task build          # 输出到 bin/
wails3 task package        # 生成平台安装包（dmg / nsis / appimage / deb ...）
```

> 首次构建前不需要手动生成 bindings：`build:frontend` 会先跑 `wails3 generate bindings`
> 写到 `frontend/src/bindings`（该目录已被 `.gitignore` 忽略）。

## 常用命令

| 命令 | 作用 |
| --- | --- |
| `wails3 task dev` | 开发模式（后端热重载 + Vite HMR） |
| `wails3 task build` | 当前平台构建，产物在 `bin/` |
| `wails3 task package` | 生成平台安装包 |
| `wails3 task setup:docker` | 构建交叉编译镜像（`NO_ARM64=1` 可跳过 arm64 镜像） |
| `wails3 task build:cross` | 交叉编译五个目标，产物在 `dist/`（`TARGETS="windows/amd64 linux/arm64"` 可指定） |
| `wails3 task common:update:build-assets` | 改完 `build/config.yml` 后重新生成各平台元信息 |
| `pnpm type:check` | `vue-tsc --noEmit`，前端类型检查 |
| `pnpm lint:eslint` / `lint:prettier` / `lint:stylelint` | 自动修复式检查 |
| `pnpm lint` | Prettier → Stylelint → 类型检查 → ESLint 串行 |
| `sh mod.sh` | `go mod tidy` / `download` / `verify` 等一组模块维护命令 |

> 注意：`pnpm` 相关命令都在 `frontend/` 目录下执行；`pnpm lint:*` 系列带 `--fix` / `--write`，
> 会**改写文件**。CI 里用的是只检查的形式（`pnpm exec eslint ./src`、`prettier --check`、`stylelint`），
> 二者不要混用。

## 前端工程约定

- **包管理**：pnpm；`.npmrc` 设置了 `minimum-release-age=10080`（7 天内新发布的版本拒绝安装），
  并对 `@volar/*`、`vue-tsc` 等必要包做了白名单例外。
- **别名**：`@` → `frontend/src`（`vite.config.ts` 的 `resolve.alias` 与 `tsconfig.json` 的 `paths` 双处配置）。
- **导入后缀**：本地/别名导入**一律不写扩展名**，`.vue` / `.css` / `.json` / `.svg` 例外
  （由 ESLint `import-x/extensions` 规则强制）。
- **bindings**：后端生成的绑定放在 `src/bindings`，生成后由 `scripts/strip-binding-ext.mjs`
  去掉相对导入的 `.js` 后缀；该目录同时被 ESLint、Stylelint、Prettier 排除。
- **路由**：`createWebHashHistory`，桌面端从本地资源加载页面，hash 模式避免深链 404；
  `/:pathMatch(.*)*` 兜底重定向到首页。
- **样式**：全部走 Tailwind 工具类，组件内不写 `<style>`；颜色/圆角/字体令牌集中在
  `src/assets/main.css` 的 `@theme`；只保留工具类表达不了的外壳行为（拖动区域、`#app` 布局、安全区）。
  注意底色统一由 `html` 负责，`body` 不要再设背景色。
- **窗口边距**：`body` 的 `padding` 由三个变量控制（`--app-pad-top` / `--app-pad-x` / `--app-pad-bottom`）。
  默认是桌面客户端的紧凑留白（上 16 / 左右 20 / 下 16 px）；macOS 因使用隐藏式标题栏，
  `html[data-os='darwin']` 把顶部加到 44px 避开红绿灯。每一边都写成
  `max(变量, env(safe-area-inset-*))`，所以刘海屏 / 移动端 / 全屏时系统安全区仍然生效，
  而且安全区只在 `body` 处理一次，组件里不要再重复加 `env()`。
  `data-os` 由 `index.html` 里的同步内联脚本（按 UA，iPhone/iPad 先排除）写入，首帧即生效。
- **构建**：Vite 8 内核为 Rolldown，`oxc.target: 'esnext'`、`build.minify: 'oxc'`、
  `cssMinify: 'lightningcss'`；`target: esnext` 意味着不做低版本浏览器降级（桌面 WebView 足够新）。

## 后端架构

### 启动流程

`main.go` 的 `init()` 依次执行：

1. `application.RegisterEvent[string]("time")` —— 注册自定义事件（生成器会产出强类型 TS API）；
2. `initial.MustGet()` —— 计算路径、创建目录、建立数据库连接；
3. `migrator.Migrate()` —— GORM `AutoMigrate` 建表。

随后 `main()` 创建 Wails 应用与窗口（1000×618，macOS 下透明标题栏 + 隐藏式标题按钮），
并把 `frontend/dist` 通过 `//go:embed all:frontend/dist` 内嵌进二进制。

### 初始化与数据库

`backend/initial` 用 `sync.Once` 保证只初始化一次，路径全部预计算：

| 路径 | 值 | 用途 |
| --- | --- | --- |
| `Base` | 可执行文件所在目录 | 读取随程序分发的资源 |
| `DataDir` | `$HOME/market-ruler/data` | SQLite / DuckDB 数据文件 |
| `LogDir` | `$HOME/market-ruler/logs` | 日志 |
| `SQLitePath` / `DuckPath` | 上述目录下的数据库文件 | — |

连接通过 `Proxy`（`sync.Map` 分组的连接池）管理，按 `sqlite` / `duck` 两个 group 取用：
`initial.Global.Proxy().GetSQLite()` / `GetDuck()`。DuckDB 是嵌入式单机库，连接池压到
`MaxOpenConns=2`、`MaxIdleConns=1`，避免多连接各自持有内存。

### 数据模型

`backend/pkg/model` 目前包含股票域的基础表（均带 `TableName()` 显式表名）：
`stock`、`stock_ext`、`area`、`stock_area`、`industry`、`stock_industry`、`product`、
`stock_product`、`block`、`stock_block`。字段大量使用 `backend/pkg/null` 下的可空类型
（`null.String`、`null.Int64`、`null.DateTime` ...），对应数据库的 NULL 语义。

### 前后端通信

Go 侧注册的服务实例通过 bindings 暴露给前端；当前示例为 `GreetService.Greet(name)`，
生成产物在 `frontend/src/bindings`（`import * as GreetService from './greetservice'`）。

## 交叉编译（Docker）

SQLite 与嵌入式 DuckDB 都是 cgo 实现，**不能**用 `CGO_ENABLED=0` / `purego` 编译，
三个平台的编译统一放进 Docker 完成，宿主只负责前端构建、图标与 Windows 资源文件等准备步骤。

```bash
# 1) 一次性构建镜像（arm64 镜像走 qemu，比较慢）
wails3 task setup:docker
wails3 task setup:docker NO_ARM64=1     # 不需要 linux/arm64 时可跳过

# 2) 构建全部目标（产物在 dist/）
wails3 task build:cross
wails3 task build:cross TARGETS="windows/amd64 linux/arm64"

# 等价于直接调脚本
scripts/cross-build.sh darwin/arm64 windows/amd64
```

| 目标 | 镜像 | 工具链 | 产物 |
| --- | --- | --- | --- |
| darwin/amd64、darwin/arm64 | `wails-cross` | Zig cc + macOS SDK | `dist/market-ruler-darwin-<arch>` |
| linux/amd64 | `wails-cross` | 容器内 gcc | `dist/market-ruler-linux-amd64` |
| linux/arm64 | `wails-cross-arm64` | arm64 原生 gcc + GTK4/WebKitGTK | `dist/market-ruler-linux-arm64` |
| windows/amd64 | `wails-cross` | UCRT mingw-w64 gcc + libstdc++ | `dist/market-ruler-windows-amd64.exe` |
| windows/arm64 | — | **不支持**：`duckdb-go-bindings` 无该架构预编译库（脚本自动跳过） | — |

注意事项：

- `linux/arm64` 必须用独立的 `wails-cross-arm64` 镜像：Debian 的 `libwebkitgtk-6.0-dev:arm64`
  与 `:amd64` 不能共存，一个 amd64 镜像里做 multiarch 会把 amd64 的 `.pc` 文件顶掉。
- `windows/amd64` 不能用 Zig 的 mingw：duckdb 的 Windows 静态库基于 UCRT + libstdc++ 构建，
  Zig 自带 libc++ 会报未定义符号 `std::ostream::_M_insert<...>`。
- 容器以宿主 UID 运行（`--user $(id -u):$(id -g)`）并复用宿主 Go 缓存；可用
  `MOUNT_GOMODCACHE=0` 关闭模块缓存挂载、`MOUNT_GOCACHE=1` 额外挂载 build cache。
- 产物是**裸可执行文件**；macOS 需要 `.app` 时在 macOS 上执行 `wails3 task darwin:package`
  （生成 `bin/Market Ruler.app`），需要 dmg 时 `wails3 task darwin:package:dmg`。
- 产物体积 55–85 MB 属正常：duckdb 静态库（C++）被链进二进制。

## 持续集成 / 发布（GitHub Actions）

| 工作流 | 触发 | 内容 |
| --- | --- | --- |
| `.github/workflows/ci.yml` | push `main`、PR、手动 | 两个 job 都先装 GTK/WebKit 头文件。`go` job：`go vet` + `go build`；`frontend` job：生成 bindings 后跑 `type:check` / ESLint / Prettier / Stylelint / `pnpm build` |
| `.github/workflows/release.yml` | push tag `v*`、手动 | buildx + GHA 缓存构建两个交叉编译镜像 → 跑 `scripts/cross-build.sh` → 生成 `SHA256SUMS.txt` → 上传 artifact；tag 触发时创建 GitHub Release |

约定与坑：

- CI 里 ESLint 只用 `pnpm exec eslint ./src`（不带 `--fix`），保证「只报告不修改」。
- **两个 job 都要装 GTK/WebKit 头文件**：`wails3 generate bindings` 会加载 Wails 的 linux 后端
  （cgo + pkg-config），缺 `gtk4.pc` 会直接报 `Package gtk4 was not found`。
- `frontend/src/bindings` 不入库，CI 先 `wails3 generate bindings` 再检查。
- 后端 job 先放一个 `frontend/dist/.gitkeep` 占位，否则 `//go:embed all:frontend/dist` 编译失败
  （因此前后端两个 job 可以并行，不必串行构建前端）。
- 后端命令**不能**用 `./...`：`build/ios`、`build/android` 是 Wails 模板里声明为 `package main`
  却没有 `main()` 的平台入口，`go build ./...` 会报 `function main is undeclared`。
  因此统一写成 `go vet . ./backend/...` / `go build . ./backend/...`。
- Release 产出裸二进制；macOS `.app`/dmg 需在 macOS runner 上另行打包。
- `linux/arm64` 由 qemu 模拟，是流水线最慢的一环（单目标本地约 15 分钟）。

## 已知限制

- `windows/arm64` 无法构建（上游缺少 duckdb 预编译库）。
- 交叉编译产物未签名，Windows/macOS 首次运行需要手动放行。
- `build/ios`、`build/android` 与 `go build ./...` 冲突，仓库内脚本已规避，新增脚本时请注意。
- 示例页面（HelloWorld 计数器）仍是模板内容，业务页面尚未实现。

## 相关链接

- Wails v3 文档：<https://v3.wails.io/>
- Wails 仓库与示例：<https://github.com/wailsapp/wails>
- Tailwind CSS v4：<https://tailwindcss.com/docs>
- Vite 8 / Rolldown：<https://vite.dev/>
