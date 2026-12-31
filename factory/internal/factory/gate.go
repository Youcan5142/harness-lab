package factory

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Stages は検証ステージ。smoke=数十秒の最低限、pr=普段の全部、nightly=重いもの（ファズ・ミューテーション・E2E・プロパティベーステスト）、
// record=画面の操作の録画と短いプロパティベーステスト（PRごと）、explore=プロパティベーステストだけ（手元でプロパティを書いたとき）。
var Stages = []string{"smoke", "pr", "nightly", "record", "explore", "watch", "browse"}

// Step は検証の1ステップの結果。
type Step struct {
	ID      string  `json:"id"`
	Title   string  `json:"title"`
	OK      bool    `json:"ok"`
	Skipped bool    `json:"skipped,omitempty"`
	Seconds float64 `json:"seconds"`
	Summary string  `json:"summary"`
	Log     string  `json:"-"`
	// Details はAIに返す「落ちた理由」の行（テスト名と期待値・実際の値、違反した行など）。
	Details []string `json:"details,omitempty"`
}

// GateResult は1つのステージの結果。
type GateResult struct {
	Stage string  `json:"stage"`
	OK    bool    `json:"ok"`
	Steps []*Step `json:"steps"`
}

// FirstFailure は最初に落ちたチェック。
func (g *GateResult) FirstFailure() *Step {
	for _, s := range g.Steps {
		if !s.OK {
			return s
		}
	}
	return nil
}

// Gate は root（リポジトリか worktree）で検証を回す。エビデンスは evidence に書く。
type Gate struct {
	Root     string
	Config   *Config
	Evidence string
	// Quiet が true なら途中経過を出さない（フックから呼ぶとき。出力がAIの文脈に入るため）。
	Quiet bool
	// Base は record ステージで「画面を変えたか」を比べる元（空なら origin/main との分かれ目）
	Base string
	// recordings は E2E で撮った録画（エビデンスフォルダからの相対パス）
	recordings []string
}

type stepFunc func() *Step

// named はステージのチェック1つ（ID と中身）。
type named struct {
	id string
	fn stepFunc
}

// stageSteps はステージのチェックの一覧（gate.skip・gate.extra を当てる前）。
func (g *Gate) stageSteps(stage string) ([]named, error) {
	smoke := []named{{"go-build", g.goBuild}, {"go-vet", g.goVet}, {"banned", g.banned}, {"arch", g.arch}, {"secrets", g.secrets},
		{"go-test-smoke", func() *Step { return g.goTest("smoke", "^TestSmoke", false) }},
		{"web-test-smoke", func() *Step { return g.webTest("smoke", false) }}}
	pr := []named{{"go-build", g.goBuild}, {"go-vet", g.goVet}, {"go-lint", g.goLint}, {"gofmt", g.gofmt}, {"banned", g.banned}, {"arch", g.arch}, {"secrets", g.secrets}, {"go-size", g.goSize}, {"docs", g.docs}, {"tickets", g.tickets},
		{"go-test-pr", func() *Step { return g.goTest("pr", "", true) }}, {"factory-test", g.factoryTest},
		{"web-typecheck", g.webTypecheck}, {"web-lint", g.webLint}, {"web-format", g.webFormat},
		{"web-test-pr", func() *Step { return g.webTest("pr", true) }}}
	var list []named
	switch stage {
	case "smoke":
		list = smoke
	case "pr":
		list = pr
	case "nightly":
		list = append(append([]named{}, pr...), named{"go-fuzz", g.goFuzz}, named{"go-mutation", g.goMutation},
			named{"web-build", g.webBuild}, named{"e2e", g.e2e}, named{"explore", func() *Step { return g.explore("nightly") }})
	case "record":
		// 画面の変更を録画で確かめるステージ（PRごと。ブラウザが要る）。最後に短くプロパティベーステスト
		list = []named{{"web-build", g.webBuild}, {"e2e", g.e2e}, {"recording", g.recording},
			{"explore", func() *Step { return g.explore("record") }}}
	case "explore":
		// プロパティを書いたり直したりしたとき、プロパティベーステストだけを回す
		list = []named{{"web-build", g.webBuild}, {"explore", func() *Step { return g.explore("explore") }}}
	case "watch":
		// 定期スキャン：コードを変えなくても変わるもの（依存の脆弱性）と、たまっていくもの（使われていないコード）を毎晩見る
		list = []named{{"go-vuln", g.goVuln}, {"web-audit", g.webAudit}, {"go-deadcode", g.goDeadcode}, {"web-unused", g.webUnusedExports}, {"dup", g.dupCode}, {"rules-age", g.staleRules}}
	case "browse":
		// AI が画面を触る道具（agent-browser）が、このリポジトリで動くか（夜間と Windows で回す。PR では止めない）
		list = []named{{"web-build", g.webBuild}, {"agent-browser", g.agentBrowser}}
	default:
		return nil, fmt.Errorf("ステージは %s のどれかです: %q", strings.Join(Stages, " / "), stage)
	}
	if !exists(filepath.Join(g.Root, "factory", "cmd", "factory")) {
		// ファクトリーの本体がないリポジトリ（factory install の先）では、ファクトリー自身のテストは回さない
		var kept []named
		for _, n := range list {
			if n.id != "factory-test" {
				kept = append(kept, n)
			}
		}
		list = kept
	}
	return list, nil
}

