//go:build windows

package main

import (
	"os/exec"
	"strings"
	"syscall"
)

// installerCommand 构造 NSIS 静默安装命令，并把 /D= 指向当前程序所在目录。
//
// NSIS 要求 /D= 必须是命令行最后一个参数且路径不能加引号（即使含空格）。
// exec.Command 会自动给含空格的参数加引号，这里改为自行拼接原始命令行，
// 通过 CreateProcess 的 lpCommandLine 原样传入。
func installerCommand(setupPath, targetDir string) *exec.Cmd {
	cmd := exec.Command(setupPath)
	dir := strings.TrimRight(targetDir, `\`)
	if len(dir) == 2 && dir[1] == ':' {
		dir += `\` // 保留盘符根目录，例如 D:\
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CmdLine: syscall.EscapeArg(setupPath) + " /S /D=" + dir,
	}
	return cmd
}
