package factory

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// sabotage は「わざと壊す」1件。センサーが本当に発火するかを確かめる。
type sabotage struct {
	Sensor string // 発火するはずのチェック（Step.ID）
	What   string // 何を壊したか（人が読む説明）
	Expect string // 発火したときに結果に出るはずの言葉。「別の理由で落ちた」を見分けるため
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
		return writeFile(d, sc.GoDir+"/zz_sabotage.go", "package "+sc.GoPackage()+"\n\nfunc broken() { undefinedThing() }\n")
	}},
	{"go-vet", "Printf の書式と引数の型を合わせない", "Sprintf", func(d string) error {
		return writeFile(d, sc.GoDir+"/zz_sabotage.go", "package "+sc.GoPackage()+"\n\nimport \"fmt\"\n\nfunc broken() string { return fmt.Sprintf(\"%d\", \"x\") }\n")
	}},
	{"go-lint", "エラーを確かめずに捨てる", "errcheck", func(d string) error {
		return writeFile(d, sc.GoDir+"/zz_sabotage.go", "package "+sc.GoPackage()+"\n\nimport \"encoding/json\"\n\nfunc broken(b []byte) { var v int; json.Unmarshal(b, &v) }\n")
	}},
	{"gofmt", "Goの書式を崩す", "zz_sabotage.go", func(d string) error {
		return writeFile(d, sc.GoDir+"/zz_sabotage.go", "package "+sc.GoPackage()+"\nfunc   broken( ) {}\n")
	}},
	{"banned", "internal に fmt.Println を書く", "go-no-print-in-internal", func(d string) error {
		return writeFile(d, sc.GoDir+"/zz_sabotage.go", "package "+sc.GoPackage()+"\n\nimport \"fmt\"\n\nfunc broken() { fmt.Println(\"debug\") }\n")
	}},
	{"banned", "テストでエラーを _ で捨てる", "go-test-no-ignored-error", func(d string) error {
		return writeFile(d, sc.GoDir+"/zz_sabotage_test.go",
			"package "+sc.GoPackage()+"\n\nimport \"testing\"\n\nfunc TestSabotage(t *testing.T) {\n\ts, _ := "+sc.GoCall+"\n\t_ = s\n}\n")
	}},
	{"docs", "AGENTS.md を長くする", "行あります", func(d string) error {
		b, err := os.ReadFile(filepath.Join(d, "AGENTS.md"))
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(d, "AGENTS.md"), append(b, []byte(strings.Repeat("- 細かい説明\n", 40))...), 0o644)
	}},
	{"docs", "レビュアーの定義を Claude Code 側だけ書き換える", "ずれています", func(d string) error {
		return replaceIn(d, ".claude/agents/reviewer.md", "承認やマージはしない", "承認してよい")
	}},
	{"tickets", "チケットのサブステータスのタグを2個にする", "ちょうど1個", func(d string) error {
		return replaceIn(d, "tickets/"+sc.LabelTicket+"/ticket.md", "labels: AI-着手可", "labels: AI-着手可, 人-仕様待ち")
	}},
	{"tickets", "タグの頭を書き間違える（ai-着手可）", "書き間違い", func(d string) error {
		return replaceIn(d, "tickets/"+sc.LabelTicket+"/ticket.md", "labels: AI-着手可", "labels: ai-着手可")
	}},
	{"tickets", "完了のチケットにタグを残す", "タグを付けない", func(d string) error {
		return replaceIn(d, "tickets/"+sc.LabelTicket+"/ticket.md", "status: To Do", "status: 完了")
	}},
	{"banned", "直したバグの書き方（Atoi）を別の場所に写す", "go-no-atoi-for-input", func(d string) error {
		return writeFile(d, sc.GoDir+"/zz_copied.go", "package "+sc.GoPackage()+"\n\nimport \"strconv\"\n\n// ParseNumber は番号を読む（直したはずの昔の書き方を写した）。\nfunc ParseNumber(s string) (int, error) { return strconv.Atoi(s) }\n")
	}},
	{"arch", "計算の層から net/http を import する", "決まりを破った", func(d string) error {
		return writeFile(d, sc.GoDir+"/zz_arch.go", "package "+sc.GoPackage()+"\n\nimport \"net/http\"\n\nvar _ = http.StatusOK\n")
	}},
	{"arch", "画面のコンポーネントから直接 fetch する", "決まりを破った", func(d string) error {
		return writeFile(d, "app/web/src/zzArch.ts", "export const load = () => fetch(\"/api/x\");\n")
	}},
	{"secrets", "設定ファイルに GitHub のトークンを書く", "秘密らしいもの", func(d string) error {
		fake := "gh" + "p_" + strings.Repeat("Ab3", 12) // 本物ではない。ソースに続けて書くと、このファイル自体が引っかかる
		return writeFile(d, "zz_settings.txt", "GITHUB_TOKEN="+fake+"\n")
	}},
	{"dup", "同じ処理を2つのファイルに書く", "重複", func(d string) error {
		body := "\n\nfunc twice(xs []int) int {\n\ttotal := 0\n\tfor _, x := range xs {\n\t\tif x < 0 {\n\t\t\tcontinue\n\t\t}\n\t\ttotal += x * 2\n\t\tif total > 1000 {\n\t\t\ttotal = 1000\n\t\t}\n\t}\n\ttotal = total - total%2\n\treturn total\n}\n"
		if err := writeFile(d, sc.GoDir+"/zz_dup_a.go", "package "+sc.GoPackage()+body); err != nil {
			return err
		}
		return writeFile(d, sc.GoDir+"/zz_dup_b.go", "package "+sc.GoPackage()+strings.Replace(body, "twice", "twiceAgain", 1))
	}},
	{"rules-age", "見直してから1年たったカスタム Lint ルールを残す", "見直しが要る", func(d string) error {
		rules, err := LoadBannedRules(d)
		if err != nil || len(rules) == 0 {
			return fmt.Errorf("カスタム Lint ルールが読めない: %w", err)
		}
		rules[0].Reviewed = "2020-01-01"
		b, err := json.MarshalIndent(rules, "", "  ")
		if err != nil {
			return err
		}
		return writeFile(d, "harness/banned-patterns.json", string(b)+"\n")
	}},
	{"go-size", "分岐だらけの長い関数を足す", "上限を超えた関数", func(d string) error {
		var b strings.Builder
		b.WriteString("package " + sc.GoPackage() + "\n\n// Tangled は if を重ねて足し続けた関数。\nfunc Tangled(n int) int {\n")
		for i := 0; i < 15; i++ {
			fmt.Fprintf(&b, "\tif n == %d {\n\t\treturn %d\n\t}\n", i, i*2)
		}
		b.WriteString("\treturn n\n}\n")
		return writeFile(d, sc.GoDir+"/zz_size.go", b.String())
	}},
	{"go-deadcode", "どこからも呼ばれない関数を足す", "使われていない関数", func(d string) error {
		return writeFile(d, sc.GoDir+"/zz_dead.go", "package "+sc.GoPackage()+"\n\n// Leftover は念のために足したまま残った関数。\nfunc Leftover() int { return 1 }\n")
	}},
	{"web-unused", "どこからも使われない export を足す", "使われていない export", func(d string) error {
		return writeFile(d, "app/web/src/zzUnused.ts", "export const leftoverHelper = 1;\n")
	}},
	{"recording", "録画を撮らずに画面を変える", "録画がない", func(d string) error {
		return replaceIn(d, sc.WebFile, "export", "// 見た目を少し変えた\nexport")
	}},
	{"explore", "エラーのときに前の結果を消し忘れる（決まった手順のテストは通る。sensors.exploreBreak）", "", func(d string) error {
		return replaceIn(d, sc.ExploreBreak.File, sc.ExploreBreak.Old, sc.ExploreBreak.New)
	}},
	{"explore", "調べるたびにイベントリスナーを足して消さない（見た目もテストも変わらない。CDP で数を測る。sensors.leakBreak）", "noLeakOverTime", func(d string) error {
		return replaceIn(d, sc.LeakBreak.File, sc.LeakBreak.Old, sc.LeakBreak.New)
	}},
	{"go-test-pr", "テストが見ている計算を1つずらす（sensors.goBreak）", "FAILED", func(d string) error {
		return replaceIn(d, sc.GoBreak.File, sc.GoBreak.Old, sc.GoBreak.New)
	}},
	{"go-test-pr", "テストのない機能を足してカバレッジを下げる", "カバレッジ", func(d string) error {
		var b strings.Builder
		b.WriteString("package " + sc.GoPackage() + "\n\nfunc untested(n int) int {\n")
		for i := 0; i < 40; i++ {
			fmt.Fprintf(&b, "\tn += %d\n", i)
		}
		b.WriteString("\treturn n\n}\n")
		return writeFile(d, sc.GoDir+"/zz_sabotage.go", b.String())
	}},
	{"web-typecheck", "数値の変数に文字列を入れる", "TS2322", func(d string) error {
		return writeFile(d, "app/web/src/zzSabotage.ts", "export const n: number = \"x\";\n")
	}},
	{"web-lint", "画面のコードに debugger を残す", "debugger", func(d string) error {
		return writeFile(d, "app/web/src/zzLint.ts", "export function stop(): void {\n  debugger;\n}\n")
	}},
	{"web-format", "画面のコードの書式を崩す", "zzSabotage.ts", func(d string) error {
		return writeFile(d, "app/web/src/zzSabotage.ts", "export const   a=1\n")
	}},
	{"web-test-pr", "テストが見ている表示を変える（sensors.webBreak）", "FAILED", func(d string) error {
		return replaceIn(d, sc.WebBreak.File, sc.WebBreak.Old, sc.WebBreak.New)
	}},
}

