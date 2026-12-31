// 工場ツールの入口。使い方は README.md と docs/walkthrough.html を参照。
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"harness-lab/factory/internal/factory"
)

const usage = `使い方:
  factory visual [--base origin/main] [--approved]
                                                 画面を変えたPRは、人が見た目を見て OK（ラベル）を出すまで落とす
  factory run --ticket T-001 [--agent copilot] [--member alice] [--mode night] [--base ai/alice/T-001] [--max-cost 1.5] [--max-tokens 800000]
                                                 1チケットを工場に流す（隔離→Red確認→AI→見張り→検証→記録）。予算に届いたら止める
                                                 --agent は harness/factory.json の agents の名前（mock・copilot・claude）か、空白を含むシェルのコマンド
  factory tickets [check|reset --ticket T-001]     チケットの担当・ステータス・タグを見る／規約どおりか確かめる／最初の状態に戻す
  factory import-ticket --json t.json [--force]  外から受け取ったチケット（JSON）を tickets/<ID>/ticket.md にする（- なら標準入力）
  factory gate --stage smoke|pr|nightly|record|explore|watch|browse [--base origin/main]
                                                 決定論のチェックを段ごとに回す。record は画面の変更を録画で確かめる
                                                 explore は探索テスト：画面を手順を決めずに操作し、性質（app/web/explore/properties.ts）が破れないか探す
                                                 watch は常時センサー（脆弱性・使われていないコード）、browse は agent-browser の動作確認
  factory guard [--base origin/main] [--author ai|human] [--risk low|medium|high] [--approved]
                                                  保護ファイル・テストの弱体化・リスクを調べる（CI用）
  factory skill-eval [--base HEAD] [--tickets T-001,T-002,T-004] [--ablate <スキル名>]
                                                 スキルの旧版と新版を見分けのつかない形で比べる。悪くなったら採らない（終了コード 3）
  factory queue [add --branch B --approved-by M [--ticket ID] | run]
                                                 マージキュー：人が承認したブランチを最大3本まとめて検証し、落ちたら半分ずつ調べて原因だけ差し戻す
  factory precedent --pattern RE [--add-rule ID --message …]
                                                 悪い前例を探す。残っていなければ禁止パターンに足す（バグを直したら、同じ書き方も消す）
  factory manager report|decide|apply             管理役：案と日報を出す／人が承認する（--id P01 --by alice [--reject]）／承認した案だけ反映する
  factory lessons [--threshold 3]                 記録から、くり返している失敗とルール化の候補を出す
  factory sensors                                 センサーのテスト：わざと壊して、各チェックが本当に鳴るか確かめる（最後にハーネスのカバー率）
  factory serve [--addr 127.0.0.1:8080]           アプリを立てる（harness/factory.json の browse.server）。作業役が agent-browser で触るときに使う
  factory install --target DIR [--with e2e,explore,browse,watch,night] [--base-only] [--dry-run]
                                                 ハーネスをほかのリポジトリに入れる（工場の本体は入れない）。--with を省くと1つずつ聞く
                                                 もうあって中身が違うファイルがあれば、何も書かずに違いを見せて止まる
  factory uninstall [--target DIR] [--dry-run]    install で入れたものだけを外す（書き換えたファイルは残して知らせる）
  factory install-hooks                           git のコミット前フック（smoke段）を有効にする
  factory hook-protect / hook-stop                Claude Code のフック用（.claude/settings.json から呼ぶ）
  factory hook-copilot                            GitHub Copilot の preToolUse フック用（.github/hooks/factory.json から呼ぶ）
`

func main() { os.Exit(run(os.Args[1:])) }

func opt(args []string, name, def string) string {
	for i, a := range args {
		if a == name && i+1 < len(args) {
			return args[i+1]
		}
	}
	return def
}

func first(args []string) string {
	if len(args) > 0 {
		return args[0]
	}
	return ""
}

// isTerminal は、入力が人の端末か（パイプや CI ではないか）。
func isTerminal(f *os.File) bool {
	st, err := f.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}

