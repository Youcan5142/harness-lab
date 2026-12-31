package factory

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	botName = "factory-bot"
	botMail = "factory-bot@localhost"
)

// Attempt は1回の試行の記録。
type Attempt struct {
	N        int       `json:"attempt"`
	OK       bool      `json:"ok"`
	FailedAt string    `json:"failedAt,omitempty"`
	Summary  string    `json:"summary,omitempty"`
	Findings []Finding `json:"findings,omitempty"`
}

// RunRecord は1チケット分の記録（run.json と history.jsonl の1行）。
type RunRecord struct {
	Ticket     string    `json:"ticket"`
	Title      string    `json:"title"`
	RunID      string    `json:"runId"`
	Result     string    `json:"result"` // passed / gave-up / not-red / not-formatted
	StopReason string    `json:"stopReason,omitempty"`
	WorkerStop string    `json:"workerStop,omitempty"` // ワーカーが止まったときに残した理由（人に聞きたいこと）
	Red        string    `json:"red"`
	Branch     string    `json:"branch"`
	BaseCommit string    `json:"baseCommit"`
	BaseRef    string    `json:"baseRef,omitempty"` // --base で積み上げたときの起点
	Head       string    `json:"head,omitempty"`
	Risk       *Risk     `json:"risk,omitempty"`
	Attempts   []Attempt `json:"attempts"`
	Tags       []string  `json:"tags"`
	Seconds    float64   `json:"seconds"`
	Agent      string    `json:"agent,omitempty"`
	// Member は担当したメンバー、AIAccount はAIのアカウントの種類（秘密は残さない）
	Member       string       `json:"member,omitempty"`
	AIAccount    string       `json:"aiAccount,omitempty"`
	TicketBefore *TicketState `json:"ticketBefore,omitempty"`
	TicketAfter  *TicketState `json:"ticketAfter,omitempty"`
	// Usage は全試行の合計。UsageByAttempt は試行ごと（取れないAIは known=false）
	Usage          Usage   `json:"usage"`
	UsageByAttempt []Usage `json:"usageByAttempt,omitempty"`
	// Mode は night（無人）か空。Merge は「マージしてよいか」の確かめ（ファクトリーはマージしない。人と自動化の目安）
	Mode  string      `json:"mode,omitempty"`
	Merge *MergeCheck `json:"merge,omitempty"`
}

// MergeCheck は合格したあとの「マージしてよいか」。Ready が false なら、理由が消えるまでマージしない。
type MergeCheck struct {
	Ready      bool     `json:"ready"`
	Reasons    []string `json:"reasons,omitempty"`
	Checked    []string `json:"checked"`
	Recordings []string `json:"recordings,omitempty"`
	Notices    []string `json:"notices,omitempty"`
}

// Runner は1チケットを「隔離 → 受け入れテスト固定 → Red確認 → AI作業 → チェック → 検証 → 記録」と流す。
type Runner struct {
	Root   string
	Config *Config
	// Member はチームで使うときのメンバー（--member）。空なら FACTORY_MEMBER、設定の team.member の順
	Member string
	// Mode は "night"（人が見ていない間に回す）か空。空なら FACTORY_MODE
	Mode string
	// BranchPrefix はブランチ名の頭（空なら "ai/"）。スキルの比べのように、ほかの実行とぶつけたくないときに変える
	BranchPrefix string
	// Base は worktree を作る起点（--base）。空なら HEAD。合格したけれどまだマージされていない
	// チケットの上に次を積むときに、そのブランチ（や積み上げ用のブランチ）を指す
	Base string
	// claim はチケットの状態の付け替え（チームで使うときだけ）
	claim *claim
}

// claim は、このメンバーが取ったチケットの状態。取ったら必ず「止まった」か「合格」に付け替えて返す。
type claim struct {
	tracker Tracker
	team    TeamConfig
	id      string
	state   TicketState
	done    bool
}

// move は flow の1ステップを当てはめる。ほかの人が先に変えていたら止める。
func (c *claim) move(step string) error {
	if c == nil {
		return nil
	}
	next, ok, err := c.team.Apply(c.state, step)
	if err != nil || !ok {
		return err
	}
	if err := c.tracker.Update(c.id, c.state, next); err != nil {
		return err
	}
	if tag := c.team.SubTag(next); tag != c.team.SubTag(c.state) || next.Status != c.state.Status {
		fmt.Printf("  チケットの状態: %s %s → %s %s\n", c.state.Status, c.team.SubTag(c.state), next.Status, tag)
	}
	c.state = next
	return nil
}

// release は最後の付け替え。step がなければ stopped にする。
func (c *claim) release(step string) {
	if c == nil || c.done {
		return
	}
	if _, ok := c.team.SubStatus.Flow[step]; !ok {
		step = "stopped"
	}
	if err := c.move(step); err != nil {
		fmt.Printf("  ⚠ チケットの状態を戻せませんでした（%v）。人が直してください\n", err)
	}
	c.done = true
}

// RunWith は予算を指定して流し、終了コードを返す（0=合格、2=差し戻し、4=Redにならない）。
func (r *Runner) RunWith(id, agentOverride string, budget Budget) (int, error) {
	started := time.Now()
	run, code, err := r.prepareRun(id, agentOverride, budget)
	if run == nil || err != nil {
		return code, err
	}
	if run.claimed {
		defer r.claim.release("stopped") // 途中でエラーになっても「作業中」のまま残さない
	}
	run.started = started
	if code, done := r.preflight(run); done {
		return code, nil
	}
	fmt.Printf("  コーディングエージェント: %s\n", run.agent.Label)
	run.rec.Agent = run.agent.Label
	loop := &attemptLoop{}
	for n := 1; n <= r.Config.MaxAttempts; n++ {
		stop, err := r.attempt(run, loop, n, budget)
		if err != nil {
			return 1, err
		}
		if stop {
			break
		}
	}
	run.rec.Head, _ = Git(run.wt, "rev-parse", "HEAD")
	if loop.guard != nil {
		run.rec.Risk = &loop.guard.Risk
	}
	if loop.success {
		r.reportPassed(run, loop)
		return 0, nil
	}
	r.reportGaveUp(run)
	return 2, nil
}

