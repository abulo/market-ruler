package main

import (
	"embed"
	"log"
	"log/slog"
	"runtime"
	"time"

	"market-ruler/backend/initial"
	"market-ruler/backend/pkg/logger"
	"market-ruler/backend/pkg/migrator"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Wails uses Go's `embed` package to embed the frontend files into the binary.
// Any files in the frontend/dist folder will be embedded into the binary and
// made available to the frontend.
// See https://pkg.go.dev/embed for more information.

//go:embed all:frontend/dist
var assets embed.FS

func init() {
	// Register a custom event whose associated data type is string.
	// This is not required, but the binding generator will pick up registered events
	// and provide a strongly typed JS/TS API for them.
	application.RegisterEvent[string]("time")

	// 初始化用户数据目录（$HOME/market-ruler/data、logs）与 SQLite / DuckDB 连接
	paths := initial.MustGet().Paths()

	// 日志必须在建库之后（需要 LogDir）、迁移之前初始化：
	// 这样迁移期的 SQL 与 Wails runtime 日志都会落到同一个按日切分的文件里
	lg, err := logger.New(logger.Option{
		Dir:      paths.LogDir,
		Prefix:   initial.AppName,
		Level:    logger.LevelFromEnv("LOG_LEVEL", slog.LevelInfo),
		Console:  true, // 开发/终端启动时可同步看 stderr，打包后无副作用
		KeepDays: 14,
	})
	if err != nil {
		log.Fatalf("初始化日志失败: %v", err)
	}
	logger.Set(lg)
	slog.SetDefault(lg.Slog()) // 任何用默认 slog 的第三方库也走同一出口
	log.SetOutput(lg.Writer()) // 接管标准库 log（migrator、Wails 少量 log.Println）
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)

	logger.Info("应用启动",
		"app", initial.AppName,
		"log_dir", paths.LogDir,
		"sqlite", paths.SQLitePath,
		"duckdb", paths.DuckPath,
		"log_level", logger.LevelFromEnv("LOG_LEVEL", slog.LevelInfo).String(),
	)

	if err := migrator.Migrate(); err != nil {
		logger.Error("数据库迁移失败", "err", err.Error())
	}
}

// main function serves as the application's entry point. It initializes the application, creates a window,
// and starts a goroutine that emits a time-based event every second. It subsequently runs the application and
// logs any error that might occur.
func main() {

	// Create a new Wails application by providing the necessary options.
	// Variables 'Name' and 'Description' are for application metadata.
	// 'Assets' configures the asset server with the 'FS' variable pointing to the frontend files.
	// 'Bind' is a list of Go struct instances. The frontend has access to the methods of these instances.
	// 'Mac' options tailor the application when running an macOS.
	app := application.New(application.Options{
		Name:        "market-ruler",
		Description: "Market Ruler — 跨平台桌面金融客户端：本地行情数据管理与分析",
		Services: []application.Service{
			application.NewService(&GreetService{}),
		},
		// 注入自研 logger：Wails runtime（启动信息、平台信息、asset server、message processor）
		// 全部走这一出口；不注入时 Release 构建会退化为 io.Discard，日志直接丢失
		Logger: logger.L(),
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	// Create a new window with the necessary options.
	// 'Title' is the title of the window.
	// 'Mac' options tailor the window when running on macOS.
	// 'BackgroundColour' is the background colour of the window.
	// 'URL' is the URL that will be loaded into the webview.
	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "Market Ruler",
		// Window sized to the golden ratio (1000 / 618 ≈ 1.618).
		Width:  1000,
		Height: 618,
		Mac: application.MacWindow{
			// InvisibleTitleBarHeight: 50,
			Backdrop: application.MacBackdropTranslucent,
			TitleBar: application.MacTitleBarHidden,
		},
		BackgroundColour: application.NewRGB(6, 7, 15),
		URL:              "/",
		// 禁止右键菜单：该选项只在 Windows(WebView2) 生效（wails v3.1.0 未实现 mac/linux 分支），
		// macOS / Linux 由 index.html 里 contextmenu 的 preventDefault 负责，两处配合实现三平台一致。
		// DefaultContextMenuDisabled: true,
	})

	// 菜单栏：右键菜单被禁后没有入口打开 Web Inspector，这里给一个「视图 → 打开开发者工具」。
	// dev 构建（!production）下 OpenDevTools 角色生成真实菜单项（Alt+Command+I）；
	// production 构建下 NewOpenDevToolsMenuItem() 返回 nil，AddRole 会跳过，发布包里自然没有这一项。
	menu := application.NewMenu()
	if runtime.GOOS == "darwin" {
		// macOS 要求第一个子菜单是应用菜单，否则「关于/退出」等标准项会被塞进别的菜单里
		menu.AddRole(application.AppMenu)
	}
	viewMenu := menu.AddSubmenu("视图")
	viewMenu.AddRole(application.OpenDevTools)
	viewMenu.AddSeparator()
	viewMenu.AddRole(application.ToggleFullscreen)
	app.Menu.Set(menu)

	// Create a goroutine that emits an event containing the current time every second.
	// The frontend can listen to this event and update the UI accordingly.
	go func() {
		for {
			now := time.Now().Format(time.DateTime)
			app.Event.Emit("time", now)
			time.Sleep(time.Second)
		}
	}()

	// Run the application. This blocks until the application has been exited.
	err := app.Run()

	// 退出前收尾：记录退出原因、关闭数据库与日志文件句柄
	logger.Info("应用退出", "err", errString(err))
	if closeErr := initial.MustGet().Proxy().CloseAll(); closeErr != nil {
		logger.Warn("关闭数据库连接失败", "err", closeErr.Error())
	}
	_ = logger.Get().Close()

	// If an error occurred while running the application, log it and exit.
	if err != nil {
		log.Fatal(err)
	}
}

// errString 把 error 转成日志字段用的字符串，避免 nil 被格式化成语义不明的 "<nil>"
func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