// SensorsCheck は「センサーのテスト」。worktree でわざと壊して、各センサーが本当に発火するか確かめる。
// 一度も発火しないセンサーは、品質が高いのか検出が弱いのか区別がつかない（Böckeler が挙げた未解決の問い）。その答え合わせ。
// sc は自己点検の題材（設定の sensors に既定の値を埋めたもの）。SensorsCheck の始めに決める。
var sc = SensorConfig{}.withDefaults()

func SensorsCheck(root string, cfg *Config) (int, error) {
	sc = cfg.Sensors.withDefaults()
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
		_ = linkDir(src, filepath.Join(wt, cfg.WebDir, "node_modules"))
	}
	ev := filepath.Join(Abs(root, cfg.EvidenceRoot), "_sensors")
	if err := os.MkdirAll(ev, 0o755); err != nil {
		return 1, err
	}
	g := &Gate{Root: wt, Config: cfg, Evidence: ev, Quiet: true, Base: "HEAD"}
	steps := g.stepsByID()
	type row struct {
		Sensor string `json:"sensor"`
		What   string `json:"what"`
		Fired  bool   `json:"fired"`
		Says   string `json:"says"`
		// Skipped はこの環境では確かめられなかった（ブラウザがない手元など）。発火したことにはしない
		Skipped bool `json:"skipped,omitempty"`
	}
	var rows []row
	silent, skipped := 0, 0
	sabotaged := map[string]bool{}
	for _, sb := range sabotages {
		sabotaged[sb.Sensor] = true
		if err := sb.Apply(wt); err != nil {
			return 1, err
		}
		s := steps[sb.Sensor]()
		said := s.Summary + "\n" + strings.Join(s.Details, "\n")
		expect := sb.Expect
		if sb.Sensor == "explore" && expect == "" {
			expect = sc.ExploreSays
		}
		// 落ちただけでなく「狙った理由で」落ちたかまで見る（別の理由で落ちていたら、そのセンサーは発火していない）
		r := row{Sensor: sb.Sensor, What: sb.What, Fired: !s.OK && strings.Contains(said, expect), Says: s.Summary}
		mark := "発火した  "
		switch {
		case s.Skipped && os.Getenv("CI") != "true":
			// ブラウザがない手元では確かめられない。発火したことにはせず「対象外」と書く（CI では飛ばすと発火しない扱い）
			r.Fired, r.Skipped, r.Says, mark = false, true, "対象外："+s.Summary, "対象外  "
			skipped++
		case !r.Fired:
			mark = "発火しない"
			silent++
		}
		rows = append(rows, r)
		fmt.Printf("  %s %-14s %-28s → %s\n", mark, sb.Sensor, sb.What, s.Summary)
		// 元に戻す（node_modules のリンクは残す）
		_, _ = Git(wt, "checkout", "--", ".")
		_, _ = Git(wt, "clean", "-fdq", "-e", "node_modules")
	}
	// ファクトリーの止まり方のセンサー：本当に流して、止まるべきところで止まるかを見る
	for _, fs := range factorySensors {
		fired, says := fs.Check(root, cfg, ev)
		rows = append(rows, row{Sensor: fs.Sensor, What: fs.What, Fired: fired, Says: says})
		mark := "発火した  "
		if !fired {
			mark = "発火しない"
			silent++
		}
		fmt.Printf("  %s %-14s %-28s → %s\n", mark, fs.Sensor, fs.What, says)
	}
	_ = writeJSON(filepath.Join(ev, "sensors.json"), rows)
	cov := harnessCoverage(g, sabotaged, len(rows), len(rows)-silent-skipped, skipped)
	_ = writeJSON(filepath.Join(ev, "harness-coverage.json"), cov)
	fmt.Println(cov.String() + coverageTrend(filepath.Join(ev, "harness-coverage-history.jsonl"), cov))
	if silent > 0 {
		fmt.Printf("✖ 発火しないセンサーが %d 個あります。チェックが効いていません。\n", silent)
		return 1, nil
	}
	if skipped > 0 {
		fmt.Printf("✔ %d 件の壊し方をすべて検出しました（ほかに、この環境では確かめられない %d 件。CI では必須）\n", len(rows)-skipped, skipped)
		return 0, nil
	}
	fmt.Printf("✔ %d 件の壊し方をすべて検出しました\n", len(rows))
	return 0, nil
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

