//go:build linux

package main

import (
	"context"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// platformShowWindow 恢复并前置主窗口。
//
// Linux 上 Wails 的 WindowIsMinimised 会直接同步查询 GTK，WindowSetAlwaysOnTop
// 直接调用 gtk_window_set_keep_above，均未调度到 GTK 主线程，不能在后台 goroutine
// / 托盘回调里调用。WindowUnminimise 已经通过 g_idle_add 在主线程执行
// gtk_window_present（恢复、前置并置顶），再调用同样走主线程的 WindowShow。
func platformShowWindow(ctx context.Context) {
	runtime.WindowUnminimise(ctx)
	runtime.WindowShow(ctx)
}
