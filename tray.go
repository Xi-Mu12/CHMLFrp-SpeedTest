package main

import (
	"sync/atomic"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// 托盘状态：窗口当前是否处于“已隐藏到托盘”的状态。
// 用原子变量记录，避免 systray 回调线程与 Wails 主线程竞争。
var windowHidden int32

// trayReady 表示托盘是否真的初始化成功。Linux 上 energye/systray 会在连接
// D-Bus 之前就触发 onReady，因此改为探测 StatusNotifierWatcher 宿主确认可用；
// 托盘不可用时“关闭即隐藏”会把窗口藏到找不回来，需要降级为询问。
var trayReady atomic.Bool

// trayIconData 由平台分支文件提供（icon_windows.go / icon_unix.go）：
// Windows 用 icon.ico，macOS / Linux 用 appicon.png。

// startTray / quitTray 由平台分支文件提供：
//   - tray_systray.go：Windows / Linux 使用 energye/systray；
//   - tray_darwin.go：macOS 使用原生 NSStatusItem。
//
// macOS 不能使用 energye/systray：它会在非主线程调用 [NSApp run] 并替换
// Wails 的 NSApplicationDelegate，导致启动即闪退，也会破坏 Wails 的退出流程。

// autostartEnabled 读取开机自启状态，读取失败时返回 false。
func (a *App) autostartEnabled() bool {
	on, err := a.GetAutostart()
	if err != nil {
		return false
	}
	return on
}

// toggleWindow 在“显示”与“隐藏”之间切换主窗口。
func (a *App) toggleWindow() {
	if atomic.LoadInt32(&windowHidden) == 1 {
		a.showWindow()
		return
	}
	a.hideWindow()
}

// showWindow 恢复、显示并前置主窗口（若已最小化则先取消最小化）。
// 平台差异（线程亲和性）由 platformShowWindow 处理。
func (a *App) showWindow() {
	if a.ctx == nil {
		return
	}
	platformShowWindow(a.ctx)
	atomic.StoreInt32(&windowHidden, 0)
}

// hideWindow 隐藏主窗口到托盘（任务栏不再显示）。
func (a *App) hideWindow() {
	if a.ctx == nil {
		return
	}
	runtime.WindowHide(a.ctx)
	atomic.StoreInt32(&windowHidden, 1)
}

// HideToTray 供前端调用：点击标题栏“×”时隐藏到托盘而不退出。
func (a *App) HideToTray() {
	a.hideWindow()
}

// QuitApp 供前端调用：真正退出程序（会关闭托盘）。
func (a *App) QuitApp() {
	// 重复调用（托盘菜单 + 前端弹窗）只执行一次；同时让 OnBeforeClose 放行。
	if !a.quitting.CompareAndSwap(false, true) {
		return
	}
	// 让正在跑的测速收尾，并兜底杀掉 frpc / 删除临时隧道，避免残留进程与配额占用
	atomic.AddInt64(&a.speedRun, 1)
	atomic.AddInt64(&a.preferRun, 1)
	a.CleanupBandwidth()
	quitTray()
	// quitApplication 按平台保证在主线程/UI 线程安全执行退出。
	quitApplication(a.ctx)
}