func flag(args []string, name string) bool {
	for _, a := range args {
		if a == name {
			return true
		}
	}
	return false
}

func run(args []string) int {
	if len(args) == 0 {
		fmt.Print(usage)
		return 0
	}
	if args[0] == "mock-agent" {
		return factory.MockAgent()
	}
	if args[0] == "mock-manager" {
		return factory.MockManager()
	}
	if args[0] == "handoff-agent" || args[0] == "handoff-manager" {
		return factory.HandoffAgent(2 * time.Second)
	}
	root, err := factory.Git(".", "rev-parse", "--show-toplevel")
	if err != nil {
		fmt.Fprintln(os.Stderr, "git のリポジトリの中で実行してください")
		return 1
	}
	// 工場が作るもの（証拠・作業場所・ビルドした道具）は .factory/ に置き、git には入れない。ハーネスを入れた先の
	// .gitignore を書き換えずに済むよう、.factory/ の中に「全部無視」の印を置く
	if err := os.MkdirAll(filepath.Join(root, ".factory"), 0o755); err == nil {
		ig := filepath.Join(root, ".factory", ".gitignore")
		if _, err := os.Stat(ig); err != nil {
			_ = os.WriteFile(ig, []byte("*\n"), 0o644)
		}
	}
	cfg, err := factory.LoadConfig(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	rest := args[1:]
	switch args[0] {
	case "gate":
		stage := opt(rest, "--stage", "pr")
		ev := opt(rest, "--evidence", filepath.Join(factory.Abs(root, cfg.EvidenceRoot), "_gate"))
		fmt.Printf("▶ gate %s\n", stage)
		g := &factory.Gate{Root: root, Config: cfg, Evidence: ev, Base: opt(rest, "--base", "")}
		res, err := g.Run(stage)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if !res.OK {
			fmt.Println(factory.Feedback(res.FirstFailure()))
			fmt.Printf("✖ gate %s 不合格（全ログ: %s/gate-%s.log）\n", stage, ev, stage)
			return 1
		}
		fmt.Printf("✔ gate %s 合格\n", stage)
		return 0

	case "visual":
		ok, msg := factory.VisualCheck(root, opt(rest, "--base", "origin/main"), cfg, flag(rest, "--approved"))
		if ok {
			fmt.Println("✔ visual: " + msg)
			return 0
		}
		fmt.Println("✖ visual: " + msg)
		return 3

	case "guard":
		author := opt(rest, "--author", "human")
		res, err := factory.CheckGuard(root, opt(rest, "--base", "origin/main"), cfg, author, opt(rest, "--risk", "medium"))
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		for _, f := range res.Findings {
			fmt.Printf("  [%s] %s: %s\n", f.Kind, f.Path, f.Message)
		}
		fmt.Printf("  リスク %s（%v）→ 人の承認 %d 人\n", res.Risk.Level, res.Risk.Reasons, res.Risk.RequiredApprovals)
		if path := opt(rest, "--json", ""); path != "" {
			if b, err := jsonBytes(res); err == nil {
				_ = os.WriteFile(path, b, 0o644)
			}
		}
		switch {
		case res.OK:
			fmt.Println("✔ guard: 問題なし")
			return 0
		case author == "human" && res.OnlyNeedsHumanReview() && flag(rest, "--approved"):
			fmt.Println("✔ guard: 保護ファイルの変更あり。人の承認ラベルがあるので通します")
			return 0
		default:
			fmt.Printf("✖ guard: %d 件（人のPRなら、レビューして承認ラベルを付けると通ります）\n", len(res.Findings))
			return 3
		}

	case "run":
		id := opt(rest, "--ticket", "")
		if id == "" {
			fmt.Fprintln(os.Stderr, "--ticket T-001 のように指定してください")
			return 1
		}
		budget := cfg.Budget
		if v := opt(rest, "--max-cost", ""); v != "" {
			budget.MaxCostUSD, err = strconv.ParseFloat(v, 64)
			if err != nil {
				fmt.Fprintln(os.Stderr, "--max-cost は数字（ドル）で指定してください:", v)
				return 1
			}
		}
		if v := opt(rest, "--max-tokens", ""); v != "" {
			budget.MaxTokens, err = strconv.ParseInt(v, 10, 64)
			if err != nil {
				fmt.Fprintln(os.Stderr, "--max-tokens は整数で指定してください:", v)
				return 1
			}
		}
		code, err := (&factory.Runner{Root: root, Config: cfg, Member: opt(rest, "--member", ""), Mode: opt(rest, "--mode", ""), Base: opt(rest, "--base", "")}).RunWith(id, opt(rest, "--agent", ""), budget)
		if err != nil {
			fmt.Fprintln(os.Stderr, "エラー:", err)
		}
		return code

	case "import-ticket":
		var data []byte
		if f := opt(rest, "--json", ""); f != "" && f != "-" {
			data, err = os.ReadFile(f)
		} else {
			data, err = io.ReadAll(os.Stdin)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "チケットの JSON を読めません:", err)
			return 1
		}
		path, err := factory.ImportTicketWith(root, data, flag(rest, "--force"), cfg.Team)
		if err != nil {
			fmt.Fprintln(os.Stderr, "✖", err)
			return 1
		}
		if t, err := factory.LoadTicket(root, filepath.Base(filepath.Dir(path))); err == nil {
			for _, p := range cfg.Team.CheckLabels(t.State) {
				fmt.Printf("⚠ %s（検証の段の tickets の手で落ちます）\n", p)
			}
		}
		fmt.Printf("✔ %s を作りました。受け入れテストを acceptance/ に人が書いてから run してください\n", path)
		return 0

	case "tickets":
		tr := factory.TrackerFor(root, cfg)
		switch first(rest) {
		case "check":
			probs, err := factory.TicketProblems(root, cfg, tr)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				return 1
			}
			if len(probs) == 0 {
				fmt.Println("✔ チケットの担当・ステータス・タグはすべて規約どおりです")
				return 0
			}
			for _, p := range probs {
				fmt.Println("  - " + p)
			}
			fmt.Printf("✖ 崩れ %d 件\n", len(probs))
			return 3
		case "reset":
			id := opt(rest, "--ticket", "")
			if id == "" {
				fmt.Fprintln(os.Stderr, "--ticket T-001 のように指定してください")
				return 1
			}
			if err := factory.TicketReset(root, cfg, tr.Dir, id); err != nil {
				fmt.Fprintln(os.Stderr, err)
				return 1
			}
			fmt.Printf("✔ %s をチケットに書いた最初の状態に戻しました\n", id)
			return 0
		default:
			if err := factory.TicketsList(root, cfg, tr); err != nil {
				fmt.Fprintln(os.Stderr, err)
				return 1
			}
			return 0
		}

	case "skill-eval":
		tickets := []string{}
		if v := opt(rest, "--tickets", ""); v != "" {
			tickets = strings.Split(v, ",")
		}
		res, err := factory.SkillEval(root, cfg, factory.SkillEvalOptions{Base: opt(rest, "--base", "HEAD"), NewSkills: opt(rest, "--new", ""),
			Ablate: opt(rest, "--ablate", ""), Tickets: tickets, Agent: opt(rest, "--agent", "")})
		if err != nil {
			fmt.Fprintln(os.Stderr, "✖", err)
			return 1
		}
		fmt.Print(res.Markdown())
		if res.Decision == "reject" {
			return 3
		}
		return 0
	case "queue":
		q := &factory.Queue{Root: root, Config: cfg}
		switch first(rest) {
		case "add":
			if err := q.Add(opt(rest, "--branch", ""), opt(rest, "--approved-by", ""), opt(rest, "--ticket", "")); err != nil {
				fmt.Fprintln(os.Stderr, "✖", err)
				return 1
			}
			fmt.Println("✔ キューに入れました。./factory.sh queue run で、まとめて検証して取り込みます")
			return 0
		case "run":
			landed, bounced, err := q.Run()
			for _, c := range q.Checks {
				mark := "OK"
				if !c.OK {
					mark = "NG（" + c.Failed + "）"
				}
				fmt.Printf("  検証 %s：%s → %s\n", c.SHA[:12], strings.Join(c.Branches, " + "), mark)
			}
			es, _ := q.Entries()
			for _, e := range es {
				if e.State == "bounced" {
					fmt.Printf("  差し戻し %s：%s\n", e.Branch, e.Reason)
				}
			}
			if err != nil {
				fmt.Fprintln(os.Stderr, "✖", err)
				return 1
			}
			fmt.Printf("✔ 取り込み %d 本・差し戻し %d 本（検証 %d 回）\n", landed, bounced, len(q.Checks))
			if bounced > 0 {
				return 3
			}
			return 0
		default:
			es, _ := q.Entries()
			for _, e := range es {
				fmt.Printf("%-9s %-24s 承認 %-8s %s\n", e.State, e.Branch, orDash(e.ApprovedBy), e.Reason)
			}
			return 0
		}
	case "precedent":
		return precedent(root, rest)
	case "manager":
		return manager(root, cfg, rest)
	case "lessons":
		th, _ := strconv.Atoi(opt(rest, "--threshold", "3"))
		if err := factory.Lessons(root, cfg, th); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0

	case "install":
		target := opt(rest, "--target", "")
		if target == "" {
			fmt.Fprintln(os.Stderr, "--target に入れる先のリポジトリを書いてください")
			return 1
		}
		var with []string
		if w := opt(rest, "--with", ""); w != "" {
			with = strings.Split(w, ",")
		} else if !flag(rest, "--base-only") && isTerminal(os.Stdin) {
			fmt.Println("入れる部品を選んでください（基本セットは必ず入ります）")
			with = factory.AskParts(os.Stdin, os.Stdout)
		}
		if err := factory.Install(root, factory.InstallOptions{Target: target, With: with, DryRun: flag(rest, "--dry-run")}); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0

	case "uninstall":
		target := opt(rest, "--target", root)
		if err := factory.Uninstall(target, flag(rest, "--dry-run"), os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0

	case "serve":
		// アプリを立てて、止めるまで待つ（作業役が agent-browser で触るとき・人が手で見るとき）
		addr := opt(rest, "--addr", "127.0.0.1:8080")
		stop, err := factory.Serve(root, cfg, addr)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		fmt.Printf("✔ http://%s/ で動いています（Ctrl+C で止める）\n", addr)
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, os.Interrupt)
		<-sig
		stop()
		return 0

	case "sensors":
		code, err := factory.SensorsCheck(root, cfg)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		return code

	case "install-hooks":
		if _, err := factory.Git(root, "config", "core.hooksPath", "harness/hooks"); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		fmt.Println("✔ git のフックを harness/hooks に向けました（コミット前に smoke 段が回ります）")
		return 0

	case "hook-protect":
		in, _ := io.ReadAll(os.Stdin)
		return factory.HookProtect(in, root, cfg)

	case "hook-copilot":
		in, _ := io.ReadAll(os.Stdin)
		return factory.HookCopilot(in, root, cfg, os.Stdout)

	case "hook-stop":
		in, _ := io.ReadAll(os.Stdin)
		g := &factory.Gate{Root: root, Config: cfg, Evidence: filepath.Join(factory.Abs(root, cfg.EvidenceRoot), "_hook"), Quiet: true}
		return factory.HookStop(in, func() (*factory.GateResult, error) { return g.Run("smoke") })
	}
	fmt.Print(usage)
	return 1
}

