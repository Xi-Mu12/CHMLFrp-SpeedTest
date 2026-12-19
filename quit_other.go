//go:build !windows && !linux && !darwin

package main

import (
	"context"
	"os"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// 其他平台（非本项目发布目标）沿用 Wails 默认退出；关闭流程不再额外拦截。
const wailsDefaultQuitSafe = true

func quitApplication(ctx context.Context) {
	if ctx == nil {
		os.Exit(0)
	}
	runtime.Quit(ctx)
}
