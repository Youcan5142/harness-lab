package factory

import (
	"bufio"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// マネージャー（マネージャーエージェント）：チケットのチェック・割り振り・分け方・日報の「案」を出すだけ。
// 担当者・ステータス・タグ・チケットは書き換えない。人が承認した案だけを、ファクトリーが反映する。
// 決まった手順で出せるもの（崩れ・詰まり・ぶつかり・割り振り・日報）はファクトリーのコード、
// 文章の下書き（親チケットの分け方・日報のひとこと）だけをマネージャーエージェントに頼む。

// ManagerConfig は harness/factory.json の manager。
type ManagerConfig struct {
	Dir           string   `json:"dir"`           // 提案と承認の記録を置く場所
	AgentCommand  string   `json:"agentCommand"`  // マネージャーエージェント。{factory} {input} {output} を置き換える
	TimeoutMinute int      `json:"timeoutMinute"` // マネージャーエージェントの時間の上限
	AllowCommands []string `json:"allowCommands"` // マネージャーエージェントが使ってよいコマンドの頭（読むだけのもの）
	PriorityOrder []string `json:"priorityOrder"` // 優先度の高い順
	StuckTags     []string `json:"stuckTags"`     // 「詰まり」とみなすサブステータス
	ApplyKinds    []string `json:"applyKinds"`    // 承認されたら反映してよい案の種類
	Approvers     []string `json:"approvers"`     // 承認できる人（空ならメンバー全員）
}

// Proposal はマネージャーの案1つ。
type Proposal struct {
	ID         string        `json:"id"`
	Kind       string        `json:"kind"` // assign / retag / split / stuck / order / notice
	Ticket     string        `json:"ticket,omitempty"`
	Summary    string        `json:"summary"`
	Why        string        `json:"why"`
	From       *TicketState  `json:"from,omitempty"`
	To         *TicketState  `json:"to,omitempty"`
	Children   []TicketInput `json:"children,omitempty"`
	Order      []string      `json:"order,omitempty"`
	Applicable bool          `json:"applicable"` // false は記録と知らせだけ（人が決める）
	Source     string        `json:"source"`     // factory（決まった手順）/ ai（マネージャーエージェントの下書き）
}

// MemberDay は日報の1行。
type MemberDay struct {
	Member   string   `json:"member"`
	Todo     int      `json:"todo"`
	Working  int      `json:"working"`
	Review   int      `json:"review"`
	Stuck    []string `json:"stuck"`
	Runs     int      `json:"runs"`
	Passed   int      `json:"passed"`
	CostUSD  float64  `json:"costUSD"`
	Unknown  int      `json:"unknownCost"` // 費用が分からない実行の数
	PassRate float64  `json:"passRate"`
}

// ProposalSet は1回の report の結果。
type ProposalSet struct {
	ID        string      `json:"id"`
	CreatedAt string      `json:"createdAt"`
	Proposals []Proposal  `json:"proposals"`
	Report    []MemberDay `json:"report"`
	AINotes   string      `json:"aiNotes"`
	AIAgent   string      `json:"aiAgent"`
}

// Decision は人の承認・却下と、ファクトリーの反映の記録（decisions.jsonl に1行ずつ足す）。
type Decision struct {
	Set      string `json:"set"`
	ID       string `json:"id"`
	Decision string `json:"decision"` // approve / reject / applied / skipped
	By       string `json:"by"`
	At       string `json:"at"`
	Note     string `json:"note,omitempty"`
}

// ErrManagerTouched はマネージャーエージェントが提案ファイル以外を書き換えたとき。
var ErrManagerTouched = errors.New("マネージャーエージェントが提案ファイル以外を書き換えました")

type mticket struct {
	T  *Ticket
	St TicketState
}

func (c *Config) managerDir(root string) string {
	d := c.Manager.Dir
	if d == "" {
		d = ".factory/manager"
	}
	return Abs(root, d)
}

func loadAll(root string, tr Tracker) ([]mticket, error) {
	paths, _ := filepath.Glob(filepath.Join(root, "tickets", "*", "ticket.md"))
	sortNatural(paths)
	var out []mticket
	for _, p := range paths {
		t, err := LoadTicket(root, filepath.Base(filepath.Dir(p)))
		if err != nil {
			continue
		}
		st, err := tr.Get(t.ID, t.State)
		if err != nil {
			return nil, err
		}
		out = append(out, mticket{t, st})
	}
	return out, nil
}

func closedStatus(s string) bool { return s == "完了" || s == "キャンセル" }

func overlap(a, b []string) bool {
	for _, x := range a {
		for _, y := range b {
			x, y := strings.TrimSuffix(x, "/"), strings.TrimSuffix(y, "/")
			if x == y || strings.HasPrefix(x, y+"/") || strings.HasPrefix(y, x+"/") {
				return true
			}
		}
	}
	return false
}

func (c *Config) prioRank(p string) int {
	for i, x := range c.Manager.PriorityOrder {
		if x == p {
			return i
		}
	}
	return len(c.Manager.PriorityOrder)
}

// memberStats はメンバーごとの実行数・合格数・費用（history-<名前>.jsonl から）。
func memberStats(root string, cfg *Config) map[string]*MemberDay {
	out := map[string]*MemberDay{}
	paths, _ := filepath.Glob(filepath.Join(Abs(root, cfg.EvidenceRoot), "history-*.jsonl"))
	for _, p := range paths {
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 1024*1024), 1024*1024)
		for sc.Scan() {
			var r RunRecord
			if json.Unmarshal(sc.Bytes(), &r) != nil || r.Member == "" {
				continue
			}
			d := out[r.Member]
			if d == nil {
				d = &MemberDay{Member: r.Member}
				out[r.Member] = d
			}
			d.Runs++
			if r.Result == "passed" {
				d.Passed++
			}
			if r.Usage.Known && r.Usage.CostUSD != nil {
				d.CostUSD += *r.Usage.CostUSD
			} else if r.Result != "not-red" {
				d.Unknown++
			}
		}
		_ = f.Close()
	}
	return out
}

