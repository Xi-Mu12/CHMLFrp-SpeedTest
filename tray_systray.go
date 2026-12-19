//go:build !darwin

package main

import (
	"runtime"

	"github.com/energye/systray"
)

// startTray 启动系统托盘。必须在 Wails 的 OnStartup 之后调用，
// 因为回调里要用到 a.ctx 来操作窗口。
//
// macOS 使用 tray_darwin.go 的原生实现，不走这里。
func (a *App) startTray() {
	go func() {
		// Windows 托盘窗口/消息循环必须在同一个 OS 线程上；energye/systray
		// 的包 init 只锁了主 goroutine，这里运行在新 goroutine 中必须自己锁定。
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		// 托盘库在无 D-Bus / 极端异常时可能 panic，不能让它拖垮整个应用。
		defer func() {
			_ = recover() // 保留栈信息无意义，托盘失败后 trayReady 保持 false 即可
		}()
		systray.Run(func() {
			// onReady：真正初始化图标与菜单
			onTrayReady(a)
		}, func() {
			// onExit：托盘退出时无需额外处理，程序即将结束
		})
	}()
}

// onTrayReady 在 systray 初始化完成后执行：设置图标、标题、菜单、点击行为。
func onTrayReady(a *App) {
	markTrayReadyWhenAvailable()
	if len(trayIconData) > 0 {
		systray.SetIcon(trayIconData)
	}
	systray.SetTitle("CHMLFrp 测速")
	systray.SetTooltip("CHMLFrp 网络测速工具")

	// 左键单击：显示/隐藏主窗口切换
	systray.SetOnClick(func(menu systray.IMenu) {
		a.toggleWindow()
	})
	// 右键：弹出菜单
	systray.SetOnRClick(func(menu systray.IMenu) {
		_ = menu.ShowMenu()
	})

	// 右键菜单项
	mShow := systray.AddMenuItem("显示主窗口", "恢复并前置主窗口")
	mAutostart := systray.AddMenuItemCheckbox("开机自启", "开机时自动启动", a.autostartEnabled())
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("退出程序", "完全退出 CHMLFrp 测速")

	mShow.Click(func() {
		a.showWindow()
	})
	mAutostart.Click(func() {
		enable := !mAutostart.Checked()
		if err := a.SetAutostart(enable); err != nil {
			return
		}
		if enable {
			mAutostart.Check()
		} else {
			mAutostart.Uncheck()
		}
	})
	mQuit.Click(func() {
		// 退出清理可能阻塞最多约 3 秒，不能卡住托盘回调线程/消息循环。
		go a.QuitApp()
	})
}

// quitTray 在退出流程中关闭托盘事件循环。
func quitTray() {
	systray.Quit()
}
