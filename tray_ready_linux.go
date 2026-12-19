//go:build linux

package main

import (
	"time"

	"github.com/godbus/dbus/v5"
)

// markTrayReadyWhenAvailable：energye/systray 在 Linux 上会在连接/注册 D-Bus
// 之前就无条件触发 onReady（哪怕根本没有 D-Bus 或没有托盘宿主）。如果据此把
// trayReady 置 true，「关闭即隐藏」会把窗口藏到没有图标的地方。
//
// 这里改为异步探测 StatusNotifierWatcher 是否真的存在并且有宿主注册，
// 确认后再标记可用；超时仍不可用则保持 false（关闭时降级为询问）。
func markTrayReadyWhenAvailable() {
	go func() {
		for i := 0; i < 20; i++ {
			if linuxStatusNotifierHostReady() {
				trayReady.Store(true)
				return
			}
			time.Sleep(500 * time.Millisecond)
		}
	}()
}

func linuxStatusNotifierHostReady() bool {
	conn, err := dbus.SessionBus()
	if err != nil || conn == nil {
		return false
	}
	var hasOwner bool
	if err := conn.BusObject().Call(
		"org.freedesktop.DBus.NameHasOwner", 0, "org.kde.StatusNotifierWatcher",
	).Store(&hasOwner); err != nil || !hasOwner {
		return false
	}
	v, err := conn.Object(
		"org.kde.StatusNotifierWatcher", "/StatusNotifierWatcher",
	).GetProperty("org.kde.StatusNotifierWatcher.IsStatusNotifierHostRegistered")
	if err != nil {
		return false
	}
	registered, ok := v.Value().(bool)
	return ok && registered
}
