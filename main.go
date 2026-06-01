package main

import (
	"embed"
	_ "embed"
	"log/slog"
	"os"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	wailsEvents "github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"demo01/config"
	"demo01/events"
	"demo01/repository"
	"demo01/services/file"
	"demo01/services/greet"
	"demo01/services/notification"
	"demo01/services/todo"
	"demo01/utils"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var trayIcon []byte

func init() {
	// Register a custom event whose associated data type is string.
	// This is not required, but the binding generator will pick up registered events
	// and provide a strongly typed JS/TS API for them.
	application.RegisterEvent[string](events.Time)
	application.RegisterEvent[string](events.ConfirmClose)
	application.RegisterEvent[string](events.CloseConfirmed)
}

// main function serves as the application's entry point. It initializes the application, creates a window,
// and starts a goroutine that emits a time-based event every second. It subsequently runs the application and
// logs any error that might occur.
func main() {
	cfg := config.Get()
	utils.InitLogger(cfg.LogDir, cfg.LogLevel)

	slog.Info("app starting", "db", cfg.DBPath, "logDir", cfg.LogDir)

	repository.InitDB()

	// 初始化原生系统通知服务
	notifier := notifications.New()
	notifService := notification.New(notifier)

	app := application.New(application.Options{
		Name:        "demo01",
		Description: "A demo of using raw HTML & CSS",
		Services: []application.Service{
			application.NewService(&greet.GreetService{}),
			application.NewService(&todo.TodoService{}),
			application.NewService(&file.FileService{}),
			application.NewService(notifService),
			application.NewService(notifier),
		},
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
	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "demo01",
		Width:  1000,
		Height: 680,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		BackgroundColour: application.NewRGB(27, 38, 54),
		URL:              "/",
	})

	// 拦截窗口关闭，隐藏到托盘
	var closeConfirmed bool
	win.RegisterHook(wailsEvents.Common.WindowClosing, func(event *application.WindowEvent) {
		if closeConfirmed {
			return
		}
		event.Cancel()
		win.Hide()
	})

	// 前端确认关闭后，设置标志并真正关闭
	app.Event.On(events.CloseConfirmed, func(_ *application.CustomEvent) {
		closeConfirmed = true
		win.Close()
	})

	// 创建系统托盘
	tray := app.SystemTray.New()
	tray.SetTooltip("demo01")
	tray.SetIcon(trayIcon)

	// 双击托盘图标 → 切换窗口显示/隐藏
	tray.OnDoubleClick(func() {
		if win.IsVisible() {
			win.Hide()
		} else {
			win.Center()
			win.Show()
		}
	})

	// 右击托盘菜单
	menu := application.NewMenu()
	menu.Add("显示界面").OnClick(func(ctx *application.Context) {
		win.Center()
		win.Show()
	})
	menu.AddSeparator()
	menu.Add("退出").OnClick(func(ctx *application.Context) {
		app.Event.Emit(events.ConfirmClose, "")
	})
	tray.SetMenu(menu)

	// Create a goroutine that emits an event containing the current time every second.
	// The frontend can listen to this event and update the UI accordingly.
	go func() {
		for {
			now := time.Now().Format(time.RFC1123)
			app.Event.Emit(events.Time, now)
			time.Sleep(time.Second)
		}
	}()

	// Run the application. This blocks until the application has been exited.
	slog.Info("app running...")
	err := app.Run()

	if err != nil {
		slog.Error("app exited with error", "error", err)
	
		os.Exit(1)
	}
	slog.Info("app exited normally")

}
