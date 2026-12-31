package factory

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// マージキュー：取り込み先（main）に書くのはキューだけ。まとめて（最大3本）その正確なコミットで検証し、
// 落ちたら半分ずつに分けて原因の1本を探して差し戻し、残りは取り込む（二分探索で O(log N) 回の検証）。
// 投稿の「PRなしで main に直接」は採らない：キューに入れられるのは、人が承認した合格済みのブランチだけ。

// QueueConfig は harness/factory.json の queue。
type QueueConfig struct {
	Target   string   `json:"target"`   // 取り込み先のブランチ
	Batch    int      `json:"batch"`    // 1回にまとめる本数の上限
	Stage    string   `json:"stage"`    // まとめを検証するステージ
	Solo     []string `json:"solo"`     // これを触るブランチは1本だけで検証する（ファクトリー・設定・CI）
	Dir      string   `json:"dir"`      // キューの記録の置き場所
	Approval bool     `json:"approval"` // true なら、人の承認（--approved-by）がないものは入れない
}

// QueueEntry はキューの1本。
type QueueEntry struct {
	Branch     string `json:"branch"`
	Ticket     string `json:"ticket,omitempty"`
	ApprovedBy string `json:"approvedBy,omitempty"`
	AddedAt    string `json:"addedAt"`
	State      string `json:"state"` // waiting / landed / bounced
	Reason     string `json:"reason,omitempty"`
	Landed     string `json:"landedSha,omitempty"`
	Solo       bool   `json:"solo,omitempty"`
}

// QueueCheck は1回の検証（どのまとめを、どの正確なコミットで、結果はどうだったか）。
type QueueCheck struct {
	At       string   `json:"at"`
	Branches []string `json:"branches"`
	SHA      string   `json:"sha"`
	OK       bool     `json:"ok"`
	Failed   string   `json:"failed,omitempty"`
}

// Queue はキューの読み書き。
type Queue struct {
	Root   string
	Config *Config
	Gate   func(dir, evidence string) (bool, string) // 差し替え用（既定は設定したステージの gate）
	Checks []QueueCheck
}

func (q *Queue) dir() string {
	d := q.Config.Queue.Dir
	if d == "" {
		d = ".factory/queue"
	}
	return Abs(q.Root, d)
}

func (q *Queue) load() ([]*QueueEntry, error) {
	b, err := os.ReadFile(filepath.Join(q.dir(), "queue.json"))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var es []*QueueEntry
	return es, json.Unmarshal(b, &es)
}

func (q *Queue) save(es []*QueueEntry) error {
	if err := os.MkdirAll(q.dir(), 0o755); err != nil {
		return err
	}
	return writeJSON(filepath.Join(q.dir(), "queue.json"), es)
}

// Add はブランチをキューに入れる。人の承認と、ファクトリーの「マージしてよい」を確かめる。
func (q *Queue) Add(branch, approvedBy, ticket string) error {
	if os.Getenv("FACTORY_ROLE") != "" {
		return errors.New("キューに入れるのは人です（AIは入れられません）")
	}
	if _, err := Git(q.Root, "rev-parse", "--verify", "-q", "refs/heads/"+branch); err != nil {
		return fmt.Errorf("ブランチ %s がありません", branch)
	}
	if q.Config.Queue.Approval {
		if approvedBy == "" {
			return errors.New("人の承認がありません。PR を承認した人を --approved-by で付けてください（PRと人の承認は残す）")
		}
		if len(q.Config.Team.Members) > 0 {
			if _, ok := q.Config.Team.Members[approvedBy]; !ok {
				return fmt.Errorf("%q はチームのメンバーではないので承認できません", approvedBy)
			}
		}
	}
	// ファクトリーが「まだマージしない」と書いたもの（録画なし・不安定など）は入れない
	if ticket != "" {
		if ready, why := q.mergeReady(ticket, branch); !ready {
			return fmt.Errorf("ファクトリーの記録が「まだマージしない」です：%s", why)
		}
	}
	es, err := q.load()
	if err != nil {
		return err
	}
	for _, e := range es {
		if e.Branch == branch && e.State == "waiting" {
			return fmt.Errorf("%s はもうキューにあります", branch)
		}
	}
	changed, _ := Git(q.Root, "diff", "--name-only", q.target()+"..."+branch)
	solo := false
	for _, f := range strings.Split(changed, "\n") {
		if f = strings.TrimSpace(f); f != "" && MatchAny(q.Config.Queue.Solo, f) {
			solo = true
		}
	}
	es = append(es, &QueueEntry{Branch: branch, Ticket: ticket, ApprovedBy: approvedBy, AddedAt: time.Now().Format(time.RFC3339), State: "waiting", Solo: solo})
	return q.save(es)
}

