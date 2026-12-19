//go:build !windows && !linux

package main

import (
	"context"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// platformShowWindow 恢复并前置主窗口。
//
// macOS 的 WindowIsMinimised 是未经主线程调度的同步 AppKit 调用，不能从托盘回调
// / 绑定 goroutine 调用；WindowUnminimise / WindowShow / WindowSetAlwaysOnTop
// 都会异步切到主线程，因此这里不再先查询最小化状态，直接取消最小化即可。
func platformShowWindow(ctx context.Context) {
	runtime.WindowUnminimise(ctx)
	runtime.WindowShow(ctx)
	runtime.WindowSetAlwaysOnTop(ctx, true)
	runtime.WindowSetAlwaysOnTop(ctx, false)
}