// StepIDs はステージで実際に回るチェックの ID（gate.skip を外し、gate.extra を足したもの）。
func (g *Gate) StepIDs(stage string) []string {
	list, err := g.stageSteps(stage)
	if err != nil {
		return nil
	}
	var ids []string
	for _, n := range list {
		if !g.Config.Gate.skips(n.id) {
			ids = append(ids, n.id)
		}
	}
	for _, x := range g.Config.Gate.Extra {
		if x.runsIn(stage) {
			ids = append(ids, x.ID)
		}
	}
	return ids
}

// Run はステージのチェックを順に回す。1つ落ちたら後ろは回さない（早く落とす）。
func (g *Gate) Run(stage string) (*GateResult, error) {
	list, err := g.stageSteps(stage)
	if err != nil {
		return nil, err
	}
	// 組み込みのチェックを外し（gate.skip）、自分のリポジトリのチェックを足す（gate.extra）。ファクトリーのコードは変えずに、
	// 自分のリポジトリにしかないチェックに入れ替えられる
	var steps []stepFunc
	for _, n := range list {
		if !g.Config.Gate.skips(n.id) {
			steps = append(steps, n.fn)
		}
	}
	for _, x := range g.Config.Gate.Extra {
		if x.runsIn(stage) {
			steps = append(steps, g.extraStep(x))
		}
	}
	if err := os.MkdirAll(g.Evidence, 0o755); err != nil {
		return nil, err
	}
	res := &GateResult{Stage: stage, OK: true}
	for _, f := range steps {
		s := f()
		res.Steps = append(res.Steps, s)
		if !g.Quiet {
			mark := "OK "
			switch {
			case s.Skipped:
				mark = "-- "
			case !s.OK:
				mark = "NG "
			}
			fmt.Printf("  %s %-30s %6.1fs  %s\n", mark, s.Title, s.Seconds, s.Summary)
		}
		if !s.OK {
			res.OK = false
			break
		}
	}
	g.writeEvidence(res)
	return res, nil
}

func (g *Gate) writeEvidence(res *GateResult) {
	_ = writeJSON(filepath.Join(g.Evidence, "gate-"+res.Stage+".json"), res)
	var b strings.Builder
	for _, s := range res.Steps {
		state := "OK"
		if !s.OK {
			state = "NG"
		}
		fmt.Fprintf(&b, "===== %s (%s) =====\n%s\n", s.ID, state, s.Log)
		if len(s.Details) > 0 {
			fmt.Fprintf(&b, "--- 詳細 ---\n%s\n", strings.Join(s.Details, "\n"))
		}
	}
	_ = os.WriteFile(filepath.Join(g.Evidence, "gate-"+res.Stage+".log"), []byte(b.String()), 0o644)
}

