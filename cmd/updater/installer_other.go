//go:build !windows

package main

import "os/exec"

// installerCommand 非 Windows 不支持安装包静默升级（主程序仅 Windows 走这条路），
// 保留实现以便 cmd/updater 在三端都能编译。
func installerCommand(setupPath, targetDir string) *exec.Cmd {
	_ = targetDir
	return exec.Command(setupPath, "/S")
}