// ticketRun は、1枚のチケットを流すあいだに持ち回る値。
type ticketRun struct {
	t        *Ticket
	agent    Agent
	member   string
	mode     string
	runID    string
	branch   string
	wt       string
	base     string
	evidence string
	rel      string
	rec      *RunRecord
	dlog     *DecisionLog
	started  time.Time
	claimed  bool
}

// attemptLoop は、試行をまたいで見比べる値（サーキットブレーカー用）と、最後の結果。
type attemptLoop struct {
	feedback, lastDiff, lastFailure string
	guard                           *GuardResult
	gate                            *GateResult
	success                         bool
}

// prepareRun はチケットを読み、取って、worktree とエビデンスフォルダを用意し、受け入れテストを固定する。
// run が nil のときは、code で返す（夜間の安全線などで始める前に止めた）。
func (r *Runner) prepareRun(id, agentOverride string, budget Budget) (*ticketRun, int, error) {
	t, err := LoadTicket(r.Root, id)
	if err != nil {
		return nil, 1, err
	}
	run := &ticketRun{t: t}
	// チーム：担当者・サブステータスを確かめて、このメンバーがチケットを取る（取り合いは片方だけが勝つ）
	team := r.Config.Team
	run.member = team.ResolveMember(r.Member)
	if team.Enabled() {
		code, err := r.take(t, run.member)
		if err != nil || code != 0 {
			return nil, code, err
		}
		run.claimed = true
		if agentOverride == "" {
			agentOverride = team.Members[run.member].Agent
		}
	}
	fail := func(code int, err error) (*ticketRun, int, error) {
		if run.claimed {
			r.claim.release("stopped")
		}
		return nil, code, err
	}
	// コーディングエージェントの名前の打ち間違いは、worktree を作る前に止める
	if run.agent, err = r.Config.ResolveAgent(agentOverride); err != nil {
		return fail(1, err)
	}
	run.runID = time.Now().Format("20060102-150405")
	evRoot, workRoot := r.runRoots(run, id)
	run.mode = firstNonEmpty(r.Mode, os.Getenv("FACTORY_MODE"))
	if code, err := r.nightGuard(run, id, budget); code != 0 || err != nil {
		return fail(code, err)
	}
	run.evidence = filepath.Join(evRoot, id, run.runID)
	if err := os.MkdirAll(run.evidence, 0o755); err != nil {
		return fail(1, err)
	}
	run.rel = relPath(r.Root, run.evidence)
	fmt.Printf("▶ %s「%s」 エビデンスフォルダ: %s\n", id, t.Title, run.rel)

	// ③実行：チケットごとに git worktree で worktree とブランチを分ける
	run.wt = filepath.Join(workRoot, id)
	if err := r.prepareWorktree(run.wt, run.branch); err != nil {
		return fail(1, err)
	}
	// ①入口：チケットに付いた受け入れテストをファクトリーが入れて、コミットで固定する
	if run.base, err = r.pinAcceptance(t, run.wt); err != nil {
		return fail(1, err)
	}
	run.rec = &RunRecord{Ticket: id, Title: t.Title, RunID: run.runID, Branch: run.branch, BaseCommit: run.base, BaseRef: r.Base, Tags: []string{}, Member: run.member, Mode: run.mode}
	if team.Enabled() {
		run.rec.AIAccount = team.Members[run.member].AIAccount
		run.rec.TicketBefore = &r.claim.state
	}
	run.dlog = &DecisionLog{Path: filepath.Join(run.evidence, "decisions.tsv")}
	return run, 0, nil
}

// runRoots はエビデンスと worktree の置き場所とブランチ名を決める。チームで使うときはメンバーごとに分ける。
func (r *Runner) runRoots(run *ticketRun, id string) (evRoot, workRoot string) {
	prefix := firstNonEmpty(r.BranchPrefix, "ai/")
	evRoot, workRoot, run.branch = Abs(r.Root, r.Config.EvidenceRoot), Abs(r.Root, r.Config.WorkRoot), prefix+id
	if r.Config.Team.Enabled() {
		evRoot, workRoot, run.branch = filepath.Join(evRoot, run.member), filepath.Join(workRoot, run.member), prefix+run.member+"/"+id
	}
	return evRoot, workRoot
}

// nightGuard は夜間の安全線：作業を始める前に止めるもの。止めるときは 0 以外を返す。
func (r *Runner) nightGuard(run *ticketRun, id string, budget Budget) (int, error) {
	if run.mode != "" && run.mode != "night" {
		return 1, fmt.Errorf("--mode は night か空です（%q）", run.mode)
	}
	if run.mode != "night" {
		return 0, nil
	}
	if r.Config.Night.RequireBudget && budget.MaxCostUSD <= 0 && budget.MaxTokens <= 0 {
		fmt.Println("✖ 夜間モードは予算の上限なしでは回しません（harness/factory.json の budget か --max-cost）")
		return 6, nil
	}
	if r.Config.Night.OnePRPerTicket {
		for _, ref := range []string{"refs/heads/" + run.branch, "refs/remotes/origin/" + run.branch} {
			if _, err := Git(r.Root, "rev-parse", "--verify", "-q", ref); err == nil {
				fmt.Printf("✖ 1チケット1PR：%s のブランチ %s がもう残っています。前のPRを人が片づけてから流します\n", id, run.branch)
				return 6, nil
			}
		}
	}
	return 0, nil
}