func (q *Queue) target() string {
	if q.Config.Queue.Target != "" {
		return q.Config.Queue.Target
	}
	return "main"
}

// mergeReady は、そのブランチの一番新しい run.json の merge を見る。
func (q *Queue) mergeReady(ticket, branch string) (bool, string) {
	runs, _ := filepath.Glob(filepath.Join(Abs(q.Root, q.Config.EvidenceRoot), "*", ticket, "*", "run.json"))
	more, _ := filepath.Glob(filepath.Join(Abs(q.Root, q.Config.EvidenceRoot), ticket, "*", "run.json"))
	runs = append(runs, more...)
	for i := len(runs) - 1; i >= 0; i-- {
		var rec RunRecord
		b, err := os.ReadFile(runs[i])
		if err != nil || json.Unmarshal(b, &rec) != nil || rec.Branch != branch {
			continue
		}
		if rec.Result != "passed" {
			return false, "ファクトリーで合格していない（" + rec.Result + "）"
		}
		if rec.Merge != nil && !rec.Merge.Ready {
			return false, strings.Join(rec.Merge.Reasons, "／")
		}
		return true, ""
	}
	return true, "" // ファクトリーの記録がない（人のブランチ）ときは、検証ステージに任せる
}

// Run は待っているブランチを、まとめて検証して取り込む。戻り値は取り込んだ本数と差し戻した本数。
func (q *Queue) Run() (landed, bounced int, err error) {
	if os.Getenv("FACTORY_ROLE") != "" {
		return 0, 0, errors.New("キューを回すのは人かCIです")
	}
	es, err := q.load()
	if err != nil {
		return 0, 0, err
	}
	batch := q.Config.Queue.Batch
	if batch <= 0 {
		batch = 3
	}
	base, err := Git(q.Root, "rev-parse", q.target())
	if err != nil {
		return 0, 0, fmt.Errorf("取り込み先 %s がありません", q.target())
	}
	var waiting []*QueueEntry
	for _, e := range es {
		if e.State == "waiting" {
			waiting = append(waiting, e)
		}
	}
	for len(waiting) > 0 {
		// まとめを作る：ファクトリー・設定・CI を触るものは1本だけ
		n := 0
		var group []*QueueEntry
		for n < len(waiting) && len(group) < batch {
			e := waiting[n]
			if e.Solo && len(group) > 0 {
				break
			}
			group = append(group, e)
			n++
			if e.Solo {
				break
			}
		}
		waiting = waiting[n:]
		base, err = q.try(group, base)
		if err != nil {
			return landed, bounced, err
		}
		for _, e := range group {
			switch e.State {
			case "landed":
				landed++
			case "bounced":
				bounced++
			}
		}
	}
	if err := q.land(base); err != nil {
		return landed, bounced, err
	}
	_ = writeJSON(filepath.Join(q.dir(), "checks-"+time.Now().Format("20060102-150405")+".json"), q.Checks)
	return landed, bounced, q.save(es)
}

// try はまとめを base の上に1列に積んだコミットを作って検証する。落ちたら半分に分けて調べる。
func (q *Queue) try(group []*QueueEntry, base string) (string, error) {
	sha, conflict, err := q.stack(group, base)
	if err != nil {
		return base, err
	}
	if conflict != nil {
		// 積めなかった（ぶつかった）1本は差し戻し、残りでやり直す
		conflict.State, conflict.Reason = "bounced", "取り込み先とぶつかった（rebase してから入れ直す）"
		var rest []*QueueEntry
		for _, e := range group {
			if e != conflict {
				rest = append(rest, e)
			}
		}
		if len(rest) == 0 {
			return base, nil
		}
		return q.try(rest, base)
	}
	ok, failed := q.check(group, sha)
	if ok {
		for _, e := range group {
			e.State, e.Landed = "landed", sha
		}
		return sha, nil
	}
	if len(group) == 1 {
		group[0].State, group[0].Reason = "bounced", "検証で落ちた（"+failed+"）"
		return base, nil
	}
	mid := len(group) / 2
	base, err = q.try(group[:mid], base)
	if err != nil {
		return base, err
	}
	return q.try(group[mid:], base)
}

