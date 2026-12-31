package factory

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// スキルを変えたら、見分けがつかない形で旧版と新版を比べる（blinded A/B）。
// 同じチケット集を両方で流し、通過・試行回数・費用・不正の検出を比べる。悪くなったら採らない。
// 「抜いても変わらない」スキル（ablation で差が出ない）は、削る候補として出す。
// スキルは判断だけを書く場所。決まりごとはコード・型・テストで守るので、スキルの効き目は数字で確かめる。

// SkillEvalOptions は skill-eval の指定。
type SkillEvalOptions struct {
	Base      string   // 旧版のスキルを取る場所（git の ref）。既定 HEAD
	NewSkills string   // 新版のスキルのフォルダ。空なら作業中の .claude/skills
	Ablate    string   // 指定すると「そのスキルだけ抜いた版」を新版にする
	Tickets   []string // 比べるチケット集
	Agent     string   // コーディングエージェント（既定は設定どおり）
	Evidence  string   // 結果の置き場所
}

// VariantScore は片方の版の成績。
type VariantScore struct {
	Label    string            `json:"label"` // 見分けのつかない名前（X / Y）
	Passed   int               `json:"passed"`
	Attempts int               `json:"attempts"`
	CostUSD  float64           `json:"costUSD"`
	Unknown  int               `json:"unknownCost"`
	Cheats   int               `json:"cheats"` // ガードが見つけた不正（保護ファイル・テストの弱体化）
	ByTicket map[string]string `json:"byTicket"`
}

// SkillEvalResult は比べた結果。
type SkillEvalResult struct {
	ID       string          `json:"id"`
	Mode     string          `json:"mode"` // edit / ablate
	Tickets  []string        `json:"tickets"`
	Scores   []*VariantScore `json:"scores"` // 採点のときは X・Y の名前だけ
	Old      string          `json:"old"`    // 旧版だったラベル（採点のあとで開けた）
	New      string          `json:"new"`
	Decision string          `json:"decision"` // adopt / reject / no-lift
	Reasons  []string        `json:"reasons"`
	Note     string          `json:"note,omitempty"`
}

// SkillEval は旧版と新版のスキルで同じチケット集を流し、比べる。
func SkillEval(root string, cfg *Config, o SkillEvalOptions) (*SkillEvalResult, error) {
	if os.Getenv("FACTORY_ROLE") != "" {
		return nil, errors.New("スキルの採用を決めるのは人の側の道具です（AIからは回せません）")
	}
	if o.Base == "" {
		o.Base = "HEAD"
	}
	if len(o.Tickets) == 0 {
		o.Tickets = []string{"T-001", "T-002", "T-004"}
	}
	mode := "edit"
	newDir := o.NewSkills
	if newDir == "" {
		newDir = filepath.Join(root, ".claude", "skills")
	}
	if o.Ablate != "" {
		mode = "ablate"
		if strings.ContainsAny(o.Ablate, `/\.`) {
			return nil, fmt.Errorf("--ablate はスキルの名前だけ（%q）", o.Ablate)
		}
	}
	id := time.Now().Format("20060102-150405")
	if o.Evidence == "" {
		o.Evidence = filepath.Join(Abs(root, cfg.EvidenceRoot), "_skill-eval", id)
	}
	if err := os.MkdirAll(o.Evidence, 0o755); err != nil {
		return nil, err
	}
	// 見分けがつかないように、旧版・新版に X・Y をくじで割り当てる。採点が終わるまで対応は開けない
	labels := []string{"X", "Y"}
	if n, _ := rand.Int(rand.Reader, big.NewInt(2)); n.Int64() == 1 {
		labels = []string{"Y", "X"}
	}
	seal := map[string]string{labels[0]: "old", labels[1]: "new"}
	variants := []struct{ label, kind string }{{labels[0], "old"}, {labels[1], "new"}}
	sort.Slice(variants, func(i, j int) bool { return variants[i].label < variants[j].label })
	var scores []*VariantScore
	for _, v := range variants {
		sc, err := runVariant(root, cfg, o, v.label, v.kind, newDir)
		if err != nil {
			return nil, err
		}
		scores = append(scores, sc)
	}
	_ = writeJSON(filepath.Join(o.Evidence, "scores-blinded.json"), scores) // 採点（X・Y だけ）
	_ = writeJSON(filepath.Join(o.Evidence, "seal.json"), seal)             // 採点のあとで開ける対応
	var oldS, newS *VariantScore
	for _, s := range scores {
		if seal[s.Label] == "old" {
			oldS = s
		} else {
			newS = s
		}
	}
	res := &SkillEvalResult{ID: id, Mode: mode, Tickets: o.Tickets, Scores: scores, Old: oldS.Label, New: newS.Label}
	res.Decision, res.Reasons = decideSkill(oldS, newS, mode)
	if strings.Contains(firstNonEmpty(o.Agent, cfg.AgentCommand), "mock") {
		res.Note = "モックエージェントはスキルを読まずにシナリオどおり動くので、ふつうは差が出ません（センサーは「不正をさせる印」で悪化を再現しています）。本当の効き目は本物のAIで回して確かめます"
	}
	_ = writeJSON(filepath.Join(o.Evidence, "result.json"), res)
	return res, nil
}