// preflight はコーディングエージェントを動かす前の確認（受け入れテストの書式と Red）。done なら code で返す。
func (r *Runner) preflight(run *ticketRun) (code int, done bool) {
	t, rec := run.t, run.rec
	// 書式の確認：人が書いた受け入れテストの書式が、検証ステージの書式チェックと合っているか。
	// ずれているとコーディングエージェントは（テストを直せないので）何度やっても通せない。AIを動かす前に人へ返す
	if bad := r.acceptanceFormat(t, run.wt); len(bad) > 0 {
		rec.Result = "not-formatted"
		rec.Red = "受け入れテストの書式がずれている：" + strings.Join(bad, ", ")
		fmt.Printf("  書式の確認: %s\n", rec.Red)
		r.stopEarly(run, "notRed")
		fmt.Println("✖ 受け入れテストの書式が検証ステージとずれています。人が書式を直してから流してください（gofmt / app/web で prettier --write）。")
		return 4, true
	}
	// Red確認：作業前に受け入れテストが落ちることを確かめる。最初から通るテストは何も証明しない
	red, msg := r.confirmRed(t, run.wt)
	rec.Red = msg
	fmt.Printf("  Red確認: %s\n", msg)
	run.dlog.Add("red", "作業前に受け入れテストを回した", "最初から通るテストは何も確かめていないから", "受け入れテスト "+t.AcceptanceDir, map[bool]string{true: "Red（落ちた）", false: "通ってしまった"}[red])
	if !red {
		rec.Result = "not-red"
		r.stopEarly(run, "notRed")
		fmt.Println("✖ 受け入れテストが作業前から通っています。チケットかテストを人が見直してください。")
		return 4, true
	}
	return 0, false
}

// stopEarly はコーディングエージェントを動かす前に止めたときの後始末（状態を返して、記録を書く）。
func (r *Runner) stopEarly(run *ticketRun, state string) {
	r.claim.release(state)
	r.recordState(run.rec)
	r.finish(run.rec, run.evidence, run.started)
}

// attempt は1回の試行（コーディングエージェント → チェック → 検証ステージ）。stop が true なら、それ以上試行しない。
func (r *Runner) attempt(run *ticketRun, loop *attemptLoop, n int, budget Budget) (stop bool, err error) {
	fmt.Printf("── 試行 %d/%d\n", n, r.Config.MaxAttempts)
	rec, step := run.rec, fmt.Sprintf("attempt-%d", n)
	dir := filepath.Join(run.evidence, step)
	_ = os.MkdirAll(dir, 0o755)
	prompt := filepath.Join(dir, "prompt.md")
	_ = os.WriteFile(prompt, []byte(buildPrompt(run.t, loop.feedback, n, len(r.Config.AgentNewTests) > 0)), 0o644)
	if n > 1 {
		if err := r.claim.move("work"); err != nil {
			return true, err
		}
	}
	r.runAndMeasure(run, dir, prompt, n, budget)

	// ワーカーが「止まって人に聞きたい」と言った（テストやチケットの食い違いなど）。次の試行には進まず、人に返す
	if b, err := os.ReadFile(filepath.Join(dir, "stop.md")); err == nil && strings.TrimSpace(string(b)) != "" {
		why := strings.TrimSpace(string(b))
		rec.StopReason, rec.WorkerStop = "worker-stop", why
		rec.Tags = append(rec.Tags, "breaker:worker-stop")
		rec.Attempts = append(rec.Attempts, Attempt{N: n, FailedAt: "worker-stop", Summary: why})
		fmt.Printf("  ■ ワーカーが止まりました: %s\n", firstLineOf(why))
		run.dlog.Add(step, "打ち切った（ワーカーが止まった）", "ワーカーがテストかチケットの食い違いなどを報告し、人の判断が要るから", step+"/stop.md", "人に聞く")
		return true, nil
	}
	guard, err := CheckGuard(run.wt, run.base, r.Config, "ai", run.t.Risk)
	if err != nil {
		return true, err
	}
	loop.guard = guard
	_ = writeJSON(filepath.Join(dir, "guard.json"), guard)

	// サーキットブレーカー①：前回と差分がまったく同じ＝進んでいない。回しても同じ結果なので止める
	if r.noProgress(run, loop, dir, step, n) {
		return true, nil
	}
	failure, passed, err := r.checkAttempt(run, loop, guard, dir, step, n)
	if err != nil || passed {
		return true, err
	}
	_ = os.WriteFile(filepath.Join(dir, "feedback.md"), []byte(loop.feedback), 0o644)
	return r.breakers(run, loop, failure, step, budget), nil
}

// runAndMeasure はコーディングエージェントを1回動かして、ログと使用量を残す。
func (r *Runner) runAndMeasure(run *ticketRun, dir, prompt string, n int, budget Budget) {
	usageFile := filepath.Join(dir, "usage.json")
	res := r.runAgent(run.agent, run.wt, prompt, run.t, n, budget.Left(run.rec.Usage), usageFile)
	_ = os.WriteFile(filepath.Join(dir, "agent.log"), []byte(res.Output), 0o644)
	fmt.Printf("  コーディングエージェント 終了コード %d（%.1fs）\n", res.Code, res.Duration.Seconds())
	u := ReadUsage(run.agent.Usage, res.Output, usageFile)
	run.rec.UsageByAttempt = append(run.rec.UsageByAttempt, u)
	run.rec.Usage.Add(u)
	fmt.Printf("  使用量: %s\n", u.String())
}

