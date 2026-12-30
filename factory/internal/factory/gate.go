package factory

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Stages は検証の段。smoke=数十秒の最低限、pr=普段の全部、nightly=重いもの（ファズ・ミューテーション・E2E）。
var Stages = []string{"smoke", "pr", "nightly"}

// Step は検証の1手の結果。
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

// GateResult は1つの段の結果。
type GateResult struct {
	Stage string  `json:"stage"`
	OK    bool    `json:"ok"`
	Steps []*Step `json:"steps"`
}

// FirstFailure は最初に落ちた手。
func (g *GateResult) FirstFailure() *Step {
	for _, s := range g.Steps {
		if !s.OK {
			return s
		}
	}
	return nil
}

// Gate は root（リポジトリか作業場所）で検証を回す。証拠は evidence に書く。
type Gate struct {
	Root     string
	Config   *Config
	Evidence string
	// Quiet が true なら途中経過を出さない（フックから呼ぶとき。出力がAIの文脈に入るため）。
	Quiet bool
}

type stepFunc func() *Step

// Run は段の手を順に回す。1つ落ちたら後ろは回さない（早く落とす）。
func (g *Gate) Run(stage string) (*GateResult, error) {
	var steps []stepFunc
	switch stage {
	case "smoke":
		steps = []stepFunc{g.goBuild, g.goVet, g.banned, func() *Step { return g.goTest("smoke", "^TestSmoke", false) },
			func() *Step { return g.webTest("smoke", false) }}
	case "pr":
		steps = []stepFunc{g.goBuild, g.goVet, g.gofmt, g.banned, g.docs,
			func() *Step { return g.goTest("pr", "", true) }, g.factoryTest,
			g.webTypecheck, g.webFormat, func() *Step { return g.webTest("pr", true) }}
	case "nightly":
		steps = []stepFunc{g.goBuild, g.goVet, g.gofmt, g.banned, g.docs,
			func() *Step { return g.goTest("pr", "", true) }, g.factoryTest,
			g.webTypecheck, g.webFormat, func() *Step { return g.webTest("pr", true) },
			g.goFuzz, g.goMutation, g.webBuild, g.e2e}
	default:
		return nil, fmt.Errorf("段は %s のどれかです: %q", strings.Join(Stages, " / "), stage)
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
	s, r := g.cmd("gofmt", "書式（gofmt）", time.Minute, g.Root, "gofmt", "-l", "app", "factory")
	files := strings.Fields(r.Output)
	s.OK = r.OK() && len(files) == 0
	s.Details = files
	s.Summary = summary(s, "差分なし", fmt.Sprintf("書式がずれたファイル %d 個", len(files)))
	return s
}

func (g *Gate) factoryTest() *Step {
	s, _ := g.cmd("factory-test", "工場ツール自身のテスト", 5*time.Minute, g.Root, "go", "test", "./factory/...")
	s.Details = grep(s.Log, `_test\.go:\d+|FAIL`, 20)
	s.Summary = summary(s, "OK", "失敗あり")
	return s
}

// BannedRule は harness/banned-patterns.json の1行。独自Lint。メッセージに「直し方」まで書くのがコツ。
type BannedRule struct {
	ID      string   `json:"id"`
	Pattern string   `json:"pattern"`
	Files   []string `json:"files"`
	Except  []string `json:"except"`
	Message string   `json:"message"`
	Origin  string   `json:"origin"`
}

// LoadBannedRules は禁止パターンを読む。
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
	s := &Step{ID: "banned", Title: "禁止パターン（独自Lint）"}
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

// docs は AGENTS.md を「目次」に保つための機械チェック（長さと、リンク先が実在するか）。
func (g *Gate) docs() *Step {
	start := time.Now()
	s := &Step{ID: "docs", Title: "AGENTS.md（短さ・リンク切れ）", OK: true}
	b, err := os.ReadFile(filepath.Join(g.Root, "AGENTS.md"))
	if err != nil {
		s.OK = false
		s.Details = []string{"AGENTS.md がありません"}
	} else {
		lines := strings.Count(string(b), "\n")
		if lines > g.Config.AgentsMdMaxLines {
			s.OK = false
			s.Details = append(s.Details, fmt.Sprintf("AGENTS.md が %d 行あります（上限 %d 行）", lines, g.Config.AgentsMdMaxLines))
		}
		for _, m := range regexp.MustCompile(`\]\(([^)#:]+)(#[^)]*)?\)`).FindAllStringSubmatch(string(b), -1) {
			if _, err := os.Stat(filepath.Join(g.Root, m[1])); err != nil {
				s.OK = false
				s.Details = append(s.Details, "リンク先がありません: "+m[1])
			}
		}
	}
	s.Seconds = time.Since(start).Seconds()
	s.Summary = summary(s, "OK", fmt.Sprintf("問題 %d 件", len(s.Details)))
	return s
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
