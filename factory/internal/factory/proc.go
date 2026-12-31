package factory

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Result は外部コマンドの結果。
type Result struct {
	Code     int
	Output   string
	Duration time.Duration
	TimedOut bool
}

// OK は終了コード0で、時間切れでもないとき true。
func (r Result) OK() bool { return r.Code == 0 && !r.TimedOut }

// Run は dir でコマンドを動かす。env が nil なら今の環境変数を引き継ぐ。
func Run(dir string, timeout time.Duration, env []string, name string, args ...string) Result {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	if env != nil {
		cmd.Env = env
	}
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	start := time.Now()
	err := cmd.Run()
	r := Result{Output: buf.String(), Duration: time.Since(start)}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		r.TimedOut = true
		r.Code = -1
		return r
	}
	var exit *exec.ExitError
	switch {
	case err == nil:
	case errors.As(err, &exit):
		r.Code = exit.ExitCode()
	default:
		r.Code = -1
		r.Output += "\n" + err.Error()
	}
	return r
}

// Shell は設定ファイルに書いた1行のコマンドを、OSのシェルで動かす。
func Shell(dir string, timeout time.Duration, env []string, command string) Result {
	if runtime.GOOS == "windows" {
		return Run(dir, timeout, env, "cmd.exe", "/d", "/s", "/c", command)
	}
	return Run(dir, timeout, env, "/bin/bash", "-c", command)
}

// linkDir は dst に src へのリンクを作る（作業場所で node_modules を使い回すため）。
// Windows のふつうのアカウントは symlink を作れないので、そのときはジャンクション（mklink /J）にする。
func linkDir(src, dst string) error {
	err := os.Symlink(src, dst)
	if err == nil || runtime.GOOS != "windows" {
		return err
	}
	if r := Run(filepath.Dir(dst), time.Minute, nil, "cmd.exe", "/d", "/c", "mklink", "/J", dst, src); !r.OK() {
		return fmt.Errorf("リンクを作れません（%v）: %s", err, r.Output)
	}
	return nil
}

// Git は git を動かして、失敗ならエラーを返す。
func Git(dir string, args ...string) (string, error) {
	r := Run(dir, 2*time.Minute, nil, "git", args...)
	if !r.OK() {
		return r.Output, fmt.Errorf("git %s が失敗しました:\n%s", strings.Join(args, " "), r.Output)
	}
	return strings.TrimSpace(r.Output), nil
}