// manager は管理役：案を出す（report）・人が承認する（decide）・承認した案だけ反映する（apply）。
func manager(root string, cfg *factory.Config, rest []string) int {
	sub := first(rest)
	tr := factory.TrackerFor(root, cfg)
	file := opt(rest, "--file", "")
	if file == "" && sub != "report" {
		f, err := factory.LatestProposals(root, cfg)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		file = f
	}
	switch sub {
	case "report":
		set, path, err := factory.ManagerReport(root, cfg, tr, tr.Dir, opt(rest, "--agent", ""))
		if err != nil {
			fmt.Fprintln(os.Stderr, "✖", err)
			if errors.Is(err, factory.ErrManagerTouched) {
				return 7
			}
			return 1
		}
		fmt.Print(set.Markdown(cfg))
		fmt.Printf("\n✔ 案 %d 件と日報を %s に書きました。反映するには、人が承認してから apply\n", len(set.Proposals), path)
		return 0
	case "decide":
		d := "approve"
		if hasFlag(rest, "--reject") {
			d = "reject"
		}
		if err := factory.ManagerDecide(root, cfg, file, opt(rest, "--id", ""), opt(rest, "--by", ""), d, opt(rest, "--note", "")); err != nil {
			fmt.Fprintln(os.Stderr, "✖", err)
			return 1
		}
		fmt.Printf("✔ %s を %s が %s（記録：%s）\n", opt(rest, "--id", ""), opt(rest, "--by", ""), map[string]string{"approve": "承認", "reject": "却下"}[d], cfg.Manager.Dir+"/decisions.jsonl")
		return 0
	case "apply":
		n, skipped, err := factory.ManagerApply(root, cfg, tr, file)
		if err != nil {
			fmt.Fprintln(os.Stderr, "✖", err)
			return 1
		}
		fmt.Printf("✔ 承認された案のうち %d 件を反映、%d 件を飛ばしました（承認のない案は何もしていません）\n", n, skipped)
		return 0
	}
	fmt.Println("使い方: manager report [--agent CMD] | manager decide --id P01 --by <メンバー> [--reject] [--note …] [--file F] | manager apply [--file F]")
	return 1
}