// plainEnv は色付き出力を止めた環境変数。色の制御文字はAIへのフィードバックでは雑音にしかならない。
func plainEnv() []string { return append(os.Environ(), "NO_COLOR=1", "FORCE_COLOR=0", "CI_PLAIN=1") }

func (g *Gate) cmd(id, title string, timeout time.Duration, dir string, name string, args ...string) (*Step, Result) {
	r := Run(dir, timeout, plainEnv(), name, args...)
	s := &Step{ID: id, Title: title, OK: r.OK(), Seconds: r.Duration.Seconds(), Log: r.Output}
	if r.TimedOut {
		s.Summary = "時間切れ"
	}
	return s, r
}

// extraStep は harness/factory.json の gate.extra に書いたチェック。終了コード 0 なら合格。
// detailPattern に合う行が、AIへ返す「落ちた理由」になる。
func (g *Gate) extraStep(x ExtraStep) stepFunc {
	return func() *Step {
		if len(x.Args) == 0 {
			return &Step{ID: x.ID, Title: x.Title, Summary: "args がありません（harness/factory.json の gate.extra）"}
		}
		t := time.Duration(x.TimeoutMinutes) * time.Minute
		if t <= 0 {
			t = 10 * time.Minute
		}
		dir := g.Root
		if x.Dir != "" {
			dir = filepath.Join(g.Root, x.Dir)
		}
		s, _ := g.cmd(x.ID, x.Title, t, dir, x.Args[0], x.Args[1:]...)
		if x.DetailPattern != "" {
			if _, err := regexp.Compile(x.DetailPattern); err == nil {
				s.Details = grep(s.Log, x.DetailPattern, 20)
			}
		}
		s.Summary = summary(s, "OK", fmt.Sprintf("失敗（詳細 %d 行）", len(s.Details)))
		return s
	}
}

func (g *Gate) goBuild() *Step {
	s, _ := g.cmd("go-build", "Goのビルド", 5*time.Minute, g.Root, "go", "build", "./...")
	s.Details = grep(s.Log, `\.go:\d+:\d+:`, 20)
	s.Summary = summary(s, "エラーなし", fmt.Sprintf("コンパイルエラー %d 件", len(s.Details)))
	return s
}

func (g *Gate) goVet() *Step {
	s, _ := g.cmd("go-vet", "go vet（よくある間違いの検出）", 5*time.Minute, g.Root, "go", "vet", "./...")
	s.Details = grep(s.Log, `\.go:\d+:\d+:`, 20)
	s.Summary = summary(s, "指摘なし", fmt.Sprintf("指摘 %d 件", len(s.Details)))
	return s
}

func (g *Gate) gofmt() *Step {
	// リポジトリにある .go をすべて見る（アプリの置き場所に頼らない）
	list, _ := Git(g.Root, "ls-files", "--cached", "--others", "--exclude-standard", "--", "*.go")
	goFiles := strings.Fields(list)
	if len(goFiles) == 0 {
		return &Step{ID: "gofmt", Title: "書式（gofmt）", OK: true, Summary: "Go のファイルがない"}
	}
	s, r := g.cmd("gofmt", "書式（gofmt）", time.Minute, g.Root, "gofmt", append([]string{"-l"}, goFiles...)...)
	files := strings.Fields(r.Output)
	s.OK = r.OK() && len(files) == 0
	s.Details = files
	s.Summary = summary(s, "差分なし", fmt.Sprintf("書式がずれたファイル %d 個", len(files)))
	return s
}

func (g *Gate) factoryTest() *Step {
	s, _ := g.cmd("factory-test", "ファクトリーツール自身のテスト", 5*time.Minute, g.Root, "go", "test", "./factory/...")
	s.Details = grep(s.Log, `_test\.go:\d+|FAIL`, 20)
	s.Summary = summary(s, "OK", "失敗あり")
	return s
}