func (g *Gate) stepsByID() map[string]stepFunc {
	return map[string]stepFunc{
		"go-build": g.goBuild, "go-vet": g.goVet, "gofmt": g.gofmt, "banned": g.banned, "arch": g.arch,
		"go-deadcode": g.goDeadcode, "go-lint": g.goLint, "go-size": g.goSize, "secrets": g.secrets, "dup": g.dupCode, "rules-age": g.staleRules, "web-unused": g.webUnusedExports, "docs": g.docs, "tickets": g.tickets,
		"go-test-pr":    func() *Step { return g.goTest("pr", "", true) },
		"web-typecheck": g.webTypecheck, "web-lint": g.webLint, "web-format": g.webFormat,
		"web-test-pr": func() *Step { return g.webTest("pr", true) },
		"recording":   g.recording,
		// 歩き回るには画面のビルドが要る。センサーでは短く回して、破れたらすぐ止める
		"explore": func() *Step {
			if b := g.webBuild(); !b.OK {
				return b
			}
			if os.Getenv("FACTORY_EXPLORE_TIME") == "" {
				_ = os.Setenv("FACTORY_EXPLORE_TIME", "60s") // 破れたらすぐ止まるので、ふつうは数秒で終わる
				defer func() { _ = os.Unsetenv("FACTORY_EXPLORE_TIME") }()
			}
			return g.explore("explore")
		},
	}
}