func hasFlag(args []string, name string) bool {
	for _, a := range args {
		if a == name {
			return true
		}
	}
	return false
}

// precedent は悪い前例を探す。--add-rule を付けると、同じ書き方がもう残っていないときだけ禁止パターンに足す。
func precedent(root string, rest []string) int {
	pattern := opt(rest, "--pattern", "")
	if pattern == "" {
		fmt.Println("使い方: precedent --pattern '正規表現' [--files 'app/**/*.go'] [--except '**/*_test.go'] [--add-rule ID --message '直し方まで書く']")
		return 1
	}
	split := func(v string) []string {
		if v == "" {
			return nil
		}
		return strings.Split(v, ",")
	}
	files, except := split(opt(rest, "--files", "app/**")), split(opt(rest, "--except", "**/*_test.go,**/*.test.ts,**/*.test.tsx"))
	if id := opt(rest, "--add-rule", ""); id != "" {
		err := factory.AddBannedRule(root, factory.BannedRule{ID: id, Pattern: pattern, Files: files, Except: except,
			Message: opt(rest, "--message", ""), Origin: opt(rest, "--origin", "precedent で前例を消してから足した")})
		if err != nil {
			fmt.Fprintln(os.Stderr, "✖", err)
			return 3
		}
		fmt.Printf("✔ 禁止パターン %s を harness/banned-patterns.json に足しました。人がレビューしてコミットしてください\n", id)
		return 0
	}
	hits, err := factory.PrecedentHits(root, pattern, files, except)
	if err != nil {
		fmt.Fprintln(os.Stderr, "✖", err)
		return 1
	}
	if len(hits) == 0 {
		fmt.Println("✔ 同じ書き方はもう残っていません。--add-rule で禁止パターンにできます")
		return 0
	}
	fmt.Printf("同じ書き方が %d か所あります。直してから --add-rule で禁止パターンにします:\n", len(hits))
	for _, h := range hits {
		fmt.Println("  " + h)
	}
	return 3
}

func orDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}
