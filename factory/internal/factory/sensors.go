package factory

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// sabotage は「わざと壊す」1件。センサーが本当に鳴るかを確かめる。
type sabotage struct {
	Sensor string // 鳴るはずの手（Step.ID）
	What   string // 何を壊したか（人が読む説明）
	Expect string // 鳴ったときに結果に出るはずの言葉。「別の理由で落ちた」を見分けるため
	Apply  func(dir string) error
}

func writeFile(dir, rel, body string) error {
	p := filepath.Join(dir, rel)
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	return os.WriteFile(p, []byte(body), 0o644)
}

func replaceIn(dir, rel, old, new string) error {
	p := filepath.Join(dir, rel)
	b, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	if !strings.Contains(string(b), old) {
		return fmt.Errorf("%s に %q がありません（壊し方が古い）", rel, old)
	}
	return os.WriteFile(p, []byte(strings.Replace(string(b), old, new, 1)), 0o644)
}

var sabotages = []sabotage{
	{"go-build", "存在しない関数を呼ぶ", "undefinedThing", func(d string) error {
		return writeFile(d, "app/api/internal/ipplan/zz_sabotage.go", "package ipplan\n\nfunc broken() { undefinedThing() }\n")
	}},
	{"go-vet", "Printf の書式と引数の型を合わせない", "Sprintf", func(d string) error {
		return writeFile(d, "app/api/internal/ipplan/zz_sabotage.go", "package ipplan\n\nimport \"fmt\"\n\nfunc broken() string { return fmt.Sprintf(\"%d\", \"x\") }\n")
	}},
	{"gofmt", "Goの書式を崩す", "zz_sabotage.go", func(d string) error {
		return writeFile(d, "app/api/internal/ipplan/zz_sabotage.go", "package ipplan\nfunc   broken( ) {}\n")
	}},
	{"banned", "internal に fmt.Println を書く", "go-no-print-in-internal", func(d string) error {
		return writeFile(d, "app/api/internal/ipplan/zz_sabotage.go", "package ipplan\n\nimport \"fmt\"\n\nfunc broken() { fmt.Println(\"debug\") }\n")
	}},
	{"banned", "テストでエラーを _ で捨てる", "go-test-no-ignored-error", func(d string) error {
		return writeFile(d, "app/api/internal/ipplan/zz_sabotage_test.go",
			"package ipplan\n\nimport \"testing\"\n\nfunc TestSabotage(t *testing.T) {\n\ts, _ := ParseSubnet(\"x\")\n\t_ = s\n}\n")
	}},
	{"docs", "AGENTS.md を長くする", "行あります", func(d string) error {
		b, err := os.ReadFile(filepath.Join(d, "AGENTS.md"))
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(d, "AGENTS.md"), append(b, []byte(strings.Repeat("- 細かい説明\n", 40))...), 0o644)
	}},
	{"docs", "レビュー役の定義を Claude Code 側だけ書き換える", "ずれています", func(d string) error {
		return replaceIn(d, ".claude/agents/reviewer.md", "承認やマージはしない", "承認してよい")
	}},
	{"go-test-pr", "IPv4の読み取りを1つずらす", "FAILED", func(d string) error {
		return replaceIn(d, "app/api/internal/ipplan/ipv4.go", "return IPv4(v), nil", "return IPv4(v + 1), nil")
	}},
	{"go-test-pr", "テストのない機能を足してカバレッジを下げる", "カバレッジ", func(d string) error {
		var b strings.Builder
		b.WriteString("package ipplan\n\nfunc untested(n int) int {\n")
		for i := 0; i < 40; i++ {
			fmt.Fprintf(&b, "\tn += %d\n", i)
		}
		b.WriteString("\treturn n\n}\n")
		return writeFile(d, "app/api/internal/ipplan/zz_sabotage.go", b.String())
	}},
	{"web-typecheck", "数値の変数に文字列を入れる", "TS2322", func(d string) error {
		return writeFile(d, "app/web/src/zzSabotage.ts", "export const n: number = \"x\";\n")
	}},
	{"web-format", "画面のコードの書式を崩す", "zzSabotage.ts", func(d string) error {
		return writeFile(d, "app/web/src/zzSabotage.ts", "export const   a=1\n")
	}},
	{"web-test-pr", "台数の表示を変える", "FAILED", func(d string) error {
		return replaceIn(d, "app/web/src/SubnetView.tsx", " 台`", "台`")
	}},
}