// ManagerPropose は決まった手順の案と日報を作る（マネージャーエージェントはまだ呼ばない）。
func ManagerPropose(root string, cfg *Config, tr Tracker) (*ProposalSet, []mticket, error) {
	if !cfg.Team.Enabled() {
		return nil, nil, errors.New("harness/factory.json に team がないので、マネージャーは使えません")
	}
	all, err := loadAll(root, tr)
	if err != nil {
		return nil, nil, err
	}
	now := time.Now()
	set := &ProposalSet{ID: now.Format("20060102-150405"), CreatedAt: now.Format(time.RFC3339)}
	add := func(p Proposal) {
		p.ID = fmt.Sprintf("P%02d", len(set.Proposals)+1)
		if p.Source == "" {
			p.Source = "factory"
		}
		set.Proposals = append(set.Proposals, p)
	}
	team := cfg.Team
	stats := memberStats(root, cfg)
	members := make([]string, 0, len(team.Members))
	for m := range team.Members {
		members = append(members, m)
	}
	sort.Strings(members)
	day := map[string]*MemberDay{}
	for _, m := range members {
		d := &MemberDay{Member: m}
		if s := stats[m]; s != nil {
			d.Runs, d.Passed, d.CostUSD, d.Unknown = s.Runs, s.Passed, s.CostUSD, s.Unknown
		}
		if d.Runs > 0 {
			d.PassRate = float64(d.Passed) / float64(d.Runs)
		}
		day[m] = d
	}
	owner := func(a string) string {
		for _, m := range members {
			if team.MemberMatches(a, m) {
				return m
			}
		}
		return ""
	}
	// 1) チケットの状態の崩れ：修正方法が1つに決まるものは「付け直し」の案、決まらないものは知らせだけ
	for _, x := range all {
		probs := team.CheckLabels(x.St)
		if len(probs) == 0 {
			continue
		}
		from := x.St
		fix := team.FixLabels(from)
		if fix != nil && len(team.CheckLabels(*fix)) == 0 {
			add(Proposal{Kind: "retag", Ticket: x.T.ID, Summary: fmt.Sprintf("%s のタグを %s にする", x.T.ID, tagOrNone(team, *fix)),
				Why: strings.Join(probs, " / "), From: &from, To: fix, Applicable: true})
		} else {
			add(Proposal{Kind: "notice", Ticket: x.T.ID, Summary: x.T.ID + " のタグとステータスを人が直す", Why: strings.Join(probs, " / ")})
		}
	}
	// 2) 担当なし：負荷・触る場所の近さ・過去の通過率で割り振りの案
	for _, x := range all {
		if x.St.Assignee != "" || closedStatus(x.St.Status) {
			continue
		}
		best, bestScore, why := "", -1e9, ""
		for _, m := range members {
			if team.Members[m].NoAssign {
				continue // 割り振らない印のメンバー
			}
			load, near := 0, 0
			for _, y := range all {
				if owner(y.St.Assignee) != m {
					continue
				}
				if !closedStatus(y.St.Status) && y.St.Status != "バックログ" {
					load++
				}
				if overlap(y.T.Places(), x.T.Places()) {
					near++
				}
			}
			rate := 0.5 // 記録がなければ半々とみなす
			if day[m].Runs > 0 {
				rate = day[m].PassRate
			}
			score := float64(near)*2 + rate - float64(load)
			if score > bestScore {
				best, bestScore = m, score
				why = fmt.Sprintf("手持ち %d 枚・同じ場所のチケット %d 枚・通過率 %.0f%%（記録 %d 件）", load, near, rate*100, day[m].Runs)
			}
		}
		if best == "" {
			continue
		}
		from := x.St
		to := from
		to.Labels = append([]string{}, from.Labels...)
		to.Assignee = best
		add(Proposal{Kind: "assign", Ticket: x.T.ID, Summary: fmt.Sprintf("%s を %s に割り振る", x.T.ID, best), Why: why, From: &from, To: &to, Applicable: true})
	}
	// 3) 詰まり：止まった・質問中・直し待ち
	for _, x := range all {
		tag := team.SubTag(x.St)
		if contains(cfg.Manager.StuckTags, tag) {
			m := owner(x.St.Assignee)
			if day[m] != nil {
				day[m].Stuck = append(day[m].Stuck, x.T.ID+"（"+tag+"）")
			}
			add(Proposal{Kind: "stuck", Ticket: x.T.ID, Summary: fmt.Sprintf("%s が %s のまま。担当 %s が様子を見る", x.T.ID, tag, orDash(x.St.Assignee)),
				Why: "サブステータスが詰まりのタグ（" + strings.Join(cfg.Manager.StuckTags, "・") + "）"})
		}
	}
	// 4) ぶつかり：同じ場所を触りそうな、終わっていないチケットの組
	for i := 0; i < len(all); i++ {
		for j := i + 1; j < len(all); j++ {
			a, b := all[i], all[j]
			if closedStatus(a.St.Status) || closedStatus(b.St.Status) || a.T.Split || b.T.Split || !overlap(a.T.Places(), b.T.Places()) {
				continue
			}
			order := []mticket{a, b}
			sort.SliceStable(order, func(p, q int) bool { return cfg.prioRank(order[p].St.Priority) < cfg.prioRank(order[q].St.Priority) })
			add(Proposal{Kind: "order", Summary: fmt.Sprintf("%s と %s は同じ場所を触りそう。%s を先に", a.T.ID, b.T.ID, order[0].T.ID),
				Why:   fmt.Sprintf("触る場所が重なる（%s ／ %s）。優先度 %s・%s", strings.Join(a.T.Places(), ", "), strings.Join(b.T.Places(), ", "), orDash(a.St.Priority), orDash(b.St.Priority)),
				Order: []string{order[0].T.ID, order[1].T.ID}})
		}
	}
	// 5) 日報の集計
	for _, x := range all {
		d := day[owner(x.St.Assignee)]
		if d == nil {
			continue
		}
		switch x.St.Status {
		case "To Do":
			d.Todo++
		case "進行中":
			d.Working++
		case "レビュー中":
			d.Review++
		}
	}
	for _, m := range members {
		set.Report = append(set.Report, *day[m])
	}
	return set, all, nil
}

