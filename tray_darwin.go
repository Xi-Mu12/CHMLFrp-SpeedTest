//go:build darwin

package main

/*
#cgo darwin CFLAGS: -DDARWIN -x objective-c -fobjc-arc
#cgo darwin LDFLAGS: -framework Cocoa
#include <stdlib.h>
#include "tray_darwin.h"
*/
import "C"

import "unsafe"

// trayOwner 供 C 回调拿到 App 实例。只会在启动时写入一次，之后只读。
var trayOwner *App

// startTray 创建 macOS 原生菜单栏图标。实际创建由 Objective-C 侧
// 异步调度到主线程，不会阻塞 Wails 的启动流程。
func (a *App) startTray() {
	trayOwner = a
	if len(trayIconData) == 0 {
		C.chmlTrayStart(nil, 0)
		return
	}
	C.chmlTrayStart((*C.char)(unsafe.Pointer(&trayIconData[0])), C.int(len(trayIconData)))
}

//export chmlTrayOnReady
func chmlTrayOnReady() {
	trayReady.Store(true)
	if a := trayOwner; a != nil {
		C.chmlTraySetAutostartChecked(boolToCInt(a.autostartEnabled()))
	}
}

//export chmlTrayOnToggle
func chmlTrayOnToggle() {
	if a := trayOwner; a != nil {
		a.toggleWindow()
	}
}

//export chmlTrayOnShow
func chmlTrayOnShow() {
	if a := trayOwner; a != nil {
		a.showWindow()
	}
}

//export chmlTrayOnToggleAutostart
func chmlTrayOnToggleAutostart() {
	a := trayOwner
	if a == nil {
		return
	}
	enable := !a.autostartEnabled()
	if err := a.SetAutostart(enable); err != nil {
		return
	}
	C.chmlTraySetAutostartChecked(boolToCInt(enable))
}

//export chmlTrayOnQuit
func chmlTrayOnQuit() {
	if a := trayOwner; a != nil {
		a.QuitApp()
	}
}

func boolToCInt(v bool) C.int {
	if v {
		return 1
	}
	return 0
}

// quitTray 移除菜单栏图标；由 Objective-C 侧调度到主线程执行。
func quitTray() {
	C.chmlTrayQuit()
}