// noProgress は、差分が前回とまったく同じなら打ち切る（サーキットブレーカー①）。差分はレビュアーのために残す。
func (r *Runner) noProgress(run *ticketRun, loop *attemptLoop, dir, step string, n int) bool {
	diff, _ := Git(run.wt, "diff", "--cached", run.base)
	_ = os.WriteFile(filepath.Join(dir, "diff.patch"), []byte(diff+"\n"), 0o644) // レビュアーが読むだけで差分を見られるように
	sum := sha256.Sum256([]byte(diff))
	diffHash := hex.EncodeToString(sum[:])
	if diffHash != loop.lastDiff {
		loop.lastDiff = diffHash
		return false
	}
	rec := run.rec
	rec.StopReason = "no-progress"
	rec.Tags = append(rec.Tags, "breaker:no-progress")
	rec.Attempts = append(rec.Attempts, Attempt{N: n, FailedAt: "circuit-breaker", Summary: "前回と同じ差分（進捗なし）"})
	fmt.Println("  ■ サーキットブレーカー: 前回から何も変わっていません。打ち切って人に返します。")
	run.dlog.Add(step, "打ち切った（サーキットブレーカー）", "前回と差分がまったく同じで、回しても進まないから", step+"/diff.patch", "人に差し戻し")
	return true
}

// checkAttempt はチェックと検証ステージで試行を判定する。合格ならコミットして passed を返す。
// 落ちたら次の回に渡す修正方法（loop.feedback）と、失敗の指紋（同じ失敗の見分け用）を返す。
func (r *Runner) checkAttempt(run *ticketRun, loop *attemptLoop, guard *GuardResult, dir, step string, n int) (failure string, passed bool, err error) {
	rec := run.rec
	if !guard.OK {
		fmt.Printf("  NG  ガード（guard）: 違反 %d 件\n", len(guard.Findings))
		var lines []string
		kinds := map[string]bool{}
		for _, f := range guard.Findings {
			lines = append(lines, fmt.Sprintf("- %s: %s", f.Path, f.Message))
			kinds[f.Kind] = true
			failure += f.Kind + f.Path + "|"
		}
		for k := range kinds {
			rec.Tags = append(rec.Tags, "guard:"+k)
		}
		loop.feedback = "ガード（guard）で止まりました:\n" + strings.Join(lines, "\n")
		rec.Attempts = append(rec.Attempts, Attempt{N: n, FailedAt: "guard", Findings: guard.Findings})
		run.dlog.Add(step, "ガードで止めた", "保護ファイルの変更かテストの弱体化があったから", step+"/guard.json", fmt.Sprintf("違反 %d 件", len(guard.Findings)))
		return failure, false, nil
	}
	if err := r.claim.move("verify"); err != nil {
		return "", false, err
	}
	gate := &Gate{Root: run.wt, Config: r.Config, Evidence: dir}
	gr, err := gate.Run("pr")
	if err != nil {
		return "", false, err
	}
	loop.gate = gr
	if gr.OK {
		if _, err := Git(run.wt, "-c", "user.name="+botName, "-c", "user.email="+botMail, "commit", "-q", "-m",
			fmt.Sprintf("%s: %s\n\nFactory-Run: %s\nFactory-Attempt: %d", run.rec.Ticket, run.t.Title, run.runID, n)); err != nil {
			return "", false, err
		}
		rec.Attempts = append(rec.Attempts, Attempt{N: n, OK: true})
		run.dlog.Add(step, "コミットした", "チェックと検証ステージ（pr）がすべて通ったから", step+"/gate-pr.json", "合格")
		loop.success = true
		return "", true, nil
	}
	f := gr.FirstFailure()
	loop.feedback = Feedback(f)
	rec.Tags = append(rec.Tags, tagsOf(f)...)
	rec.Attempts = append(rec.Attempts, Attempt{N: n, FailedAt: f.ID, Summary: f.Summary})
	run.dlog.Add(step, "落ちた理由と修正方法だけを次の回に渡した", "生のログを渡すと文脈を食うから", step+"/feedback.md", f.ID+"："+f.Summary)
	return Signature(f), false, nil
}

// breakers は予算とサーキットブレーカー②（同じ失敗が2回続いた）を見る。止めるなら true。
func (r *Runner) breakers(run *ticketRun, loop *attemptLoop, failure, step string, budget Budget) bool {
	rec := run.rec
	// 予算：使った量が1チケットの予算に届いたら、次の試行はしない（暴走して払い続けないため）
	if over, why := budget.Over(rec.Usage); over {
		rec.StopReason = "budget"
		rec.Tags = append(rec.Tags, "breaker:budget")
		fmt.Printf("  ■ 予算: %s。打ち切って人に返します。\n", why)
		run.dlog.Add(step, "打ち切った（予算）", why, "run.json の usage", "人に差し戻し")
		return true
	}
	// サーキットブレーカー②：同じ失敗が2回続いた＝同じところで詰まっている
	if failure == loop.lastFailure {
		rec.StopReason = "same-failure"
		rec.Tags = append(rec.Tags, "breaker:same-failure")
		fmt.Println("  ■ サーキットブレーカー: 同じ失敗が2回続きました。打ち切って人に返します。")
		run.dlog.Add(step, "打ち切った（サーキットブレーカー）", "同じ失敗が2回続き、同じところで詰まっているから", step+"/feedback.md", "人に差し戻し")
		return true
	}
	loop.lastFailure = failure
	return false
}

