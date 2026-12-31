package main

import (
	"fmt"
	"harness-lab/factory/internal/factory"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// commands.go はファクトリーのサブコマンドの中身（main.go の commands から呼ばれる）。

func cmdGate(root string, cfg *factory.Config, rest []string) int {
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
}

func cmdVisual(root string, cfg *factory.Config, rest []string) int {
	ok, msg := factory.VisualCheck(root, opt(rest, "--base", "origin/main"), cfg, flag(rest, "--approved"))
	if ok {
		fmt.Println("✔ visual: " + msg)
		return 0
	}
	fmt.Println("✖ visual: " + msg)
	return 3
}

func cmdGuard(root string, cfg *factory.Config, rest []string) int {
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
}

func cmdRun(root string, cfg *factory.Config, rest []string) int {
	var err error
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
}

func cmdImportTicket(root string, cfg *factory.Config, rest []string) int {
	var err error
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
			fmt.Printf("⚠ %s（検証ステージの tickets の手で落ちます）\n", p)
		}
	}
	fmt.Printf("✔ %s を作りました。受け入れテストを acceptance/ に人が書いてから run してください\n", path)
	return 0
}

func cmdTickets(root string, cfg *factory.Config, rest []string) int {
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
}

func cmdSkillEval(root string, cfg *factory.Config, rest []string) int {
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
}

func cmdQueue(root string, cfg *factory.Config, rest []string) int {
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
}

func cmdPrecedent(root string, cfg *factory.Config, rest []string) int {
	return precedent(root, rest)
}

func cmdManager(root string, cfg *factory.Config, rest []string) int {
	return manager(root, cfg, rest)
}

func cmdLessons(root string, cfg *factory.Config, rest []string) int {
	th, _ := strconv.Atoi(opt(rest, "--threshold", "3"))
	if err := factory.Lessons(root, cfg, th); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

func cmdInstall(root string, cfg *factory.Config, rest []string) int {
	target := opt(rest, "--target", "")
	if target == "" {
		fmt.Fprintln(os.Stderr, "--target にインストール先のリポジトリを書いてください")
		return 1
	}
	var with []string
	if w := opt(rest, "--with", ""); w != "" {
		with = strings.Split(w, ",")
	} else if !flag(rest, "--base-only") && isTerminal(os.Stdin) {
		fmt.Println("入れるコンポーネントを選んでください（基本セットは必ず入ります）")
		with = factory.AskParts(os.Stdin, os.Stdout)
	}
	if err := factory.Install(root, factory.InstallOptions{Target: target, With: with, DryRun: flag(rest, "--dry-run")}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

func cmdUninstall(root string, cfg *factory.Config, rest []string) int {
	target := opt(rest, "--target", root)
	if err := factory.Uninstall(target, flag(rest, "--dry-run"), os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

func cmdServe(root string, cfg *factory.Config, rest []string) int {
	// アプリを立てて、止めるまで待つ（ワーカーが agent-browser で触るとき・人が手で見るとき）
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
}

func cmdSensors(root string, cfg *factory.Config, rest []string) int {
	code, err := factory.SensorsCheck(root, cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	return code
}

func cmdInstallHooks(root string, cfg *factory.Config, rest []string) int {
	if _, err := factory.Git(root, "config", "core.hooksPath", "harness/hooks"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Println("✔ git のフックを harness/hooks に向けました（コミット前に smoke ステージが回ります）")
	return 0
}

func cmdHookProtect(root string, cfg *factory.Config, rest []string) int {
	in, _ := io.ReadAll(os.Stdin)
	return factory.HookProtect(in, root, cfg)
}

func cmdHookCopilot(root string, cfg *factory.Config, rest []string) int {
	in, _ := io.ReadAll(os.Stdin)
	return factory.HookCopilot(in, root, cfg, os.Stdout)
}

func cmdHookStop(root string, cfg *factory.Config, rest []string) int {
	in, _ := io.ReadAll(os.Stdin)
	g := &factory.Gate{Root: root, Config: cfg, Evidence: filepath.Join(factory.Abs(root, cfg.EvidenceRoot), "_hook"), Quiet: true}
	return factory.HookStop(in, func() (*factory.GateResult, error) { return g.Run("smoke") })
}

// listen は http の受信エンドポイントを立てて、Ctrl+C まで待つ。
func listen(addr, what string, h http.Handler) int {
	srv := &http.Server{Addr: addr, Handler: h, ReadHeaderTimeout: 10 * time.Second}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		fmt.Fprintln(os.Stderr, "✖", err)
		return 1
	}
	fmt.Printf("✔ %s を http://%s/ で受けています（Ctrl+C で止める）\n", what, addr)
	go func() { _ = srv.Serve(ln) }()
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	<-sig
	_ = srv.Close()
	return 0
}

func cmdJiraWebhook(root string, cfg *factory.Config, rest []string) int {
	// Jira の Webhook を受けてチケットを取り込む（コーディングエージェントは動かさない。受け入れテストは人が書く）
	mux := http.NewServeMux()
	mux.Handle("/jira/webhook", &factory.JiraWebhook{Root: root, Config: cfg, Out: os.Stdout})
	return listen(opt(rest, "--addr", "127.0.0.1:8765"), "Jira の Webhook（POST /jira/webhook）", mux)
}

func cmdPublish(root string, cfg *factory.Config, rest []string) int {
	err := factory.Publish(root, cfg, factory.PublishOptions{Ticket: opt(rest, "--ticket", ""), Member: opt(rest, "--member", ""),
		Remote: opt(rest, "--remote", ""), DryRun: flag(rest, "--dry-run"), Out: os.Stdout})
	if err != nil {
		fmt.Fprintln(os.Stderr, "✖", err)
		return 1
	}
	return 0
}

func cmdFakeAtlassian(root string, cfg *factory.Config, rest []string) int {
	// 偽の Jira と Bitbucket。本物がない場所で、Webhook → ファクトリー → PR → 書き戻し を試す
	return listen(opt(rest, "--addr", "127.0.0.1:8790"), "偽の Jira・Bitbucket（受けた呼び出しは GET /_fake/calls）", &factory.FakeAtlassian{})
}
