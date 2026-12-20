//go:build windows

package main

import "testing"

func TestInstallerCommandKeepsDUnquoted(t *testing.T) {
	cmd := installerCommand(`C:\Users\a b\AppData\Local\Temp\setup.exe`, `D:\CHMLFrp 测速`)
	if cmd.SysProcAttr == nil {
		t.Fatal("SysProcAttr 未设置，/D= 会由 exec.Command 自动加引号")
	}
	want := `"C:\Users\a b\AppData\Local\Temp\setup.exe" /S /D=D:\CHMLFrp 测速`
	if got := cmd.SysProcAttr.CmdLine; got != want {
		t.Fatalf("命令行不符\n got: %s\nwant: %s", got, want)
	}
}

func TestInstallerCommandNormalizesTarget(t *testing.T) {
	cases := map[string]string{
		`D:\CHMLFrp 测速\`: `D:\CHMLFrp 测速`,
		`C:\App`:         `C:\App`,
		`D:\`:            `D:\`,
	}
	for in, wantDir := range cases {
		cmd := installerCommand(`C:\setup.exe`, in)
		want := `C:\setup.exe /S /D=` + wantDir
		if got := cmd.SysProcAttr.CmdLine; got != want {
			t.Fatalf("target %q: got %q, want %q", in, got, want)
		}
	}
}
