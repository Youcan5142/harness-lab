package factory

import (
	"fmt"
	"path/filepath"
	"time"
)

// goLint は golangci-lint で Go の静的解析を回す（設定はリポジトリの .golangci.yml）。go vet より広く、
// エラーの捨て忘れ・errors.Is を使わない比較・閉じ忘れなどを見る。設定ファイルがなければ回さない。
func (g *Gate) goLint() *Step {
	start := time.Now()
	s := &Step{ID: "go-lint", Title: "Go の静的解析（golangci-lint）"}
	defer func() { s.Seconds = time.Since(start).Seconds() }()
	if !exists(filepath.Join(g.Root, ".golangci.yml")) {
		s.OK, s.Skipped, s.Summary = true, true, ".golangci.yml がないので飛ばした"
		return s
	}
	name, args, err := goTool(g.Root, "golangci-lint")
	if err != nil {
		s.Summary = err.Error()
		return s
	}
	r := Run(g.Root, 10*time.Minute, plainEnv(), name, append(args, "run", "./...")...)
	s.Log, s.OK = r.Output, r.OK()
	s.Details = grep(r.Output, `^\S+\.go:\d+:\d+: .*\(\w+\)$`, 30)
	s.Summary = summary(s, "指摘なし", fmt.Sprintf("指摘 %d 件", len(s.Details)))
	return s
}

// webLint は画面のコードの静的解析。webDir に .oxlintrc.json があれば oxlint、eslint の設定があれば ESLint を回す
// （oxlint は Rust 製で速く、TypeScript 7 でも動く。Windows 版もある）。どちらもなければ飛ばす。
func (g *Gate) webLint() *Step {
	dir := g.webDir()
	var args []string
	switch {
	case exists(filepath.Join(dir, ".oxlintrc.json")):
		args = []string{"oxlint", "--format", "unix"}
	case exists(filepath.Join(dir, "eslint.config.js")) || exists(filepath.Join(dir, "eslint.config.mjs")) || exists(filepath.Join(dir, "eslint.config.ts")):
		args = []string{"eslint", "--format", "unix", "."}
	default:
		return &Step{ID: "web-lint", Title: "画面の静的解析", OK: true, Skipped: true, Summary: "oxlint・ESLint の設定がないので飛ばした"}
	}
	s := g.web("web-lint", "画面の静的解析（"+args[0]+"）", 5*time.Minute, args...)
	s.Details = grep(s.Log, `^[^\s:]+:\d+:\d+: .*`, 30)
	s.Summary = summary(s, "指摘なし", fmt.Sprintf("指摘 %d 件", len(s.Details)))
	return s
}
