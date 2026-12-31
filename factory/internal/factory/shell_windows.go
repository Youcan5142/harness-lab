package factory

import (
	"context"
	"os/exec"
	"syscall"
)

// shellCmd は cmd.exe に1行のコマンドを渡す。Go の既定の引用符（\"）は cmd.exe が読めないので、
// コマンドの行を自分で組む（"C:\Program Files\…\factory.exe" mock-manager のような行がそのまま動く）。
func shellCmd(ctx context.Context, command string) *exec.Cmd {
	c := exec.CommandContext(ctx, "cmd.exe")
	c.SysProcAttr = &syscall.SysProcAttr{CmdLine: `cmd.exe /d /s /c "` + command + `"`}
	return c
}