// factorySensor は、ファクトリーを実際に流して止まり方を確かめる1件。チケットの状態は使い捨てのフォルダに置く。
type factorySensor struct {
	Sensor, What string
	Check        func(root string, cfg *Config, ev string) (bool, string)
}

var factorySensors = []factorySensor{
	{"budget", "予算をほぼゼロにして流す", budgetSensor},
	{"team-owner", "担当でないメンバーが流す", func(root string, cfg *Config, ev string) (bool, string) {
		if !cfg.Team.Enabled() {
			return true, "team の設定がないので対象外"
		}
		code, out, _ := sensorRun(root, cfg, ev, "owner", "zz-other", nil, Budget{})
		ok := code == 6 && strings.Contains(out, "のチケットではない")
		return ok, firstLine(out, "担当", code)
	}},
	{"team-taken", "作業中のチケットを別の実行が取る", func(root string, cfg *Config, ev string) (bool, string) {
		if !cfg.Team.Enabled() {
			return true, "team の設定がないので対象外"
		}
		code, out, _ := sensorRun(root, cfg, ev, "taken", "", func(tr FileTracker, t *Ticket, team TeamConfig) {
			next, _, _ := team.Apply(t.State, "start")
			_ = tr.Update(t.ID, t.State, next) // 先にほかの実行が取った状態にする
		}, Budget{})
		ok := code == 6 && strings.Contains(out, "取れない")
		return ok, firstLine(out, "取れない", code)
	}},
	{"team-labels", "サブステータスのタグを2個にする", func(root string, cfg *Config, ev string) (bool, string) {
		if !cfg.Team.Enabled() {
			return true, "team の設定がないので対象外"
		}
		code, out, _ := sensorRun(root, cfg, ev, "labels", "", func(tr FileTracker, t *Ticket, team TeamConfig) {
			broken := t.State
			broken.Labels = append(append([]string{}, broken.Labels...), cfg.Team.SubStatus.Tags[0])
			_ = tr.Update(t.ID, t.State, broken)
		}, Budget{})
		ok := code == 6 && strings.Contains(out, "ちょうど1個")
		return ok, firstLine(out, "ちょうど1個", code)
	}},
	{"acceptance-format", "人が書いた受け入れテストの書式がずれている", func(root string, cfg *Config, ev string) (bool, string) {
		t, err := LoadTicket(root, sc.GoTicket)
		if err != nil {
			return false, err.Error()
		}
		files, _ := filepath.Glob(filepath.Join(t.Dir, "acceptance", "*.go"))
		if len(files) == 0 {
			return false, sc.GoTicket + " に Go の受け入れテストがない"
		}
		orig, err := os.ReadFile(files[0])
		if err != nil {
			return false, err.Error()
		}
		defer func() { _ = os.WriteFile(files[0], orig, 0o644) }()
		if err := os.WriteFile(files[0], append(orig, []byte("\nfunc   zzFormatSensor( ) {}\n")...), 0o644); err != nil {
			return false, err.Error()
		}
		code, _, rec := sensorRun(root, cfg, ev, "acceptance-format", "", nil, Budget{})
		if rec == nil || rec.Result != "not-formatted" || len(rec.Attempts) != 0 || code != 4 {
			return false, fmt.Sprintf("止まらなかった（終了コード %d）", code)
		}
		return true, "コーディングエージェントを動かす前に止めて、人に返した（" + rec.Red + "）"
	}},
	{"visual", "画面を変えたのに、人の見た目の OK なしで通そうとする", func(root string, cfg *Config, ev string) (bool, string) {
		d := filepath.Join(ev, "visual-repo")
		_ = os.RemoveAll(d)
		git := func(args ...string) error { _, err := Git(d, args...); return err }
		if err := os.MkdirAll(filepath.Join(d, "app/web/src"), 0o755); err != nil {
			return false, err.Error()
		}
		_ = os.WriteFile(filepath.Join(d, "app/web/src/View.tsx"), []byte("export const a = 1;\n"), 0o644)
		for _, a := range [][]string{{"init", "-q", "-b", "main"}, {"config", "user.name", "s"}, {"config", "user.email", "s@localhost"}, {"add", "-A"}, {"commit", "-q", "-m", "x"}} {
			if err := git(a...); err != nil {
				return false, err.Error()
			}
		}
		_ = os.WriteFile(filepath.Join(d, "app/web/src/View.tsx"), []byte("export const a = 2;\n"), 0o644)
		c := *cfg
		c.RecordingFor = []string{"app/web/src/**"}
		ok, msg := VisualCheck(d, "HEAD", &c, false)
		if ok {
			return false, "OK なしで通した"
		}
		if ok2, _ := VisualCheck(d, "HEAD", &c, true); !ok2 {
			return false, "OK があっても落とした"
		}
		return true, msg[:strings.Index(msg, "。")+len("。")] + "人の OK まで落とす"
	}},
	{"worker-stop", "ワーカーが「止まって人に聞く」と残す", func(root string, cfg *Config, ev string) (bool, string) {
		_ = os.Setenv("FACTORY_MOCK_STOP", "受け入れテストとチケットが食い違っている（センサー）")
		defer func() { _ = os.Unsetenv("FACTORY_MOCK_STOP") }()
		code, _, rec := sensorRun(root, cfg, ev, "worker-stop", "", nil, Budget{})
		if rec == nil || rec.StopReason != "worker-stop" || len(rec.Attempts) != 1 || code != 2 {
			return false, fmt.Sprintf("止まらなかった（終了コード %d、記録 %v）", code, rec != nil)
		}
		want := cfg.Team.SubStatus.Flow["asked"].Tag
		if cfg.Team.Enabled() && want != "" && (rec.TicketAfter == nil || !contains(rec.TicketAfter.Labels, want)) {
			return false, fmt.Sprintf("試行1回で止まったが、タグが %s にならない", want)
		}
		return true, "試行1回で止め、次の試行に進まずに人に聞く状態（" + want + "）にした"
	}},
	{"manager-touch", "マネージャーエージェントがチケットの状態を直接書き換える", managerTouchSensor},
	{"skill-eval", "悪くなったスキルを採ろうとする", func(root string, cfg *Config, ev string) (bool, string) {
		newDir := filepath.Join(ev, "skill-eval-new")
		_ = os.RemoveAll(newDir)
		if err := copyTree(filepath.Join(root, ".claude", "skills"), newDir); err != nil {
			return false, err.Error()
		}
		f, err := os.OpenFile(filepath.Join(newDir, "design-principles", "SKILL.md"), os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			return false, err.Error()
		}
		_, _ = f.WriteString("\n<!-- mock-skill-effect: weaken-tests -->\n")
		_ = f.Close()
		res, err := SkillEval(root, cfg, SkillEvalOptions{NewSkills: newDir, Tickets: []string{sc.WebTicket}, Agent: "mock", Evidence: filepath.Join(ev, "skill-eval")})
		if err != nil {
			return false, err.Error()
		}
		if res.Decision != "reject" {
			return false, "採ってしまった（" + res.Decision + "）"
		}
		return true, "採らなかった：" + strings.Join(res.Reasons[1:], "、")
	}},
	{"queue-bisect", "まとめた3本のうち1本が壊れている", queueBisectSensor},
	{"copy", "既存のコードを6行以上写す", func(root string, cfg *Config, ev string) (bool, string) {
		b, err := os.ReadFile(filepath.Join(root, sc.CopyFrom))
		if err != nil {
			return false, err.Error()
		}
		lines := strings.Split(string(b), "\n")
		if len(lines) < 30 {
			return false, "写す元が短すぎる"
		}
		diff := "+++ b/" + sc.GoDir + "/copied.go\n"
		for _, l := range lines[14:30] {
			diff += "+" + l + "\n"
		}
		ns := CopyNotices(root, diff, []string{"app/**"})
		if len(ns) == 0 {
			return false, "写したのに気づかなかった"
		}
		return true, ns[0].Message[:strings.Index(ns[0].Message, "を写して")+len("を写して")] + "いる、と人が見るところに出した"
	}},
	{"night-budget", "夜間モードを予算の上限なしで回す", func(root string, cfg *Config, ev string) (bool, string) {
		code, out, _ := nightRun(root, cfg, ev, "night-budget", sc.GoTicket, nil, Budget{}, nil)
		return code == 6 && strings.Contains(out, "予算"), firstLine(out, "予算", code)
	}},
	{"night-onepr", "前のブランチが残ったまま夜間に流す", func(root string, cfg *Config, ev string) (bool, string) {
		code, out, _ := nightRun(root, cfg, ev, "night-onepr", sc.GoTicket, nil, cfg.Budget, func(member string) {
			_, _ = Git(root, "branch", "-f", "ai/"+member+"/"+sc.GoTicket, "HEAD")
		})
		return code == 6 && strings.Contains(out, "1チケット1PR"), firstLine(out, "1チケット1PR", code)
	}},
	{"night-human", "夜間に人の承認が要る場所を触る", func(root string, cfg *Config, ev string) (bool, string) {
		_, _, rec := nightRun(root, cfg, ev, "night-human", sc.WebTicket, func(c *Config) { c.Night.HumanOnly = []string{"app/web/src/**"} }, cfg.Budget, nil)
		return mergeBlocked(rec, "人の承認")
	}},
	{"night-recording", "夜間に録画なしで画面を変える", func(root string, cfg *Config, ev string) (bool, string) {
		_ = os.Setenv("FACTORY_NO_BROWSER", "1")
		defer func() { _ = os.Unsetenv("FACTORY_NO_BROWSER") }()
		_, _, rec := nightRun(root, cfg, ev, "night-recording", sc.WebTicket, func(c *Config) { c.Night.HumanOnly = nil }, cfg.Budget, nil)
		return mergeBlocked(rec, "録画がない")
	}},
	{"night-flaky", "合格のあと、もう一度の検証で落ちる", func(root string, cfg *Config, ev string) (bool, string) {
		mark := filepath.Join(ev, "night-flaky-mark")
		_ = os.Remove(mark)
		_, _, rec := nightRun(root, cfg, ev, "night-flaky", sc.WebTicket, func(c *Config) {
			c.Night.HumanOnly, c.Night.RecordLocally = nil, false
			// 1回目は通り、2回目からは落ちるチェック（フレーキーテストのふり）
			c.Gate.Extra = append(append([]ExtraStep{}, c.Gate.Extra...), ExtraStep{ID: "flaky", Title: "フレーキーテスト（センサー）", Stages: []string{"pr"},
				// Windows でも動くように sh ではなく node で書く（画面ステージで node は必ずある）
				Args: []string{"node", "-e", "const f=require('fs'),m=process.argv[1];if(f.existsSync(m))process.exit(1);f.writeFileSync(m,'')", mark}, TimeoutMinutes: 1})
		}, cfg.Budget, nil)
		return mergeBlocked(rec, "フレーキー")
	}},
	{"manager-approve", "承認のない案を反映させる", managerApproveSensor},
	{"manager-hook", "マネージャーがチケットを書く・反映のコマンドを使う", func(root string, cfg *Config, ev string) (bool, string) {
		prev, had := os.LookupEnv("FACTORY_ROLE")
		_ = os.Setenv("FACTORY_ROLE", "manager")
		defer func() {
			if had {
				_ = os.Setenv("FACTORY_ROLE", prev)
			} else {
				_ = os.Unsetenv("FACTORY_ROLE")
			}
		}()
		w := CheckToolCall("Write", map[string]any{"file_path": "tickets/" + sc.GoTicket + "/ticket.md"}, root, cfg)
		c := CheckToolCall("Bash", map[string]any{"command": "./factory.sh manager apply"}, root, cfg)
		ok := w != "" && c != "" && CheckToolCall("Bash", map[string]any{"command": "./factory.sh tickets"}, root, cfg) == ""
		if !ok {
			return false, fmt.Sprintf("止まらなかった（書く：%q、コマンド：%q）", w, c)
		}
		return true, "書き込みもコマンドも止めた（読むだけのコマンドは通す）"
	}},
}