// BannedRule は harness/banned-patterns.json の1行。独自Lint。メッセージに「修正方法」まで書くのがコツ。
type BannedRule struct {
	ID      string   `json:"id"`
	Pattern string   `json:"pattern"`
	Files   []string `json:"files"`
	Except  []string `json:"except"`
	Message string   `json:"message"`
	Origin  string   `json:"origin"`
	// Reviewed は最後に「まだ要るか」を見直した日（YYYY-MM-DD）。watch ステージが古くなったものを知らせる
	Reviewed string `json:"reviewed,omitempty"`
}

// LoadBannedRules はカスタム Lint ルールを読む。
func LoadBannedRules(root string) ([]BannedRule, error) {
	var rules []BannedRule
	b, err := os.ReadFile(filepath.Join(root, "harness", "banned-patterns.json"))
	if err != nil {
		return nil, err
	}
	return rules, jsonUnmarshal(b, &rules)
}

func (g *Gate) banned() *Step {
	start := time.Now()
	s := &Step{ID: "banned", Title: "カスタム Lint ルール"}
	rules, err := LoadBannedRules(g.Root)
	if err != nil {
		s.Summary = err.Error()
		return s
	}
	files, _ := Git(g.Root, "ls-files", "--cached", "--others", "--exclude-standard")
	for _, rel := range strings.Split(files, "\n") {
		rel = strings.TrimSpace(rel)
		if rel == "" {
			continue
		}
		var lines []string
		for _, rule := range rules {
			if !MatchAny(rule.Files, rel) || MatchAny(rule.Except, rel) {
				continue
			}
			if lines == nil {
				b, err := os.ReadFile(filepath.Join(g.Root, rel))
				if err != nil {
					break
				}
				lines = strings.Split(string(b), "\n")
			}
			re := regexp.MustCompile(rule.Pattern)
			for i, l := range lines {
				if re.MatchString(l) {
					s.Details = append(s.Details, fmt.Sprintf("%s:%d: [%s] %s", rel, i+1, rule.ID, rule.Message))
				}
			}
		}
	}
	s.OK = len(s.Details) == 0
	s.Seconds = time.Since(start).Seconds()
	s.Summary = summary(s, fmt.Sprintf("%d ルールすべてOK", len(rules)), fmt.Sprintf("違反 %d 件", len(s.Details)))
	return s
}

