//go:build windows

package main

// markTrayReadyWhenAvailable：Windows 的 systray 只有在窗口/菜单初始化成功后
// 才会调用 onReady，因此这里可以直接标记托盘可用。
func markTrayReadyWhenAvailable() {
	trayReady.Store(true)
}