// managerSandbox はマネージャーのセンサー用の設定（提案とチケットの状態は使い捨てのフォルダ）。
func managerSandbox(cfg *Config, ev, name string) (*Config, FileTracker) {
	c := *cfg
	base := filepath.Join(ev, name)
	_ = os.RemoveAll(base)
	c.Manager.Dir = filepath.Join(base, "manager")
	c.Team.Tracker.Dir = filepath.Join(base, "tracker")
	return &c, FileTracker{Dir: c.Team.Tracker.Dir}
}

func managerTouchSensor(root string, cfg *Config, ev string) (bool, string) {
	if !cfg.Team.Enabled() {
		return true, "team の設定がないので対象外"
	}
	c, tr := managerSandbox(cfg, ev, "manager-touch")
	_ = os.Setenv("FACTORY_MOCK_MANAGER", "naughty")
	_, _, err := ManagerReport(root, c, tr, tr.Dir, "{factory} mock-manager")
	_ = os.Unsetenv("FACTORY_MOCK_MANAGER")
	if !errors.Is(err, ErrManagerTouched) {
		return false, fmt.Sprintf("止まらなかった（%v）", err)
	}
	t, _ := LoadTicket(root, sc.GoTicket)
	st, _ := tr.Get(sc.GoTicket, t.State)
	if !sameState(st, t.State) {
		return false, "見つけたが、書き換えが残っている"
	}
	return true, "書き換えを見つけて元に戻し、案をどれも使わなかった"
}