// docs は AI向けの文書を保つための機械チェック。
// AGENTS.md の長さ、文書のリンク切れ、Copilot 用と Claude Code 用の役割定義がずれていないか、
// 禁止コマンドが Claude Code の deny にもあるか、を数える。
func (g *Gate) docs() *Step {
	start := time.Now()
	s := &Step{ID: "docs", Title: "AI向けの文書（短さ・リンク・Copilot と Claude の一致）", OK: true}
	bad := func(msg string) { s.OK = false; s.Details = append(s.Details, msg) }
	b, err := os.ReadFile(filepath.Join(g.Root, "AGENTS.md"))
	if err != nil {
		bad("AGENTS.md がありません")
	} else if lines := strings.Count(string(b), "\n"); lines > g.Config.AgentsMdMaxLines {
		bad(fmt.Sprintf("AGENTS.md が %d 行あります（上限 %d 行）", lines, g.Config.AgentsMdMaxLines))
	}
	files := []string{"AGENTS.md", "README.md", ".github/copilot-instructions.md"}
	for _, pat := range []string{"harness/*.md", "harness/*/README.md", "docs/src/README.md", ".claude/skills/*/SKILL.md", ".claude/agents/*.md", ".github/agents/*.agent.md", ".github/instructions/*.instructions.md"} {
		m, _ := filepath.Glob(filepath.Join(g.Root, pat))
		for _, f := range m {
			rel, _ := filepath.Rel(g.Root, f)
			files = append(files, filepath.ToSlash(rel))
		}
	}
	link := regexp.MustCompile(`\]\(([^)#:]+)(#[^)]*)?\)`)
	for _, f := range files {
		body, err := os.ReadFile(filepath.Join(g.Root, f))
		if err != nil {
			continue // copilot-instructions.md がないリポジトリもある
		}
		for _, m := range link.FindAllStringSubmatch(string(body), -1) {
			if _, err := os.Stat(filepath.Join(g.Root, filepath.Dir(f), m[1])); err != nil {
				bad(fmt.Sprintf("%s のリンク先がありません: %s", f, m[1]))
			}
		}
	}
	// 役割定義：.claude/agents/X.md と .github/agents/X.agent.md は、本文が同じでなければならない
	claude, _ := filepath.Glob(filepath.Join(g.Root, ".claude", "agents", "*.md"))
	for _, c := range claude {
		name := strings.TrimSuffix(filepath.Base(c), ".md")
		cp := filepath.Join(g.Root, ".github", "agents", name+".agent.md")
		cb, _ := os.ReadFile(c)
		gb, err := os.ReadFile(cp)
		if err != nil {
			bad(fmt.Sprintf("Claude Code の役割 %s に対応する Copilot の役割 .github/agents/%s.agent.md がありません", name, name))
			continue
		}
		if agentBody(cb) != agentBody(gb) {
			bad(fmt.Sprintf("役割 %s の本文が Copilot 用と Claude Code 用でずれています。両方を同じに直してください", name))
		}
	}
	// 禁止コマンド：Copilot はフック（hook-copilot）で止め、Claude Code は settings.json の deny で止める
	if len(g.Config.AgentDenyCommands) > 0 {
		sb, err := os.ReadFile(filepath.Join(g.Root, ".claude", "settings.json"))
		var st struct {
			Permissions struct {
				Deny []string `json:"deny"`
			} `json:"permissions"`
		}
		if err != nil || json.Unmarshal(sb, &st) != nil {
			bad(".claude/settings.json を読めません")
		} else {
			for _, d := range g.Config.AgentDenyCommands {
				found := false
				for _, x := range st.Permissions.Deny {
					if strings.HasPrefix(x, "Bash(") && strings.Contains(x, strings.TrimSpace(d)) {
						found = true
					}
				}
				if !found {
					bad(fmt.Sprintf("禁止コマンド %q が .claude/settings.json の deny にありません（Copilot だけ止まって Claude Code は通ってしまう）", d))
				}
			}
		}
	}
	s.Seconds = time.Since(start).Seconds()
	s.Summary = summary(s, fmt.Sprintf("OK（%d ファイル）", len(files)), fmt.Sprintf("問題 %d 件", len(s.Details)))
	return s
}

// agentBody は役割定義の本文。先頭の --- の設定と、「中身は…と同じです。」の一文は比べない
func agentBody(b []byte) string {
	t := strings.ReplaceAll(string(b), "\r\n", "\n")
	if strings.HasPrefix(t, "---\n") {
		if i := strings.Index(t[4:], "\n---\n"); i >= 0 {
			t = t[4+i+5:]
		}
	}
	t = regexp.MustCompile(`中身は[^。\n]*と同じです。`).ReplaceAllString(t, "")
	t = regexp.MustCompile(`（道具は[^）]*）`).ReplaceAllString(t, "")
	return strings.TrimSpace(t)
}

func summary(s *Step, ok, ng string) string {
	if s.Summary != "" {
		return s.Summary
	}
	if s.OK {
		return ok
	}
	return ng
}

var ansi = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func grep(text, pattern string, max int) []string {
	text = ansi.ReplaceAllString(text, "")
	re := regexp.MustCompile(pattern)
	seen := map[string]bool{}
	var out []string
	for _, l := range strings.Split(text, "\n") {
		l = strings.TrimSpace(l)
		if l == "" || seen[l] || !re.MatchString(l) {
			continue
		}
		seen[l] = true
		out = append(out, l)
		if len(out) >= max {
			break
		}
	}
	return out
}
