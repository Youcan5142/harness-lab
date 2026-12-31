package factory

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// ファクトリーの置き場所（FACTORY_HOME）。ファクトリーの本体（factory/）は harness-lab にだけあり、ハーネスを入れた
// リポジトリ（factory install の先）には設定とルールしか置かない。ファクトリーが使う Go の道具（govulncheck・
// deadcode・gremlins）は、harness-lab の go.mod で版を決めてあるので、そちらでビルドして使う。

// goTools はファクトリーが使う Go の道具（harness-lab の go.mod の tool の行と同じ）。
var goTools = map[string]string{
	"govulncheck":   "golang.org/x/vuln/cmd/govulncheck",
	"deadcode":      "golang.org/x/tools/cmd/deadcode",
	"gremlins":      "github.com/go-gremlins/gremlins/cmd/gremlins",
	"golangci-lint": "github.com/golangci/golangci-lint/v2/cmd/golangci-lint",
}

// FactoryHome はファクトリーの本体がある場所。FACTORY_HOME、root 自身（harness-lab）、root/.harness-lab（CI で取り出す場所）、
// 隣の ../harness-lab の順に探す。
func FactoryHome(root string) string {
	cands := []string{os.Getenv("FACTORY_HOME"), root, filepath.Join(root, ".harness-lab"), filepath.Join(filepath.Dir(root), "harness-lab")}
	for _, c := range cands {
		if c != "" && exists(filepath.Join(c, "factory", "cmd", "factory")) {
			abs, err := filepath.Abs(c)
			if err == nil {
				return abs
			}
			return c
		}
	}
	return ""
}

// goTool は道具を動かすコマンドを返す。root がファクトリーの本体なら go tool、そうでなければ本体でビルドした実行ファイル。
func goTool(root, tool string) (string, []string, error) {
	home := FactoryHome(root)
	if home == "" {
		return "", nil, fmt.Errorf("ファクトリーの本体（harness-lab）が見つかりません。FACTORY_HOME に harness-lab の場所を入れてください")
	}
	if same, _ := filepath.Abs(root); same == home {
		return "go", []string{"tool", tool}, nil
	}
	pkg, ok := goTools[tool]
	if !ok {
		return "", nil, fmt.Errorf("知らない道具です: %s", tool)
	}
	// 本体の側の .factory/bin に置く。root（worktree の worktree のこともある）に置くと、チェックが
	// 「作業範囲の外のファイルが増えた」と止めてしまう
	bin := filepath.Join(home, ".factory", "bin", tool)
	_ = os.MkdirAll(filepath.Dir(bin), 0o755)
	if ig := filepath.Join(home, ".factory", ".gitignore"); !exists(ig) {
		_ = os.WriteFile(ig, []byte("*\n"), 0o644)
	}
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	if !exists(bin) {
		if r := Run(home, 10*time.Minute, nil, "go", "build", "-o", bin, pkg); !r.OK() {
			return "", nil, fmt.Errorf("%s をビルドできません: %s", tool, tail(r.Output, 300))
		}
	}
	return bin, nil, nil
}