// stack は base から使い捨ての worktree を作り、各ブランチのコミットを順に積む（マージコミットは作らない）。
func (q *Queue) stack(group []*QueueEntry, base string) (sha string, conflict *QueueEntry, err error) {
	wt := filepath.Join(q.dir(), "work")
	_, _ = Git(q.Root, "worktree", "remove", "--force", wt)
	_, _ = Git(q.Root, "worktree", "prune")
	if _, err := Git(q.Root, "worktree", "add", "-q", "--detach", wt, base); err != nil {
		return "", nil, err
	}
	defer func() {
		_, _ = Git(q.Root, "worktree", "remove", "--force", wt)
	}()
	for _, e := range group {
		mb, err := Git(q.Root, "merge-base", base, e.Branch)
		if err != nil {
			return "", e, nil
		}
		if _, err := Git(wt, "-c", "user.name=factory-queue", "-c", "user.email=queue@localhost", "cherry-pick", "--allow-empty", mb+".."+e.Branch); err != nil {
			_, _ = Git(wt, "cherry-pick", "--abort")
			return "", e, nil
		}
	}
	sha, err = Git(wt, "rev-parse", "HEAD")
	return sha, nil, err
}

// check はまとめた正確なコミット（sha）で検証ステージを回す。
func (q *Queue) check(group []*QueueEntry, sha string) (bool, string) {
	wt := filepath.Join(q.dir(), "check")
	_, _ = Git(q.Root, "worktree", "remove", "--force", wt)
	_, _ = Git(q.Root, "worktree", "prune")
	var names []string
	for _, e := range group {
		names = append(names, e.Branch)
	}
	rec := QueueCheck{At: time.Now().Format(time.RFC3339), Branches: names, SHA: sha}
	defer func() { q.Checks = append(q.Checks, rec) }()
	if _, err := Git(q.Root, "worktree", "add", "-q", "--detach", wt, sha); err != nil {
		rec.Failed = err.Error()
		return false, rec.Failed
	}
	defer func() { _, _ = Git(q.Root, "worktree", "remove", "--force", wt) }()
	if src := filepath.Join(q.Root, q.Config.WebDir, "node_modules"); exists(src) {
		_ = linkDir(src, filepath.Join(wt, q.Config.WebDir, "node_modules"))
	}
	gate := q.Gate
	if gate == nil {
		gate = func(dir, evidence string) (bool, string) {
			stage := q.Config.Queue.Stage
			if stage == "" {
				stage = "pr"
			}
			res, err := (&Gate{Root: dir, Config: q.Config, Evidence: evidence, Quiet: true}).Run(stage)
			if err != nil {
				return false, err.Error()
			}
			if !res.OK {
				f := res.FirstFailure()
				return false, f.Title + "：" + f.Summary
			}
			return true, ""
		}
	}
	ok, why := gate(wt, filepath.Join(q.dir(), "evidence", sha[:12]))
	rec.OK, rec.Failed = ok, why
	return ok, why
}

// land は取り込み先を新しいコミットまで進める。取り込み先を手元で開いているなら、変更がないときだけ早送りする。
func (q *Queue) land(sha string) error {
	cur, err := Git(q.Root, "rev-parse", q.target())
	if err != nil || cur == sha {
		return err
	}
	head, _ := Git(q.Root, "symbolic-ref", "-q", "--short", "HEAD")
	if head == q.target() {
		if st, _ := Git(q.Root, "status", "--porcelain", "--untracked-files=no"); st != "" {
			return fmt.Errorf("%s を開いていて変更が残っているので、取り込みを止めました（変更を片づけてから queue run）", q.target())
		}
		_, err := Git(q.Root, "merge", "--ff-only", sha)
		return err
	}
	_, err = Git(q.Root, "update-ref", "refs/heads/"+q.target(), sha, cur)
	return err
}

// Entries はキューの中身（表示用）。
func (q *Queue) Entries() ([]*QueueEntry, error) { return q.load() }