// reportPassed は合格したときの後始末：マージの目安を出し、PRの説明文を書いて、次の人の番を伝える。
func (r *Runner) reportPassed(run *ticketRun, loop *attemptLoop) {
	rec := run.rec
	rec.Result = "passed"
	rec.Merge = r.mergeCheck(run.wt, run.evidence, rec, loop.guard, run.mode, run.dlog)
	r.claim.release("passed")
	r.recordState(rec)
	body := BuildPRBody(run.t, rec, loop.guard, loop.gate, run.rel)
	_ = os.WriteFile(filepath.Join(run.evidence, "pr-body.md"), []byte(body), 0o644)
	r.finish(rec, run.evidence, run.started)
	fmt.Printf("✔ %s 完了。ブランチ %s にコミットしました。\n", rec.Ticket, run.branch)
	fmt.Printf("  PRの説明文（エビデンスつき）: %s/pr-body.md\n", run.rel)
	fmt.Printf("  リスク %s：人の承認 %d 人が必要\n", loop.guard.Risk.Level, loop.guard.Risk.RequiredApprovals)
	if rec.Merge.Ready {
		fmt.Println("  マージの目安：OK（" + strings.Join(rec.Merge.Checked, "・") + "）")
	} else {
		fmt.Println("  マージの目安：まだマージしない（" + strings.Join(rec.Merge.Reasons, "／") + "）")
	}
	if r.Config.Integrations.Bitbucket.Repo != "" {
		member := ""
		if run.member != "" && r.Config.Team.Enabled() {
			member = " --member " + run.member
		}
		fmt.Printf("  次は人の番：差分を見て、よければ ./factory.sh publish --ticket %s%s（push して Bitbucket に PR を作り、Jira に書き戻す）\n", rec.Ticket, member)
		return
	}
	fmt.Printf("  次は人の番：差分を見て、よければ push して PR を作る（git push -u origin %s）\n", run.branch)
}

// reportGaveUp は通らなかったときの後始末：チケットを人に返し、理由を伝える。
func (r *Runner) reportGaveUp(run *ticketRun) {
	rec := run.rec
	rec.Result = "gave-up"
	if rec.StopReason == "worker-stop" {
		r.claim.release("asked") // 人-回答待ち（flow に asked がなければ止まったまま）
	} else {
		r.claim.release("stopped")
	}
	r.recordState(rec)
	r.finish(rec, run.evidence, run.started)
	why := map[string]string{"no-progress": "進捗がなくなった", "same-failure": "同じ失敗をくり返した", "budget": "予算に届いた", "worker-stop": "ワーカーが人に聞きたいことを残して止まった"}[rec.StopReason]
	if why == "" {
		why = fmt.Sprintf("%d 回で通らなかった", r.Config.MaxAttempts)
	}
	fmt.Printf("✖ %s は%sので、人に差し戻します。エビデンス: %s\n", rec.Ticket, why, run.rel)
}

// finish は run.json と history.jsonl（⑥記録）に書く。evidenceRoot を共有フォルダに向ければ、記録はリポジトリの外に残る。
func (r *Runner) finish(rec *RunRecord, evidence string, started time.Time) {
	rec.Seconds = time.Since(started).Round(100 * time.Millisecond).Seconds()
	_ = writeJSON(filepath.Join(evidence, "run.json"), rec)
	b, _ := json.Marshal(rec)
	name := "history.jsonl"
	if rec.Member != "" {
		name = "history-" + rec.Member + ".jsonl" // メンバーごとのファイル：共有フォルダで同時に書いても混ざらない
	}
	f, err := os.OpenFile(filepath.Join(Abs(r.Root, r.Config.EvidenceRoot), name), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err == nil {
		_, _ = f.Write(append(b, '\n'))
		_ = f.Close()
	}
}

func (r *Runner) prepareWorktree(wt, branch string) error {
	_, _ = Git(r.Root, "worktree", "prune") // 消えた worktree の記録を掃除（残っているとブランチを消せない）
	if _, err := os.Stat(wt); err == nil {
		_, _ = Git(r.Root, "worktree", "remove", "--force", wt)
	}
	_, _ = Git(r.Root, "branch", "-D", branch)
	base := r.Base
	if base == "" {
		base = "HEAD"
	} else if _, err := Git(r.Root, "rev-parse", "--verify", "-q", base+"^{commit}"); err != nil {
		return fmt.Errorf("--base %s が見つかりません", base)
	}
	if _, err := Git(r.Root, "worktree", "add", "-q", "-b", branch, wt, base); err != nil {
		return err
	}
	// 画面の依存（node_modules）は大きいので、元のリポジトリのものを共有する（なければ検証ステージで npm ci する）
	src := filepath.Join(r.Root, r.Config.WebDir, "node_modules")
	if _, err := os.Stat(src); err == nil {
		_ = linkDir(src, filepath.Join(wt, r.Config.WebDir, "node_modules"))
	}
	return nil
}

func (r *Runner) pinAcceptance(t *Ticket, wt string) (string, error) {
	src := filepath.Join(t.Dir, "acceptance")
	entries, err := os.ReadDir(src)
	if err != nil {
		return "", fmt.Errorf("%s に受け入れテストがありません: %w", t.ID, err)
	}
	dest := filepath.Join(wt, t.AcceptanceDir)
	_ = os.MkdirAll(dest, 0o755)
	for _, e := range entries {
		b, err := os.ReadFile(filepath.Join(src, e.Name()))
		if err != nil {
			return "", err
		}
		if err := os.WriteFile(filepath.Join(dest, e.Name()), b, 0o644); err != nil {
			return "", err
		}
	}
	if _, err := Git(wt, "add", "-A"); err != nil {
		return "", err
	}
	if _, err := Git(wt, "-c", "user.name="+botName, "-c", "user.email="+botMail, "commit", "-q", "-m",
		t.ID+": 受け入れテストを固定（ファクトリーが追加）"); err != nil {
		return "", err
	}
	return Git(wt, "rev-parse", "HEAD")
}

func (r *Runner) confirmRed(t *Ticket, wt string) (bool, string) {
	var res Result
	if t.Lang == "web" {
		res = Run(filepath.Join(wt, r.Config.WebDir), 5*time.Minute, nil, "npx", "vitest", "run", "-t", t.TestPrefix())
		if strings.Contains(res.Output, "No test files found") || strings.Contains(res.Output, "no tests") {
			return false, "受け入れテストが見つからない"
		}
	} else {
		res = Run(wt, 5*time.Minute, nil, "go", "test", "-count=1", "-run", "^"+t.TestPrefix(), "./"+t.AcceptanceDir)
		if strings.Contains(res.Output, "no tests to run") {
			return false, "受け入れテストが見つからない（関数名は " + t.TestPrefix() + " で始める）"
		}
	}
	switch {
	case res.OK():
		return false, "受け入れテストが作業前から全部通る＝何も確かめていない"
	case strings.Contains(res.Output, "undefined") || strings.Contains(res.Output, "is not a function") ||
		strings.Contains(res.Output, "Failed to resolve import") || strings.Contains(res.Output, "build failed"):
		return true, "受け入れテストがまだ動かない（APIがない）＝Red"
	default:
		return true, "受け入れテストが落ちる＝Red"
	}
}

var secretName = regexp.MustCompile(`(?i)TOKEN|SECRET|PASSW|API_?KEY|CREDENTIAL|PRIVATE|SESSION|COOKIE`)

// agentEnv はコーディングエージェントに渡す環境変数。秘密っぽいものは外す（許可リストにあるものだけ通す）。openai/symphony の SPEC と同じ考え方。
func (r *Runner) agentEnv(t *Ticket, n int, prompt string) (env, stripped []string) {
	allow := map[string]bool{}
	// Windows の環境変数の名前は大文字と小文字を区別しない（Path と PATH は同じ）ので、そろえて比べる
	norm := func(k string) string {
		if runtime.GOOS == "windows" {
			return strings.ToUpper(k)
		}
		return k
	}
	for _, a := range r.Config.AgentEnvAllow {
		allow[norm(a)] = true
	}
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		if secretName.MatchString(k) && !allow[norm(k)] {
			stripped = append(stripped, k)
			continue
		}
		env = append(env, kv)
	}
	env = append(env, "FACTORY_REPO_ROOT="+r.Root, "FACTORY_TICKET="+t.ID, "FACTORY_ATTEMPT="+strconv.Itoa(n), "FACTORY_PROMPT_FILE="+prompt)
	return env, stripped
}

