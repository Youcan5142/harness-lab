//go:build !windows

package factory

import (
	"context"
	"os/exec"
)

// shellCmd は bash に1行のコマンドを渡す。
func shellCmd(ctx context.Context, command string) *exec.Cmd {
	return exec.CommandContext(ctx, "/bin/bash", "-c", command)
}
