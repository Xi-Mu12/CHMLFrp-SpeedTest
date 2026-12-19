//go:build !windows && !linux

package main

// 其他平台沿用原有行为（macOS 不走 systray，这里仅保证编译通过）。
func markTrayReadyWhenAvailable() {
	trayReady.Store(true)
}
