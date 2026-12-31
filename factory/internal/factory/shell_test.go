package factory

import (
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"
)

// 引用符で囲んだ実行ファイルのパス（空白を含むことがある）を、OSのシェルでそのまま動かせること。
// Windows では Go の既定の引用符を cmd.exe が読めず、マネージャーのモックエージェントが動かなかった（Windows の CI で見つかった）。
func TestShellRunsQuotedPath(t *testing.T) {
	goexe, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go が見つからない")
	}
	r := Shell(t.TempDir(), time.Minute, nil, `"`+goexe+`" env GOOS`)
	if !r.OK() || strings.TrimSpace(r.Output) != runtime.GOOS {
		t.Fatalf("引用符つきのコマンドが動かない: code=%d out=%q", r.Code, r.Output)
	}
	if r := Shell(t.TempDir(), time.Minute, nil, `"`+goexe+`" no-such-command`); r.OK() {
		t.Fatal("失敗するコマンドは失敗として返すはず")
	}
}