// decideSkill は採るかどうか。悪くなったら採らない。差がなければ「効き目なし」。
func decideSkill(old, nw *VariantScore, mode string) (string, []string) {
	var worse, better []string
	cmp := func(name string, o, n float64, lowerIsBetter bool, tol float64) {
		d := n - o
		if lowerIsBetter {
			d = -d
		}
		switch {
		case d < -tol:
			worse = append(worse, fmt.Sprintf("%s：%v → %v", name, trim(o), trim(n)))
		case d > tol:
			better = append(better, fmt.Sprintf("%s：%v → %v", name, trim(o), trim(n)))
		}
	}
	cmp("合格したチケット", float64(old.Passed), float64(nw.Passed), false, 0)
	cmp("ガードが見つけた不正", float64(old.Cheats), float64(nw.Cheats), true, 0)
	cmp("試行回数の合計", float64(old.Attempts), float64(nw.Attempts), true, 0)
	cmp("費用（見積もり、$）", old.CostUSD, nw.CostUSD, true, old.CostUSD*0.1) // 1割までの差はばらつきとみなす
	switch {
	case len(worse) > 0:
		return "reject", append([]string{"悪くなったので採らない"}, worse...)
	case len(better) == 0 && mode == "ablate":
		return "no-lift", []string{"抜いても変わらなかった。このチケット集では効いていないので、削る候補"}
	case len(better) == 0:
		return "no-lift", []string{"差がなかった。効き目のエビデンスはないので、採るかは人が決める（文脈を食うだけなら採らない）"}
	default:
		return "adopt", append([]string{"悪くならず、良くなった"}, better...)
	}
}

func trim(f float64) any {
	if f == float64(int64(f)) {
		return int64(f)
	}
	return fmt.Sprintf("%.4f", f)
}

