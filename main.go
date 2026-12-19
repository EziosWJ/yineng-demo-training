package main

import (
	"context"
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	appTitle      = "霍州煤电集团亿能电气_矿用高压真空配电装置三维仿真实训系统"
	defaultWidth  = 1600
	defaultHeight = 900
	minWidth      = 1200
	minHeight     = 700
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := NewApp()

	shell, err := newDesktopShell()
	if err != nil {
		log.Fatal(err)
	}

	err = wails.Run(&options.App{
		Title:         appTitle,
		Width:         defaultWidth,
		Height:        defaultHeight,
		MinWidth:      minWidth,
		MinHeight:     minHeight,
		DisableResize: false,
		Fullscreen:    false,
		Frameless:     false,
		StartHidden:   false,
		// 与三维场景底色保持一致，避免启动瞬间白屏闪烁
		BackgroundColour: &options.RGBA{R: 11, G: 18, B: 34, A: 1},
		AssetServer: &assetserver.Options{
			Assets: assets,
			// Wails 层注入：离线资源改写、加载界面、全屏/退出入口、知识产权水印
			Middleware: shell.middleware,
		},
		// 暴露原生全屏切换与退出应用
		OnStartup: app.startup,
		OnDomReady: func(ctx context.Context) {
			// 窗口就绪后显式居中（Windows 端 Wails 也会在创建时居中）
			runtime.WindowCenter(ctx)
			// 未授权版本从窗口实际就绪开始计时，10 秒后自动关闭
			app.startAutoQuit()
		},
		Bind: []interface{}{app},
		// 生产环境关闭浏览器默认右键菜单；同时不启用 devtools，也不挂载多余原生菜单
		EnableDefaultContextMenu: false,
	})

	if err != nil {
		log.Fatal(err)
	}
}