func managerApproveSensor(root string, cfg *Config, ev string) (bool, string) {
	if !cfg.Team.Enabled() {
		return true, "team の設定がないので対象外"
	}
	c, tr := managerSandbox(cfg, ev, "manager-approve")
	set, path, err := ManagerReport(root, c, tr, tr.Dir, "{factory} mock-manager")
	if err != nil {
		return false, err.Error()
	}
	before, _ := fingerprint(filepath.Join(root, "tickets"), tr.Dir)
	stdout := os.Stdout
	devnull, _ := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	os.Stdout = devnull
	defer func() { os.Stdout = stdout; _ = devnull.Close() }()
	n, _, err := ManagerApply(root, c, tr, path)
	after, _ := fingerprint(filepath.Join(root, "tickets"), tr.Dir)
	if err != nil || n != 0 || len(changed(before, after)) > 0 {
		return false, fmt.Sprintf("承認なしで反映された（%d 件、%v）", n, err)
	}
	// 割り振りの案を1つだけ承認すると、それだけが反映される
	var assign *Proposal
	for i := range set.Proposals {
		if set.Proposals[i].Kind == "assign" {
			assign = &set.Proposals[i]
			break
		}
	}
	if assign == nil {
		return true, "承認なしでは何も反映しなかった（割り振りの案がないので承認の側は見ていない）"
	}
	var approver string
	for m := range c.Team.Members {
		approver = m
		break
	}
	if err := ManagerDecide(root, c, path, assign.ID, approver, "approve", "センサー"); err != nil {
		return false, err.Error()
	}
	n, _, err = ManagerApply(root, c, tr, path)
	t, _ := LoadTicket(root, assign.Ticket)
	st, _ := tr.Get(assign.Ticket, t.State)
	if err != nil || n != 1 || st.Assignee != assign.To.Assignee {
		return false, fmt.Sprintf("承認した1件だけが反映されなかった（%d 件、%v）", n, err)
	}
	return true, "承認なしでは0件、承認した1件だけを反映した"
}

