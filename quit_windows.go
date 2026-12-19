//go:build windows

package main

import (
	"context"
	"os"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// Windows 上 Wails 的 Quit 会通过 Invoke 把退出消息投递到 UI 主线程，
// 本身是线程安全的，因此关闭流程仍可交给 Wails 默认实现。
const wailsDefaultQuitSafe = true

// quitApplication 让 Wails 通过 UI 线程消息循环退出。
func quitApplication(ctx context.Context) {
	if ctx == nil {
		os.Exit(0)
	}
	runtime.Quit(ctx)
}
