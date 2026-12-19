package main

import (
	"context"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// autoQuitAfter 为未授权版本的自动关闭时限；设为 0 可关闭该行为。
const autoQuitAfter = 10 * time.Second

// App 暴露给前端的桌面能力：原生全屏切换与应用退出。
type App struct {
	ctx             context.Context
	mu              sync.Mutex
	fullscreen      bool
	autoQuitStarted bool
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.mu.Lock()
	a.ctx = ctx
	a.mu.Unlock()
}

// startAutoQuit 在窗口就绪（OnDomReady）后开始计时，
// 避免较重页面在 WebView 初始化阶段耗尽自动关闭时限。
func (a *App) startAutoQuit() {
	if autoQuitAfter <= 0 {
		return
	}
	a.mu.Lock()
	if a.autoQuitStarted || a.ctx == nil {
		a.mu.Unlock()
		return
	}
	a.autoQuitStarted = true
	ctx := a.ctx
	a.mu.Unlock()

	time.AfterFunc(autoQuitAfter, func() {
		runtime.Quit(ctx)
	})
}

func (a *App) context() context.Context {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.ctx
}

// ToggleFullscreen 在窗口全屏与还原之间切换，并返回切换后的状态。
func (a *App) ToggleFullscreen() bool {
	a.mu.Lock()
	defer a.mu.Unlock()

	next := !a.fullscreen
	if next {
		runtime.WindowFullscreen(a.ctx)
	} else {
		runtime.WindowUnfullscreen(a.ctx)
	}
	a.fullscreen = next
	return a.fullscreen
}

// SetFullscreen 显式进入或退出全屏（供 Esc 退出全屏等场景使用）。
func (a *App) SetFullscreen(fullscreen bool) bool {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.fullscreen != fullscreen {
		if fullscreen {
			runtime.WindowFullscreen(a.ctx)
		} else {
			runtime.WindowUnfullscreen(a.ctx)
		}
		a.fullscreen = fullscreen
	}
	return a.fullscreen
}

// Quit 退出桌面应用。
func (a *App) Quit() {
	runtime.Quit(a.context())
}
