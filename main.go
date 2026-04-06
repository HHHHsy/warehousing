package main

import (
	"context"
	"embed"
	"hrxcy-ytogo/users"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// Create an instance of the app structure
	app := NewApp()

	// 实例化你拆分出来的 users 模块
	usersApp := users.NewUsersApp()

	// Create application with options
	err := wails.Run(&options.App{
		Title:     "自动入库系统",
		Width:     1024,
		Height:    768,
		MinWidth:  400,
		MinHeight: 300,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup: func(ctx context.Context) {
			// 初始化主 App
			app.startup(ctx)
			// 如果 UsersApp 也需要 ctx，在这里初始化（目前不需要，但预留好习惯）
			// usersApp.Startup(ctx)
		},
		Bind: []interface{}{
			app,
			usersApp, // 把拆分出来的 UsersApp 直接绑定给 Wails！
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