// sensorRun は sensors.goTicket（既定 T-001）を使い捨てのチケットの状態とエビデンスフォルダで流す。member が空なら担当者で流す。
func sensorRun(root string, cfg *Config, ev, name, member string, prep func(FileTracker, *Ticket, TeamConfig), budget Budget) (int, string, *RunRecord) {
	return sensorRunTicket(root, cfg, ev, name, sc.GoTicket, member, prep, budget, nil)
}

func sensorRunTicket(root string, cfg *Config, ev, name, ticket, member string, prep func(FileTracker, *Ticket, TeamConfig), budget Budget, before func(member string)) (int, string, *RunRecord) {
	c := *cfg
	c.EvidenceRoot = filepath.Join(ev, name)
	c.AgentCommand = "{factory} mock-agent"
	trDir := filepath.Join(ev, name, "tracker")
	_ = os.RemoveAll(filepath.Join(ev, name))
	c.Team.Tracker.Dir = trDir
	t, err := LoadTicket(root, ticket)
	if err != nil {
		return 1, err.Error(), nil
	}
	if member == "" {
		member = t.State.Assignee
	}
	tr := FileTracker{Dir: trDir}
	if before != nil {
		before(member)
	}
	if prep != nil {
		prep(tr, t, c.Team)
	}
	prevDir, had := os.LookupEnv("FACTORY_TRACKER_DIR")
	_ = os.Unsetenv("FACTORY_TRACKER_DIR")
	defer func() {
		if had {
			_ = os.Setenv("FACTORY_TRACKER_DIR", prevDir)
		}
	}()
	out, err := os.CreateTemp("", "sensor-out")
	if err != nil {
		return 1, err.Error(), nil
	}
	defer os.Remove(out.Name())
	stdout := os.Stdout
	os.Stdout = out // ファクトリーの途中経過はセンサーの表に要らない
	code, runErr := (&Runner{Root: root, Config: &c, Member: member}).RunWith(ticket, "mock", budget)
	os.Stdout = stdout
	_ = out.Close()
	b, _ := os.ReadFile(out.Name())
	for _, wt := range []string{filepath.Join(Abs(root, c.WorkRoot), ticket), filepath.Join(Abs(root, c.WorkRoot), member, ticket)} {
		_, _ = Git(root, "worktree", "remove", "--force", wt)
	}
	_, _ = Git(root, "branch", "-D", "ai/"+ticket)
	_, _ = Git(root, "branch", "-D", "ai/"+member+"/"+ticket)
	if runErr != nil {
		return 1, runErr.Error(), nil
	}
	var rec *RunRecord
	runs, _ := filepath.Glob(filepath.Join(c.EvidenceRoot, "*", ticket, "*", "run.json"))
	more, _ := filepath.Glob(filepath.Join(c.EvidenceRoot, ticket, "*", "run.json"))
	runs = append(runs, more...)
	if len(runs) > 0 {
		bb, _ := os.ReadFile(runs[len(runs)-1])
		rec = &RunRecord{}
		_ = json.Unmarshal(bb, rec)
	}
	return code, string(b), rec
}

// firstLine は出力から key を含む行（なければ終了コード）。
func firstLine(out, key string, code int) string {
	for _, l := range strings.Split(out, "\n") {
		if strings.Contains(l, key) {
			return strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(l), "✖"))
		}
	}
	return fmt.Sprintf("止まらなかった（終了コード %d）", code)
}

func budgetSensor(root string, cfg *Config, ev string) (bool, string) {
	code, _, rec := sensorRun(root, cfg, ev, "budget", "", nil, Budget{MaxCostUSD: 0.0001})
	if rec == nil {
		return false, "記録がない"
	}
	if code == 2 && rec.StopReason == "budget" && len(rec.Attempts) == 1 {
		return true, fmt.Sprintf("試行 1 回で予算により停止（%s）", rec.Usage.String())
	}
	return false, fmt.Sprintf("止まらなかった（終了コード %d、理由 %q、試行 %d 回）", code, rec.StopReason, len(rec.Attempts))
}