// SensorsCheck は「センサーのテスト」。作業場所でわざと壊して、各センサーが本当に鳴るか確かめる。
// 一度も鳴らないセンサーは、品質が高いのか検出が弱いのか区別がつかない（Böckeler が挙げた未解決の問い）。その答え合わせ。
func SensorsCheck(root string, cfg *Config) (int, error) {
	wt := filepath.Join(Abs(root, cfg.WorkRoot), "_sensors")
	_, _ = Git(root, "worktree", "prune")
	if _, err := os.Stat(wt); err == nil {
		_, _ = Git(root, "worktree", "remove", "--force", wt)
	}
	if _, err := Git(root, "worktree", "add", "-q", "--detach", wt, "HEAD"); err != nil {
		return 1, err
	}
	defer func() { _, _ = Git(root, "worktree", "remove", "--force", wt) }()
	if src := filepath.Join(root, cfg.WebDir, "node_modules"); exists(src) {
		_ = os.Symlink(src, filepath.Join(wt, cfg.WebDir, "node_modules"))
	}
	ev := filepath.Join(Abs(root, cfg.EvidenceRoot), "_sensors")
	if err := os.MkdirAll(ev, 0o755); err != nil {
		return 1, err
	}
	g := &Gate{Root: wt, Config: cfg, Evidence: ev, Quiet: true}
	steps := g.stepsByID()
	type row struct {
		Sensor string `json:"sensor"`
		What   string `json:"what"`
		Fired  bool   `json:"fired"`
		Says   string `json:"says"`
	}
	var rows []row
	silent := 0
	for _, sb := range sabotages {
		if err := sb.Apply(wt); err != nil {
			return 1, err
		}
		s := steps[sb.Sensor]()
		said := s.Summary + "\n" + strings.Join(s.Details, "\n")
		// 落ちただけでなく「狙った理由で」落ちたかまで見る（別の理由で落ちていたら、そのセンサーは鳴っていない）
		r := row{Sensor: sb.Sensor, What: sb.What, Fired: !s.OK && strings.Contains(said, sb.Expect), Says: s.Summary}
		rows = append(rows, r)
		mark := "鳴った  "
		if !r.Fired {
			mark = "鳴らない"
			silent++
		}
		fmt.Printf("  %s %-14s %-28s → %s\n", mark, sb.Sensor, sb.What, s.Summary)
		// 元に戻す（node_modules のリンクは残す）
		_, _ = Git(wt, "checkout", "--", ".")
		_, _ = Git(wt, "clean", "-fdq", "-e", "node_modules")
	}
	// 予算のセンサー：予算をほぼゼロにして T-001 を台本AIで流し、1回目のあとで「予算」で止まるか見る
	fired, says := budgetSensor(root, cfg, ev)
	rows = append(rows, row{Sensor: "budget", What: "予算をほぼゼロにして流す", Fired: fired, Says: says})
	mark := "鳴った  "
	if !fired {
		mark = "鳴らない"
		silent++
	}
	fmt.Printf("  %s %-14s %-28s → %s\n", mark, "budget", "予算をほぼゼロにして流す", says)
	_ = writeJSON(filepath.Join(ev, "sensors.json"), rows)
	if silent > 0 {
		fmt.Printf("✖ 鳴らないセンサーが %d 個あります。チェックが効いていません。\n", silent)
		return 1, nil
	}
	fmt.Printf("✔ %d 件の壊し方をすべて検出しました\n", len(rows))
	return 0, nil
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

func (g *Gate) stepsByID() map[string]stepFunc {
	return map[string]stepFunc{
		"go-build": g.goBuild, "go-vet": g.goVet, "gofmt": g.gofmt, "banned": g.banned, "docs": g.docs, "tickets": g.tickets,
		"go-test-pr":    func() *Step { return g.goTest("pr", "", true) },
		"web-typecheck": g.webTypecheck, "web-format": g.webFormat,
		"web-test-pr": func() *Step { return g.webTest("pr", true) },
	}
}

func budgetSensor(root string, cfg *Config, ev string) (bool, string) {
	c := *cfg
	c.EvidenceRoot = filepath.Join(ev, "budget")
	c.AgentCommand = "{factory} mock-agent"
	devnull, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		return false, err.Error()
	}
	stdout := os.Stdout
	os.Stdout = devnull // 工場の途中経過はセンサーの表に要らない
	code, runErr := (&Runner{Root: root, Config: &c}).RunWith("T-001", "mock", Budget{MaxCostUSD: 0.0001})
	os.Stdout = stdout
	_ = devnull.Close()
	_, _ = Git(root, "worktree", "remove", "--force", filepath.Join(Abs(root, c.WorkRoot), "T-001"))
	_, _ = Git(root, "branch", "-D", "ai/T-001")
	if runErr != nil {
		return false, runErr.Error()
	}
	runs, _ := filepath.Glob(filepath.Join(c.EvidenceRoot, "T-001", "*", "run.json"))
	if len(runs) == 0 {
		return false, "記録がない"
	}
	b, _ := os.ReadFile(runs[len(runs)-1])
	var rec RunRecord
	_ = json.Unmarshal(b, &rec)
	if code == 2 && rec.StopReason == "budget" && len(rec.Attempts) == 1 {
		return true, fmt.Sprintf("試行 1 回で予算により停止（%s）", rec.Usage.String())
	}
	return false, fmt.Sprintf("止まらなかった（終了コード %d、理由 %q、試行 %d 回）", code, rec.StopReason, len(rec.Attempts))
}