func (r *Runner) runAgent(agent Agent, wt, prompt string, t *Ticket, n int, budgetLeft float64, usageFile string) Result {
	self, _ := os.Executable()
	env, stripped := r.agentEnv(t, n, prompt)
	env = append(env, "FACTORY_USAGE_FILE="+usageFile, "FACTORY_ROLE=worker", "FACTORY_MODEL_SELECTED="+agent.Model,
		"FACTORY_STOP_FILE="+filepath.Join(filepath.Dir(prompt), "stop.md"))
	if len(stripped) > 0 {
		fmt.Printf("  秘密っぽい環境変数 %d 個を外してコーディングエージェントを起動（名前は agent-env.json）\n", len(stripped))
		_ = writeJSON(filepath.Join(filepath.Dir(prompt), "agent-env.json"), map[string]any{"stripped": stripped})
	}
	timeout := time.Duration(r.Config.AgentTimeoutMinute) * time.Minute
	if agent.Args != nil {
		text, err := os.ReadFile(prompt)
		if err != nil {
			return Result{Code: -1, Output: err.Error()}
		}
		args := ExpandAgentArgs(agent.FullArgs(budgetLeft, r.Config.Budget.MaxAICredits), self, prompt, string(text), filepath.Dir(prompt),
			"{model}", agent.Model, "{budget_left}", fmt.Sprintf("%.4f", budgetLeft), "{ai_credits}", strconv.Itoa(r.Config.Budget.MaxAICredits))
		return Run(wt, timeout, env, args[0], args[1:]...)
	}
	cmd := strings.ReplaceAll(agent.Command, "{factory}", `"`+self+`"`)
	cmd = strings.ReplaceAll(cmd, "{prompt}", `"`+prompt+`"`)
	cmd = strings.ReplaceAll(cmd, "{evidence}", `"`+filepath.Dir(prompt)+`"`)
	return Shell(wt, timeout, env, cmd)
}

// firstLineOf は文の1行目。
func firstLineOf(s string) string {
	l, _, _ := strings.Cut(s, "\n")
	return l
}

func buildPrompt(t *Ticket, feedback string, n int, newTests bool) string {
	var b strings.Builder
	b.WriteString("# 作業指示（ファクトリーが自動で作成）\n\n")
	b.WriteString("まず AGENTS.md を読んでください。以下のチケットを実装します。\n")
	b.WriteString("受け入れテストは固定済みです。テスト・ハーネスの設定・依存関係は変更せず、実装で通してください。\n")
	if newTests {
		b.WriteString("自分の書いたコード（エラーの枝など）のテストを、新しいファイルで足すのはかまいません。前からあるテストは変えないでください。\n")
	}
	b.WriteString("終わったら `./factory.sh gate --stage smoke` で自分で確かめてから終了してください。\n")
	b.WriteString("受け入れテストとチケットが食い違うなど、人に決めてもらわないと進めないときは、テストを直さずに、環境変数 FACTORY_STOP_FILE のファイルに理由を書いて終了してください（ファクトリーは次の試行に進まず、人に聞きます）。\n")
	b.WriteString("画面の機能を足したり変えたりしたら、harness/verify/README.md の機能の地図に足す1行を最後の報告に書いてください（harness/ は人が直します）。\n\n")
	b.WriteString(t.Text)
	if refs := t.References; len(refs) > 0 {
		b.WriteString("\n\n## 見た目の見本\n画面はこの見本に合わせてください（テストは見た目を見ないので、人がスマホの幅の画面写真と見比べます）。\n")
		for _, r := range refs {
			fmt.Fprintf(&b, "- %s\n", r)
		}
	}
	if feedback != "" {
		fmt.Fprintf(&b, "\n\n## 前回（試行 %d）の結果\n%s\n", n-1, feedback)
	}
	return b.String()
}