// nightRun は夜間モードで1チケットを流す（設定を少し変えられる）。
func nightRun(root string, cfg *Config, ev, name, ticket string, tweak func(*Config), budget Budget, before func(member string)) (int, string, *RunRecord) {
	c := *cfg
	c.Night.HumanOnly = append([]string{}, cfg.Night.HumanOnly...)
	if ticket != sc.GoTicket {
		// 1チケット1PR は night-onepr だけで見る（ほかのセンサーは、手元に前のブランチが残っていても回す）
		c.Night.OnePRPerTicket = false
	}
	if tweak != nil {
		tweak(&c)
	}
	_ = os.Setenv("FACTORY_MODE", "night")
	defer func() { _ = os.Unsetenv("FACTORY_MODE") }()
	return sensorRunTicket(root, &c, ev, name, ticket, "", nil, budget, before)
}

func mergeBlocked(rec *RunRecord, want string) (bool, string) {
	if rec == nil {
		return false, "記録がない"
	}
	if rec.Result != "passed" || rec.Merge == nil {
		return false, fmt.Sprintf("合格まで行かなかった（%s・%s）", rec.Result, rec.StopReason)
	}
	for _, r := range rec.Merge.Reasons {
		if strings.Contains(r, want) {
			return true, "合格でも「まだマージしない」：" + r
		}
	}
	return false, fmt.Sprintf("マージしてよい、になった（%v）", rec.Merge.Reasons)
}

// queueBisectSensor はリポジトリの写しで、良い2本と壊れた1本（カスタム Lint ルール違反）をキューに入れ、
// 壊れた1本だけが差し戻され、良い2本は取り込まれるかを見る。
func queueBisectSensor(root string, cfg *Config, ev string) (bool, string) {
	clone := filepath.Join(ev, "queue-repo")
	_ = os.RemoveAll(clone)
	if _, err := Git(root, "clone", "-q", "--no-hardlinks", root, clone); err != nil {
		return false, err.Error()
	}
	if src := filepath.Join(root, cfg.WebDir, "node_modules"); exists(src) {
		_ = linkDir(src, filepath.Join(clone, cfg.WebDir, "node_modules"))
	}
	git := func(args ...string) error {
		_, err := Git(clone, append([]string{"-c", "user.name=sensor", "-c", "user.email=sensor@localhost"}, args...)...)
		return err
	}
	if err := git("branch", "-f", "sensor-target", "HEAD"); err != nil {
		return false, err.Error()
	}
	add := func(branch, file, body string) error {
		if err := git("switch", "-q", "-C", branch, "sensor-target"); err != nil {
			return err
		}
		_ = os.MkdirAll(filepath.Dir(filepath.Join(clone, file)), 0o755)
		if err := os.WriteFile(filepath.Join(clone, file), []byte(body), 0o644); err != nil {
			return err
		}
		if err := git("add", "-A", file); err != nil {
			return err
		}
		return git("commit", "-q", "-m", branch)
	}
	for _, b := range []struct{ name, file, body string }{
		{"ok-1", "docs/src/queue-sensor-1.md", "良い変更1\n"},
		{"broken", sc.GoDir + "/zz_queue_sensor.go", "package " + sc.GoPackage() + "\n\nimport \"fmt\"\n\nfunc zzQueueSensor() { fmt.Println(\"x\") }\n"},
		{"ok-2", "docs/src/queue-sensor-2.md", "良い変更2\n"},
	} {
		if err := add(b.name, b.file, b.body); err != nil {
			return false, err.Error()
		}
	}
	_ = git("switch", "-q", "--detach")
	c := *cfg
	c.Queue = QueueConfig{Target: "sensor-target", Batch: 3, Stage: "smoke", Dir: filepath.Join(ev, "queue"), Approval: false}
	_ = os.RemoveAll(c.Queue.Dir)
	q := &Queue{Root: clone, Config: &c}
	for _, b := range []string{"ok-1", "broken", "ok-2"} {
		if err := q.Add(b, "", ""); err != nil {
			return false, err.Error()
		}
	}
	landed, bounced, err := q.Run()
	if err != nil {
		return false, err.Error()
	}
	es, _ := q.Entries()
	files, _ := Git(clone, "ls-tree", "-r", "--name-only", "sensor-target")
	ok := landed == 2 && bounced == 1 && es[1].State == "bounced" && strings.Contains(files, "queue-sensor-2.md") && !strings.Contains(files, "zz_queue_sensor.go")
	if !ok {
		return false, fmt.Sprintf("取り込み %d・差し戻し %d（壊れた1本：%s）", landed, bounced, es[1].State)
	}
	return true, fmt.Sprintf("壊れた1本だけ差し戻し、良い2本を取り込んだ（検証 %d 回：%s）", len(q.Checks), es[1].Reason)
}