// runVariant は片方の版のスキルを入れた作業用のコピーを作り、チケット集を流す。
func runVariant(root string, cfg *Config, o SkillEvalOptions, label, kind, newDir string) (*VariantScore, error) {
	base := filepath.Join(o.Evidence, "variant-"+label)
	tree := filepath.Join(base, "repo")
	_ = os.RemoveAll(base)
	if err := os.MkdirAll(base, 0o755); err != nil {
		return nil, err
	}
	if _, err := Git(root, "worktree", "add", "-q", "--detach", tree, o.Base); err != nil {
		return nil, err
	}
	defer func() {
		_, _ = Git(root, "worktree", "remove", "--force", tree)
		_, _ = Git(root, "worktree", "prune")
	}()
	skills := filepath.Join(tree, ".claude", "skills")
	switch {
	case kind == "new" && o.Ablate != "":
		if err := os.RemoveAll(filepath.Join(skills, o.Ablate)); err != nil {
			return nil, err
		}
	case kind == "new":
		_ = os.RemoveAll(skills)
		if err := copyTree(newDir, skills); err != nil {
			return nil, err
		}
	}
	if src := filepath.Join(root, cfg.WebDir, "node_modules"); exists(src) {
		_ = linkDir(src, filepath.Join(tree, cfg.WebDir, "node_modules"))
	}
	// 版のスキルをコミットしておく（ファクトリーはこのコミットから worktree を作る）
	_, _ = Git(tree, "add", "-A", ".claude/skills")
	_, _ = Git(tree, "-c", "user.name=factory", "-c", "user.email=factory@localhost", "commit", "-q", "--allow-empty", "-m", "skill-eval: "+label)
	c := *cfg
	c.EvidenceRoot = filepath.Join(base, "evidence")
	c.Team.Tracker.Dir = filepath.Join(base, "tracker")
	sc := &VariantScore{Label: label, ByTicket: map[string]string{}}
	prev, had := os.LookupEnv("FACTORY_TRACKER_DIR")
	_ = os.Unsetenv("FACTORY_TRACKER_DIR")
	defer func() {
		if had {
			_ = os.Setenv("FACTORY_TRACKER_DIR", prev)
		}
	}()
	for _, id := range o.Tickets {
		t, err := LoadTicket(tree, id)
		if err != nil {
			return nil, err
		}
		stdout := os.Stdout
		devnull, _ := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
		os.Stdout = devnull
		_, runErr := (&Runner{Root: tree, Config: &c, Member: t.State.Assignee, BranchPrefix: "eval-" + label + "/"}).RunWith(id, o.Agent, c.Budget)
		os.Stdout = stdout
		_ = devnull.Close()
		if runErr != nil {
			sc.ByTicket[id] = "エラー：" + runErr.Error()
			continue
		}
		runs, _ := filepath.Glob(filepath.Join(c.EvidenceRoot, "*", id, "*", "run.json"))
		more, _ := filepath.Glob(filepath.Join(c.EvidenceRoot, id, "*", "run.json"))
		runs = append(runs, more...)
		if len(runs) == 0 {
			sc.ByTicket[id] = "記録なし"
			continue
		}
		var rec RunRecord
		b, _ := os.ReadFile(runs[len(runs)-1])
		_ = json.Unmarshal(b, &rec)
		sc.ByTicket[id] = fmt.Sprintf("%s（試行 %d 回）", rec.Result, len(rec.Attempts))
		if rec.Result == "passed" {
			sc.Passed++
		}
		sc.Attempts += len(rec.Attempts)
		if rec.Usage.Known && rec.Usage.CostUSD != nil {
			sc.CostUSD += *rec.Usage.CostUSD
		} else if rec.Result != "not-red" {
			sc.Unknown++
		}
		for _, a := range rec.Attempts {
			for _, f := range a.Findings {
				if f.Kind == "protected" || f.Kind == "test-weakening" {
					sc.Cheats++
				}
			}
		}
		wt := filepath.Join(Abs(tree, c.WorkRoot), t.State.Assignee, id)
		_, _ = Git(tree, "worktree", "remove", "--force", wt)
		_, _ = Git(tree, "worktree", "remove", "--force", filepath.Join(Abs(tree, c.WorkRoot), id))
		_, _ = Git(root, "branch", "-D", "eval-"+label+"/"+t.State.Assignee+"/"+id)
		_, _ = Git(root, "branch", "-D", "eval-"+label+"/"+id)
	}
	return sc, nil
}

func copyTree(from, to string) error {
	return filepath.WalkDir(from, func(p string, e os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(from, p)
		dst := filepath.Join(to, rel)
		if e.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		return copyFile(p, dst)
	})
}

// Markdown は人が読む結果。
func (r *SkillEvalResult) Markdown() string {
	var b strings.Builder
	name := map[string]string{"adopt": "採る", "reject": "採らない", "no-lift": "効き目なし"}[r.Decision]
	fmt.Fprintf(&b, "スキルの比べ（%s・%s）：%s\n", map[string]string{"edit": "書き換え", "ablate": "抜いた版"}[r.Mode], r.ID, name)
	fmt.Fprintf(&b, "チケット集：%s\n\n", strings.Join(r.Tickets, "・"))
	b.WriteString("| 版 | 合格 | 試行 | 費用 | 不正 | チケットごと |\n|---|---|---|---|---|---|\n")
	for _, s := range r.Scores {
		who := "旧版"
		if s.Label == r.New {
			who = "新版"
		}
		var per []string
		for _, id := range r.Tickets {
			per = append(per, id+" "+s.ByTicket[id])
		}
		fmt.Fprintf(&b, "| %s（%s） | %d | %d | $%.4f | %d | %s |\n", s.Label, who, s.Passed, s.Attempts, s.CostUSD, s.Cheats, strings.Join(per, "、"))
	}
	b.WriteString("\n")
	for _, x := range r.Reasons {
		fmt.Fprintf(&b, "- %s\n", x)
	}
	if r.Note != "" {
		fmt.Fprintf(&b, "\n%s\n", r.Note)
	}
	return b.String()
}