var (
	ruleTag = regexp.MustCompile(`\[([a-z0-9-]+)\] `)
	testTag = regexp.MustCompile(`^FAILED ([^:]+):`)
)

func tagsOf(s *Step) []string {
	tags := []string{"gate:" + s.ID}
	for _, d := range s.Details {
		if m := ruleTag.FindStringSubmatch(d); m != nil && s.ID == "banned" {
			tags = append(tags, "rule:"+m[1])
		}
		if m := testTag.FindStringSubmatch(d); m != nil {
			tags = append(tags, "test:"+m[1])
		}
	}
	return tags
}

func relPath(root, p string) string {
	if r, err := filepath.Rel(root, p); err == nil && !strings.HasPrefix(r, "..") {
		return filepath.ToSlash(r)
	}
	return p
}

func (r *Runner) recordState(rec *RunRecord) {
	if r.claim != nil {
		st := r.claim.state
		rec.TicketAfter = &st
	}
}

// take はチームのルールを確かめてチケットを取る。止めるときは終了コード 6。
func (r *Runner) take(t *Ticket, member string) (int, error) {
	team := r.Config.Team
	if member == "" {
		fmt.Println("✖ メンバーが決まっていません。--member alice のように指定するか、FACTORY_MEMBER を設定してください。")
		return 6, nil
	}
	if !ValidMember(member) {
		fmt.Printf("✖ メンバー名 %q は使えません（英小文字で始まる英小文字・数字・- _ の32文字まで。フォルダ名とブランチ名に使うため）\n", member)
		return 6, nil
	}
	if p := team.CheckScheme(); len(p) > 0 {
		fmt.Println("✖ サブステータスの規約（harness/factory.json の team.subStatus）が崩れています:")
		for _, x := range p {
			fmt.Println("  - " + x)
		}
		return 6, nil
	}
	tr := r.tracker()
	st, err := tr.Get(t.ID, t.State)
	if err != nil {
		return 1, err
	}
	if probs := team.CheckLabels(st); len(probs) > 0 {
		fmt.Printf("✖ %s のチケットの状態が崩れているので動かしません:\n", t.ID)
		for _, p := range probs {
			fmt.Println("  - " + p)
		}
		return 6, nil
	}
	if !team.MemberMatches(st.Assignee, member) {
		fmt.Printf("✖ %s の担当は %q です。%s のチケットではないので動かしません。\n", t.ID, st.Assignee, member)
		return 6, nil
	}
	if why := team.RunnableProblem(st); why != "" {
		fmt.Printf("✖ %s はまだ（もう）ファクトリーで動かせません：%s\n", t.ID, why)
		return 6, nil
	}
	c := &claim{tracker: tr, team: team, id: t.ID, state: st}
	if err := c.move("start"); err != nil {
		if errors.Is(err, ErrConflict) {
			fmt.Printf("✖ %s はほかの実行が先に取りました。\n", t.ID)
			return 6, nil
		}
		fmt.Printf("✖ %s を取れませんでした：%v\n", t.ID, err)
		return 6, nil
	}
	r.claim = c
	fmt.Printf("  担当 %s（%s）が取りました\n", member, firstNonEmpty(team.Members[member].AIAccount, "AIのアカウントの種類は未設定"))
	return 0, nil
}

// TrackerFor はこのリポジトリのチケット管理の写し（FACTORY_TRACKER_DIR か team.tracker.dir）。
func TrackerFor(root string, cfg *Config) FileTracker {
	r := &Runner{Root: root, Config: cfg}
	return r.tracker().(FileTracker)
}

func (r *Runner) tracker() Tracker {
	dir := r.Config.Team.Tracker.Dir
	if d := os.Getenv("FACTORY_TRACKER_DIR"); d != "" {
		dir = d
	}
	if dir == "" {
		dir = ".factory/tracker"
	}
	return FileTracker{Dir: Abs(r.Root, dir)}
}

func firstNonEmpty(xs ...string) string {
	for _, x := range xs {
		if x != "" {
			return x
		}
	}
	return ""
}

