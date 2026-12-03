// main.go 定义应用入口：组装 Wails 应用、注册服务与窗口，并启动前端事件推送。
//
// 启动顺序：注册事件类型 → 初始化 backend/initial（路径与数据库）→ 创建应用
// → 创建主窗口 → 异步推送时间事件 → 进入事件循环。
// 包注释统一写在 greetservice.go。

package main

import (
	"embed"
	"log"
	"market-ruler/backend/initial"
	"market-ruler/backend/pkg/migrator"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// 前端构建产物（vite build 输出到 frontend/dist）整体内嵌进二进制，
// 由下方 AssetOptions.Handler 对外提供静态文件服务，无需额外部署前端。
//
//go:embed all:frontend/dist
var assets embed.FS

// init 在 main 之前执行：注册自定义事件类型并初始化后端基础设施。
// 初始化失败时 MustGet 会直接 panic，避免带着不可用状态进入主流程。
func init() {
	// 前端 Events.On("time", ...) 依赖该事件类型在启动阶段注册完成
	application.RegisterEvent[string]("time")

	// 初始化用户数据目录（$HOME/market-ruler/data、logs）与 SQLite / DuckDB 连接
	initial.MustGet()
	migrator.Migrate()
}

// main 创建并运行应用实例，直至窗口关闭。
func main() {
	// 应用级配置：名称、描述、暴露给前端的 Go 服务，以及内嵌资源的静态文件处理器
	app := application.New(application.Options{
		Name:        "market-ruler",
		Description: "A demo of using raw HTML & CSS",
		Services: []application.Service{
			application.NewService(&GreetService{}),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	// 主窗口：隐藏式标题栏 + 半透明背景；URL 为根路径，由上面的内嵌资源服务提供 index.html
	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "Window 1",
		Width:  1000,
		Height: 618,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		BackgroundColour: application.NewRGB(6, 7, 15),
		URL:              "/",
	})

	// 每秒向前端广播一次当前时间（RFC1123 格式），供页面底部时钟展示
	go func() {
		for {
			now := time.Now().Format(time.RFC1123)
			app.Event.Emit("time", now)
			time.Sleep(time.Second)
		}
	}()

	// 进入事件循环；返回非 nil 说明应用异常退出，记录后终止进程
	err := app.Run()

	if err != nil {
		log.Fatal(err)
	}
}