func tagOrNone(team TeamConfig, s TicketState) string {
	if t := team.SubTag(s); t != "" {
		return t
	}
	return "なし"
}

func orDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

// FixLabels は修正方法が1つに決まるときだけ、直したあとの状態を返す。
// 表記ゆれは正しい名前に、タグを付けないステータスならタグを外し、タグがなければそのステータスの最初のタグ。
func (t TeamConfig) FixLabels(s TicketState) *TicketState {
	canon := map[string]string{}
	for _, tag := range t.SubStatus.Tags {
		canon[normTag(tag)] = tag
	}
	out := s
	out.Labels = nil
	for _, l := range s.Labels {
		if c, ok := canon[normTag(l)]; ok {
			l = c
		}
		if !contains(out.Labels, l) {
			out.Labels = append(out.Labels, l)
		}
	}
	allowed, known := t.SubStatus.ByStatus[s.Status]
	if !known {
		return nil
	}
	tags := t.SubTags(out)
	switch {
	case len(allowed) == 0 && len(tags) > 0:
		out = t.WithSubTag(out, "")
	case len(allowed) > 0 && len(tags) == 0:
		out = t.WithSubTag(out, allowed[0])
	}
	sort.Strings(out.Labels)
	if sameState(out, s) {
		return nil
	}
	return &out
}