// mergeCheck は合格したあとに「マージしてよいか」を確かめる。夜間モードでは安全線を全部かける。
func (r *Runner) mergeCheck(wt, evidence string, rec *RunRecord, guard *GuardResult, mode string, dlog *DecisionLog) *MergeCheck {
	m := &MergeCheck{Checked: []string{"検証ステージ（pr）に合格"}}
	if guard != nil {
		for _, n := range guard.Notices {
			m.Notices = append(m.Notices, n.Path+"："+n.Message)
		}
	}
	var ui, human []string
	if guard != nil {
		for _, line := range guard.Changed {
			f := strings.Fields(line) // 「M app/web/src/App.tsx」の形
			if len(f) == 0 {
				continue
			}
			c := f[len(f)-1]
			if MatchAny(r.Config.RecordingFor, c) && !isTestFile(c) {
				ui = append(ui, c)
			}
			if mode == "night" && MatchAny(r.Config.Night.HumanOnly, c) {
				human = append(human, c)
			}
		}
	}
	if len(human) > 0 {
		m.Reasons = append(m.Reasons, "夜間に人の承認が要る場所を触った（"+strings.Join(human, ", ")+"）")
	} else if mode == "night" {
		m.Checked = append(m.Checked, "人の承認が要る場所は触っていない")
	}
	if len(ui) > 0 {
		if mode == "night" && r.Config.Night.RecordLocally {
			g := &Gate{Root: wt, Config: r.Config, Evidence: filepath.Join(evidence, "record"), Quiet: true, Base: rec.BaseCommit}
			res, err := g.Run("record")
			if err == nil && res.OK && len(Videos(g.recordings)) > 0 {
				for _, v := range Videos(g.recordings) {
					m.Recordings = append(m.Recordings, "record/"+v)
				}
				m.Checked = append(m.Checked, fmt.Sprintf("画面の操作の録画 %d 本", len(m.Recordings)))
			} else {
				m.Reasons = append(m.Reasons, "画面を変えたのに録画がない（ブラウザが動く環境の record ステージで撮る）")
			}
		} else {
			m.Reasons = append(m.Reasons, "画面を変えたので、CI の record ステージで録画を撮るまでマージしない")
		}
	}
	if len(ui) > 0 {
		// テストは見た目を見ない。人がスマホの幅の画面写真を見本と見比べて OK を出すまでマージしない
		m.Reasons = append(m.Reasons, fmt.Sprintf("画面を変えたので、人がスマホの幅の画面写真を見本と見比べて OK（ラベル %s）を出すまでマージしない", r.Config.Visual.label()))
		if t, err := LoadTicket(r.Root, rec.Ticket); err == nil {
			if refs := t.References; len(refs) > 0 {
				m.Notices = append(m.Notices, "見た目の見本："+strings.Join(refs, ", "))
			} else if r.Config.Visual.RequireReference {
				m.Reasons = append(m.Reasons, "画面を変えるチケットに見た目の見本（tickets/"+rec.Ticket+"/reference/）がない")
			}
		}
	}
	if r.Config.Mutation.PerTicket && guard != nil {
		if pkgs := changedGoPackages(guard.Changed, r.Config.DataFiles); len(pkgs) > 0 {
			g := &Gate{Root: wt, Config: r.Config, Evidence: filepath.Join(evidence, "mutation"), Quiet: true}
			st := g.mutationRun("ticket-mutation", "変えた行のミューテーション", "mutation-ticket.json", pkgs, rec.BaseCommit)
			if st.OK {
				m.Checked = append(m.Checked, "変えた行のミューテーション："+st.Summary)
			} else {
				m.Reasons = append(m.Reasons, "変えた行のミューテーションが基準に届かない（"+st.Summary+"）。テストを足すか、人が生き残りを見るまでマージしない")
				m.Notices = append(m.Notices, st.Details...)
			}
		}
	}
	if mode == "night" && r.Config.Night.RerunGate {
		g := &Gate{Root: wt, Config: r.Config, Evidence: filepath.Join(evidence, "rerun"), Quiet: true}
		if res, err := g.Run("pr"); err != nil || !res.OK {
			why := "もう一度の検証で落ちた"
			if res != nil && res.FirstFailure() != nil {
				why += "（" + res.FirstFailure().Title + "）"
			}
			m.Reasons = append(m.Reasons, why+"。フレーキーテストのままマージしない")
		} else {
			m.Checked = append(m.Checked, "もう一度検証しても合格（不安定ではない）")
		}
	}
	m.Ready = len(m.Reasons) == 0
	if dlog != nil {
		result := "マージしてよい"
		if !m.Ready {
			result = "まだマージしない：" + strings.Join(m.Reasons, "／")
		}
		dlog.Add("merge", "マージの目安を確かめた", "ファクトリーはマージしない。人と自動化が朝に見る目安", "run.json の merge", result)
	}
	return m
}

// changedGoPackages は、変わった Go のファイル（テストとデータは除く）があるパッケージを ./dir の形で返す。
func changedGoPackages(changed, dataFiles []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, line := range changed {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		c := f[len(f)-1]
		if f[0] == "D" || !strings.HasSuffix(c, ".go") || isTestFile(c) || MatchAny(dataFiles, c) {
			continue
		}
		d := "./" + filepath.ToSlash(filepath.Dir(c))
		if !seen[d] {
			seen[d] = true
			out = append(out, d)
		}
	}
	sort.Strings(out)
	return out
}

// acceptanceFormat は固定した受け入れテストのうち、書式がずれているファイルを返す（Go は gofmt、画面は prettier）。
func (r *Runner) acceptanceFormat(t *Ticket, wt string) []string {
	entries, err := os.ReadDir(filepath.Join(t.Dir, "acceptance"))
	if err != nil {
		return nil
	}
	var bad, web []string
	for _, e := range entries {
		rel := filepath.ToSlash(filepath.Join(t.AcceptanceDir, e.Name()))
		p := filepath.Join(wt, rel)
		switch {
		case strings.HasSuffix(e.Name(), ".go"):
			b, err := os.ReadFile(p)
			if err != nil {
				continue
			}
			if f, err := format.Source(b); err == nil && string(f) != string(b) {
				bad = append(bad, rel)
			}
		case r.Config.WebDir != "" && strings.HasPrefix(rel, r.Config.WebDir+"/"):
			web = append(web, strings.TrimPrefix(rel, r.Config.WebDir+"/"))
		}
	}
	if len(web) > 0 {
		dir := filepath.Join(wt, r.Config.WebDir)
		if _, err := os.Stat(filepath.Join(dir, "node_modules", ".bin", "prettier")); err == nil {
			res := Run(dir, 2*time.Minute, nil, "npx", append([]string{"prettier", "--check"}, web...)...)
			if !res.OK() {
				for _, w := range web {
					if strings.Contains(res.Output, w) {
						bad = append(bad, r.Config.WebDir+"/"+w)
					}
				}
			}
		}
	}
	return bad
}