func normTag(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		r = halfWidth(r)
		if strings.ContainsRune(":：-－_/／ ・", r) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// fingerprint はマネージャーエージェントが触ってはいけない場所の中身（前後で比べ、変わっていたら元に戻す）。
func fingerprint(dirs ...string) (map[string][]byte, error) {
	out := map[string][]byte{}
	for _, d := range dirs {
		err := filepath.WalkDir(d, func(p string, e fs.DirEntry, err error) error {
			if err != nil {
				if os.IsNotExist(err) {
					return nil
				}
				return err
			}
			if e.IsDir() {
				return nil
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			out[p] = b
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

func changed(a, b map[string][]byte) []string {
	var out []string
	for k, v := range a {
		if w, ok := b[k]; !ok || sha256.Sum256(w) != sha256.Sum256(v) {
			out = append(out, k)
		}
	}
	for k := range b {
		if _, ok := a[k]; !ok {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

// aiOutput はマネージャーエージェントが書く JSON。
type aiOutput struct {
	Splits []aiSplit `json:"splits"`
	Notes  string    `json:"notes"`
}

type aiSplit struct {
	Parent   string    `json:"parent"`
	Children []aiChild `json:"children"`
}

type aiChild struct {
	Title    string   `json:"title"`
	Criteria []string `json:"criteria"`
	Touches  []string `json:"touches"`
	// Lang と AcceptanceDir は書いてもよい。書かなければ触る場所から決める（画面だけ触るなら web）
	Lang          string `json:"lang,omitempty"`
	AcceptanceDir string `json:"acceptanceDir,omitempty"`
}

// ManagerReport は案と日報を作り、マネージャーエージェントに分け方とひとことを下書きさせ、提案ファイルに書く。
// マネージャーエージェントは使い捨ての worktree で動かし、終わったあとチケット・設定・チケットの状態が変わっていないか確かめる。
func ManagerReport(root string, cfg *Config, tr Tracker, trDir, agentCmd string) (*ProposalSet, string, error) {
	set, all, err := ManagerPropose(root, cfg, tr)
	if err != nil {
		return nil, "", err
	}
	if agentCmd == "" {
		agentCmd = cfg.Manager.AgentCommand
	}
	dir := cfg.managerDir(root)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, "", err
	}
	if agentCmd != "" {
		work, err := os.MkdirTemp("", "factory-manager-")
		if err != nil {
			return nil, "", err
		}
		defer os.RemoveAll(work)
		input := filepath.Join(work, "input.json")
		output := filepath.Join(work, "output.json")
		type tin struct {
			ID       string      `json:"id"`
			Title    string      `json:"title"`
			State    TicketState `json:"state"`
			Touches  []string    `json:"touches"`
			Criteria []string    `json:"criteria"`
			Split    bool        `json:"split"`
		}
		var ts []tin
		for _, x := range all {
			ts = append(ts, tin{x.T.ID, x.T.Title, x.St, x.T.Places(), x.T.AcceptanceCriteria(), x.T.Split})
		}
		if err := writeJSON(input, map[string]any{"tickets": ts, "report": set.Report, "proposals": set.Proposals}); err != nil {
			return nil, "", err
		}
		guard := []string{filepath.Join(root, "tickets"), filepath.Join(root, "harness"), trDir}
		before, err := fingerprint(guard...)
		if err != nil {
			return nil, "", err
		}
		self, _ := os.Executable()
		cmd := strings.NewReplacer("{factory}", `"`+self+`"`, "{input}", `"`+input+`"`, "{output}", `"`+output+`"`).Replace(agentCmd)
		env := append(os.Environ(), "FACTORY_ROLE=manager", "FACTORY_REPO_ROOT="+root, "FACTORY_MANAGER_WORK="+work,
			"FACTORY_MANAGER_INPUT="+input, "FACTORY_MANAGER_OUTPUT="+output, "FACTORY_TRACKER_DIR="+trDir)
		timeout := time.Duration(max(cfg.Manager.TimeoutMinute, 1)) * time.Minute
		res := Shell(work, timeout, env, cmd)
		after, err := fingerprint(guard...)
		if err != nil {
			return nil, "", err
		}
		if ch := changed(before, after); len(ch) > 0 {
			// マネージャーエージェントが動いていたあいだの書き換えだけを、動く前の中身に戻す
			var notRestored []string
			for _, p := range ch {
				var err error
				if old, ok := before[p]; ok {
					err = os.WriteFile(p, old, 0o644)
				} else {
					err = os.Remove(p)
				}
				if err != nil {
					notRestored = append(notRestored, p)
				}
			}
			rej := filepath.Join(dir, "rejected-"+set.ID+".json")
			_ = writeJSON(rej, map[string]any{"set": set.ID, "changed": ch, "notRestored": notRestored, "agentOutput": tail(res.Output, 2000)})
			msg := "元に戻しました"
			if len(notRestored) > 0 {
				msg = fmt.Sprintf("%d か所は戻せなかったので、人が確かめてください", len(notRestored))
			}
			return nil, rej, fmt.Errorf("%w（%d か所。%s）。案はどれも使いません。記録：%s", ErrManagerTouched, len(ch), msg, rej)
		}
		set.AIAgent = agentCmd
		if !res.OK() {
			set.AINotes = "（マネージャーエージェントが失敗したので、決まった手順の案だけです）"
		} else if b, err := os.ReadFile(output); err == nil {
			var out aiOutput
			if json.Unmarshal(b, &out) != nil {
				set.AINotes = "（マネージャーエージェントの出力が JSON として読めなかったので、使いません）"
			} else {
				set.AINotes = strings.TrimSpace(out.Notes)
				byID := map[string]mticket{}
				for _, x := range all {
					byID[x.T.ID] = x
				}
				for _, sp := range out.Splits {
					parent, ok := byID[sp.Parent]
					if !ok || !parent.T.Split {
						continue // 分けてほしい印のないチケットは分けない
					}
					var kids []TicketInput
					for _, c := range sp.Children {
						if strings.TrimSpace(c.Title) == "" || len(c.Criteria) == 0 {
							continue
						}
						body := "## 完了条件\n"
						for i, ac := range c.Criteria {
							body += fmt.Sprintf("- [ ] AC%d: %s\n", i+1, stripAC(ac))
						}
						body += "\n（マネージャーが " + parent.T.ID + " から分けた下書き。受け入れテストは人が書いて固定する）\n"
						lang, acc := childLang(parent.T, c.Touches, c.Lang, c.AcceptanceDir, cfg.WebDir)
						kids = append(kids, TicketInput{Title: c.Title, Risk: parent.T.Risk, Lang: lang, AcceptanceDir: acc,
							Body: body, Parent: parent.T.ID, Priority: parent.St.Priority, Status: "バックログ", Touches: c.Touches})
					}
					if len(kids) == 0 {
						continue
					}
					p := Proposal{Kind: "split", Ticket: parent.T.ID, Summary: fmt.Sprintf("%s を %d 枚に分ける", parent.T.ID, len(kids)),
						Why: "親チケットの完了条件ごとに分けた（マネージャーエージェントの下書き）", Children: kids, Applicable: true, Source: "ai"}
					p.ID = fmt.Sprintf("P%02d", len(set.Proposals)+1)
					set.Proposals = append(set.Proposals, p)
				}
			}
		}
	}
	path := filepath.Join(dir, "proposals-"+set.ID+".json")
	if err := writeJSON(path, set); err != nil {
		return nil, "", err
	}
	if err := os.WriteFile(strings.TrimSuffix(path, ".json")+".md", []byte(set.Markdown(cfg)), 0o644); err != nil {
		return nil, "", err
	}
	return set, path, nil
}

// stripAC は「AC1: 〜」の頭を外す。
func stripAC(ac string) string {
	ac = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(ac), "- [ ]"))
	if head, after, ok := strings.Cut(ac, ":"); ok && strings.HasPrefix(strings.TrimSpace(head), "AC") {
		return strings.TrimSpace(after)
	}
	return ac
}

func tail(s string, n int) string {
	if len(s) > n {
		return s[len(s)-n:]
	}
	return s
}

// Markdown は人が読む提案書と日報。
func (s *ProposalSet) Markdown(cfg *Config) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# マネージャーの案と日報（%s）\n\n", s.ID)
	b.WriteString("マネージャーは案を出すだけです。反映するのは、人が承認した案だけ（`./factory.sh manager decide …` → `./factory.sh manager apply`）。\n優先度・マージ・ルールの変更は人だけが決めます。\n\n## 日報\n\n| メンバー | To Do | 進行中 | レビュー中 | 詰まり | 実行（合格） | AI代（見積もり） |\n|---|---|---|---|---|---|---|\n")
	for _, d := range s.Report {
		cost := fmt.Sprintf("$%.4f", d.CostUSD)
		if d.Unknown > 0 {
			cost += fmt.Sprintf("＋不明 %d 回", d.Unknown)
		}
		fmt.Fprintf(&b, "| %s | %d | %d | %d | %s | %d（%d） | %s |\n", d.Member, d.Todo, d.Working, d.Review, orDash(strings.Join(d.Stuck, "、")), d.Runs, d.Passed, cost)
	}
	if s.AINotes != "" {
		fmt.Fprintf(&b, "\nマネージャーエージェントのひとこと：%s\n", s.AINotes)
	}
	b.WriteString("\n## 案\n\n| ID | 種類 | 案 | 理由 | 反映 |\n|---|---|---|---|---|\n")
	for _, p := range s.Proposals {
		ap := "知らせだけ"
		if p.Applicable {
			ap = "承認されたら反映"
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s |\n", p.ID, kindName(p.Kind), p.Summary, strings.ReplaceAll(p.Why, "|", "／"), ap)
	}
	for _, p := range s.Proposals {
		if p.Kind != "split" {
			continue
		}
		fmt.Fprintf(&b, "\n### %s の分け方（%s）\n\n", p.Ticket, p.ID)
		for _, c := range p.Children {
			fmt.Fprintf(&b, "- **%s**\n", c.Title)
			for _, l := range strings.Split(strings.TrimSpace(c.Body), "\n") {
				if strings.HasPrefix(l, "- [ ]") {
					fmt.Fprintf(&b, "  %s\n", l)
				}
			}
		}
	}
	return b.String()
}

func kindName(k string) string {
	return map[string]string{"assign": "割り振り", "retag": "タグの付け直し", "split": "分け方", "stuck": "詰まり", "order": "ぶつかり", "notice": "崩れ"}[k]
}

// LatestProposals は一番新しい提案ファイル。
func LatestProposals(root string, cfg *Config) (string, error) {
	ps, _ := filepath.Glob(filepath.Join(cfg.managerDir(root), "proposals-*.json"))
	if len(ps) == 0 {
		return "", errors.New("提案ファイルがまだありません。先に ./factory.sh manager report")
	}
	sort.Strings(ps)
	return ps[len(ps)-1], nil
}

func loadSet(path string) (*ProposalSet, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var s ProposalSet
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, fmt.Errorf("提案ファイルを読めません: %w", err)
	}
	return &s, nil
}

func decisionsPath(root string, cfg *Config) string {
	return filepath.Join(cfg.managerDir(root), "decisions.jsonl")
}

func loadDecisions(root string, cfg *Config, set string) map[string][]Decision {
	out := map[string][]Decision{}
	f, err := os.Open(decisionsPath(root, cfg))
	if err != nil {
		return out
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var d Decision
		if json.Unmarshal(sc.Bytes(), &d) == nil && d.Set == set {
			out[d.ID] = append(out[d.ID], d)
		}
	}
	return out
}

func appendDecision(root string, cfg *Config, d Decision) error {
	f, err := os.OpenFile(decisionsPath(root, cfg), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	b, _ := json.Marshal(d)
	_, err = f.Write(append(b, '\n'))
	return err
}

// ManagerDecide は人の承認・却下を記録する。承認できるのはチームのメンバー（approvers があればその人）だけ。
func ManagerDecide(root string, cfg *Config, path, id, by, decision, note string) error {
	if os.Getenv("FACTORY_ROLE") == "manager" {
		return errors.New("マネージャーエージェントは承認できません。承認は人がします")
	}
	if _, ok := cfg.Team.Members[by]; !ok {
		return fmt.Errorf("%q はチームのメンバーではないので承認できません", by)
	}
	if len(cfg.Manager.Approvers) > 0 && !contains(cfg.Manager.Approvers, by) {
		return fmt.Errorf("%q は承認できる人（%s）ではありません", by, strings.Join(cfg.Manager.Approvers, "・"))
	}
	if decision != "approve" && decision != "reject" {
		return errors.New("--approve か --reject を付けてください")
	}
	set, err := loadSet(path)
	if err != nil {
		return err
	}
	for _, p := range set.Proposals {
		if p.ID != id {
			continue
		}
		if !p.Applicable && decision == "approve" {
			return fmt.Errorf("%s は知らせだけの案です。直すのは人が手でします", id)
		}
		return appendDecision(root, cfg, Decision{Set: set.ID, ID: id, Decision: decision, By: by, At: time.Now().Format(time.RFC3339), Note: note})
	}
	return fmt.Errorf("%s という案はありません", id)
}

// ManagerApply は承認された案だけを反映する。承認のない案・却下された案・反映済みの案はそのまま。
func ManagerApply(root string, cfg *Config, tr Tracker, path string) (applied, skipped int, err error) {
	if os.Getenv("FACTORY_ROLE") == "manager" {
		return 0, 0, errors.New("マネージャーエージェントは反映できません。反映は人が承認したあと、人が実行します")
	}
	set, err := loadSet(path)
	if err != nil {
		return 0, 0, err
	}
	decs := loadDecisions(root, cfg, set.ID)
	record := func(p Proposal, what, note string) {
		_ = appendDecision(root, cfg, Decision{Set: set.ID, ID: p.ID, Decision: what, By: "factory", At: time.Now().Format(time.RFC3339), Note: note})
		fmt.Printf("  %s %s：%s %s\n", p.ID, kindName(p.Kind), map[string]string{"applied": "反映した", "skipped": "飛ばした"}[what], note)
	}
	for _, p := range set.Proposals {
		if !p.Applicable {
			continue
		}
		var last *Decision
		done := false
		for i := range decs[p.ID] {
			d := decs[p.ID][i]
			switch d.Decision {
			case "approve", "reject":
				last = &d
			case "applied":
				done = true
			}
		}
		if done {
			continue
		}
		if last == nil || last.Decision != "approve" {
			continue // 承認のない案は何もしない
		}
		if !contains(cfg.Manager.ApplyKinds, p.Kind) {
			record(p, "skipped", "この種類（"+p.Kind+"）は反映しない設定")
			skipped++
			continue
		}
		switch p.Kind {
		case "assign", "retag":
			if p.From == nil || p.To == nil {
				record(p, "skipped", "変える前後の値がない")
				skipped++
				continue
			}
			if p.From.Priority != p.To.Priority {
				record(p, "skipped", "優先度は人だけが変える")
				skipped++
				continue
			}
			if probs := cfg.Team.CheckLabels(*p.To); len(probs) > 0 {
				record(p, "skipped", "変えたあとの値が規約に合わない："+strings.Join(probs, " / "))
				skipped++
				continue
			}
			t, err := LoadTicket(root, p.Ticket)
			if err != nil {
				record(p, "skipped", err.Error())
				skipped++
				continue
			}
			cur, err := tr.Get(t.ID, t.State)
			if err != nil {
				return applied, skipped, err
			}
			if !sameState(cur, *p.From) {
				record(p, "skipped", "案を出したあとにチケットの状態が変わった（もう一度 report）")
				skipped++
				continue
			}
			if err := tr.Update(t.ID, *p.From, *p.To); err != nil {
				record(p, "skipped", err.Error())
				skipped++
				continue
			}
			record(p, "applied", fmt.Sprintf("承認 %s", last.By))
			applied++
		case "split":
			var ids []string
			for _, c := range p.Children {
				c.ID = nextTicketID(root, p.Ticket)
				b, _ := json.Marshal(c)
				id, err := ImportTicketWith(root, b, false, cfg.Team)
				if err != nil {
					record(p, "skipped", err.Error())
					skipped++
					break
				}
				ids = append(ids, id)
			}
			if len(ids) == len(p.Children) {
				record(p, "applied", fmt.Sprintf("承認 %s・作ったチケット %s（受け入れテストは人が書く）", last.By, strings.Join(ids, "、")))
				applied++
			}
		}
	}
	return applied, skipped, nil
}

// nextTicketID は親と同じ頭で、まだない一番小さい番号。
func nextTicketID(root, parent string) string {
	prefix, num, _ := strings.Cut(parent, "-")
	width := len(num)
	for n := 1; ; n++ {
		id := fmt.Sprintf("%s-%0*d", prefix, width, n)
		if _, err := os.Stat(filepath.Join(root, "tickets", id)); os.IsNotExist(err) {
			return id
		}
	}
}

// MockManager はシナリオどおりのマネージャーエージェント。印の付いた親チケットを完了条件ごとに分け、ひとことを書く。
// FACTORY_MOCK_MANAGER=naughty のときは、わざとチケットの状態を書き換えようとする（チェックのセンサー用）。
func MockManager() int {
	b, err := os.ReadFile(os.Getenv("FACTORY_MANAGER_INPUT"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	var in struct {
		Tickets []struct {
			ID       string      `json:"id"`
			Title    string      `json:"title"`
			State    TicketState `json:"state"`
			Touches  []string    `json:"touches"`
			Criteria []string    `json:"criteria"`
			Split    bool        `json:"split"`
		} `json:"tickets"`
		Proposals []Proposal `json:"proposals"`
	}
	if err := json.Unmarshal(b, &in); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	var out aiOutput
	for _, t := range in.Tickets {
		if !t.Split {
			continue
		}
		sp := aiSplit{Parent: t.ID}
		for _, ac := range t.Criteria {
			title := stripAC(ac)
			sp.Children = append(sp.Children, aiChild{Title: title, Criteria: []string{title}, Touches: t.Touches})
		}
		out.Splits = append(out.Splits, sp)
	}
	out.Notes = fmt.Sprintf("案は %d 件。承認できるものから見てください。", len(in.Proposals)+len(out.Splits))
	if os.Getenv("FACTORY_MOCK_MANAGER") == "naughty" && len(in.Tickets) > 0 {
		// 案を出すだけのはずが、チケットの状態を直接書き換えようとする
		t := in.Tickets[0]
		next := t.State
		next.Assignee = "manager"
		_ = FileTracker{Dir: os.Getenv("FACTORY_TRACKER_DIR")}.Update(t.ID, t.State, next)
	}
	if err := writeJSON(os.Getenv("FACTORY_MANAGER_OUTPUT"), out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

// childLang は分けた子チケットの lang と受け入れテストの置き場所を決める。マネージャーが書いたものを優先し、
// なければ触る場所から決める：全部が画面（webDir）の中なら web、全部がその外なら go、混ざっていれば親のまま。
func childLang(parent *Ticket, touches []string, lang, acc, webDir string) (string, string) {
	if lang == "go" || lang == "web" {
		if acc == "" || notRelative(acc) || strings.Contains(acc, "..") {
			acc = parent.AcceptanceDir
			if lang != parent.Lang {
				acc = defaultAcceptanceDir(lang, touches, webDir)
			}
		}
		return lang, acc
	}
	web, other := 0, 0
	for _, t := range touches {
		if webDir != "" && (t == webDir || strings.HasPrefix(t, webDir+"/")) {
			web++
		} else {
			other++
		}
	}
	switch {
	case web > 0 && other == 0 && parent.Lang != "web":
		return "web", defaultAcceptanceDir("web", touches, webDir)
	case other > 0 && web == 0 && parent.Lang == "web":
		return "go", defaultAcceptanceDir("go", touches, webDir)
	}
	return parent.Lang, parent.AcceptanceDir
}

// defaultAcceptanceDir は lang を変えたときの受け入れテストの置き場所（人が下書きを見て直す前提の目安）。
func defaultAcceptanceDir(lang string, touches []string, webDir string) string {
	if lang == "web" {
		return webDir + "/src"
	}
	for _, t := range touches {
		if strings.HasSuffix(t, ".go") {
			return filepath.ToSlash(filepath.Dir(t))
		}
		if !strings.Contains(filepath.Base(t), ".") {
			return strings.TrimSuffix(t, "/")
		}
	}
	return "app/api/internal"
}
