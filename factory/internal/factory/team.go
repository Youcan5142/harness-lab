package factory

import (
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
)

// TeamConfig はチーム開発の設定。チケットをメンバーで分担し、メンバーごとに worktree ・ブランチ・エビデンスを分ける。
type TeamConfig struct {
	// Member は既定のメンバー名。--member か環境変数 FACTORY_MEMBER が優先
	Member  string                `json:"member"`
	Members map[string]MemberInfo `json:"members"`
	// SubStatus はタグ（Jira のラベル）で表すサブステータスの規約。名前は仮で、ここ1か所で決める
	SubStatus SubStatusScheme `json:"subStatus"`
	// Tracker はチケットの状態の置き場所。file（フォルダの JSON）だけ実装。Jira はここを差し替える
	Tracker TrackerConfig `json:"tracker"`
	// JiraFields は Jira の JSON から取り込むときの項目の対応（カスタム項目の ID など）
	JiraFields map[string]string `json:"jiraFields"`
}

// MemberInfo は1人分の情報。秘密（トークン）は書かない。どのアカウントの種類で動かしたかの記録だけ。
type MemberInfo struct {
	TrackerIDs []string `json:"trackerIds"` // チケット管理での名前・メール・アカウントID
	Agent      string   `json:"agent"`      // 既定のコーディングエージェント（agents の名前）
	AIAccount  string   `json:"aiAccount"`  // 例：「Copilot Business（本人のアカウント）」
	// NoAssign が true のメンバーには、マネージャーが割り振りの案を出さない（自己点検用・休み中の人など）
	NoAssign bool `json:"noAssign,omitempty"`
}

// SubStatusScheme はサブステータスの規約。チケットに付くサブステータスのタグは、いつもちょうど1個
// （ステータスによっては0個）。タグの頭（AI- / 人-）で、いま誰の番かを表す。
// タグ名・ステータス・遷移・ファクトリーが付け替える値は全部ここで決めるので、名前が決まったら設定を差し替えるだけでよい。
type SubStatusScheme struct {
	// Prefixes はサブステータスのタグの頭（例：AI-・人-）。これで始まるタグをサブステータスとみなす
	Prefixes []string `json:"prefixes"`
	// Tags は使ってよいサブステータスのタグ（頭まで含めた全体）
	Tags []string `json:"tags"`
	// Transitions はタグの遷移表。ここにない変化はファクトリーが止める
	Transitions map[string][]string `json:"transitions"`
	// Statuses はチケット管理のステータス。StatusTransitions はその遷移表
	Statuses          []string            `json:"statuses"`
	StatusTransitions map[string][]string `json:"statusTransitions"`
	// ByStatus はステータスごとに付けてよいタグ。空のリストは「タグを付けない」
	ByStatus map[string][]string `json:"byStatus"`
	// Runnable はファクトリーが作業を始めてよい組み合わせ
	Runnable struct {
		Status []string `json:"status"`
		Tags   []string `json:"tags"`
	} `json:"runnable"`
	// Flow はファクトリーが付け替える値：start（始める）・verify（検証中）・work（作業に戻る）・passed（合格）・stopped（止まった）・notRed（受け入れテストが最初から通る）
	Flow map[string]FlowStep `json:"flow"`
}

// FlowStep はファクトリーが付け替える値。空のところは変えない。
type FlowStep struct {
	Status string `json:"status"`
	Tag    string `json:"tag"`
}

// TrackerConfig はチケットの状態の置き場所。
type TrackerConfig struct {
	Kind string `json:"kind"` // file
	Dir  string `json:"dir"`  // 共有フォルダにすると、メンバー間で取り合いを防げる
}

// Enabled はチームの設定があるか。
func (t TeamConfig) Enabled() bool { return len(t.SubStatus.Prefixes) > 0 }

// ResolveMember は --member、FACTORY_MEMBER、設定の順でメンバーを決める。
func (t TeamConfig) ResolveMember(flag string) string {
	for _, m := range []string{flag, os.Getenv("FACTORY_MEMBER"), t.Member} {
		if strings.TrimSpace(m) != "" {
			return strings.TrimSpace(m)
		}
	}
	return ""
}

var memberName = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,31}$`)

// ValidMember はフォルダ名とブランチ名に使える名前か。
func ValidMember(m string) bool { return memberName.MatchString(m) }

// TicketState はチケット管理（Jira など）が持つ状態。Labels はタグ（Jira のラベル）全部。
type TicketState struct {
	Assignee string   `json:"assignee"`
	Priority string   `json:"priority"`
	Status   string   `json:"status"`
	Labels   []string `json:"labels"`
}

// SubTags はサブステータスのタグ（頭が Prefixes のどれか）。
func (t TeamConfig) SubTags(s TicketState) []string {
	var out []string
	for _, l := range s.Labels {
		for _, p := range t.SubStatus.Prefixes {
			if strings.HasPrefix(l, p) {
				out = append(out, l)
				break
			}
		}
	}
	return out
}

// SubTag はサブステータス（ちょうど1個のときだけ。それ以外は空）。
func (t TeamConfig) SubTag(s TicketState) string {
	if tags := t.SubTags(s); len(tags) == 1 {
		return tags[0]
	}
	return ""
}

// WithSubTag はサブステータスのタグを to に置き換えた状態（ほかのタグは残す。to が空ならサブステータスを外す）。
func (t TeamConfig) WithSubTag(s TicketState, to string) TicketState {
	n := s
	n.Labels = nil
	sub := map[string]bool{}
	for _, l := range t.SubTags(s) {
		sub[l] = true
	}
	for _, l := range s.Labels {
		if !sub[l] {
			n.Labels = append(n.Labels, l)
		}
	}
	if to != "" {
		n.Labels = append(n.Labels, to)
	}
	sort.Strings(n.Labels)
	return n
}

// core は頭から区切りの文字を除いたもの（"AI-" → "AI"、"人-" → "人"）。
func core(prefix string) string { return strings.TrimRight(prefix, ":：-－_/／ ・") }

// looksLike は、頭の書き間違いに見えるか（ai-作業中、AI：作業中、AI_作業中、ＡＩ－作業中 など）。
func looksLike(label, prefix string) bool {
	if strings.HasPrefix(label, prefix) {
		return false
	}
	c := strings.ToLower(core(prefix))
	l := strings.ToLower(strings.TrimSpace(strings.Map(halfWidth, label)))
	if c == "" || !strings.HasPrefix(l, c) {
		return false
	}
	rest := []rune(strings.TrimPrefix(l, c))
	return len(rest) > 0 && strings.ContainsRune(":：-－_/／ ・", rest[0])
}

// halfWidth は全角の英数字を半角にする（ＡＩ → AI）。
func halfWidth(r rune) rune {
	switch {
	case r >= 'Ａ' && r <= 'Ｚ':
		return r - 'Ａ' + 'A'
	case r >= 'ａ' && r <= 'ｚ':
		return r - 'ａ' + 'a'
	case r >= '０' && r <= '９':
		return r - '０' + '0'
	}
	return r
}

// CheckLabels はチケットの崩れを並べる：サブステータスはちょうど1個（ステータスによっては0個）、規約にあるタグか、
// 頭の書き間違い、ステータスとの食い違い、担当者。
func (t TeamConfig) CheckLabels(s TicketState) []string {
	if !t.Enabled() {
		return nil
	}
	ss := t.SubStatus
	var probs []string
	for _, l := range s.Labels {
		for _, p := range ss.Prefixes {
			if looksLike(l, p) {
				probs = append(probs, fmt.Sprintf("タグ %q は規約の頭（%s）の書き間違いに見える", l, p))
			}
		}
	}
	tags := t.SubTags(s)
	for _, g := range tags {
		if !contains(ss.Tags, g) {
			probs = append(probs, fmt.Sprintf("タグ %q は規約にない（使えるのは %s）", g, strings.Join(ss.Tags, "・")))
		}
	}
	if len(ss.Statuses) > 0 && !contains(ss.Statuses, s.Status) {
		probs = append(probs, fmt.Sprintf("ステータス %q は規約にない（使えるのは %s）", s.Status, strings.Join(ss.Statuses, "・")))
	} else {
		allowed, ok := ss.ByStatus[s.Status]
		switch {
		case ok && len(allowed) == 0 && len(tags) > 0:
			probs = append(probs, fmt.Sprintf("ステータス %q ではサブステータスのタグを付けない（付いている：%s）", s.Status, strings.Join(tags, "、")))
		case (!ok || len(allowed) > 0) && len(tags) == 0:
			probs = append(probs, fmt.Sprintf("サブステータスのタグがない（ステータス %q ではちょうど1個）", s.Status))
		case len(tags) > 1:
			probs = append(probs, fmt.Sprintf("サブステータスのタグが %d 個ある（%s）。ちょうど1個にする", len(tags), strings.Join(tags, "、")))
		case ok && len(allowed) > 0 && len(tags) == 1 && !contains(allowed, tags[0]):
			probs = append(probs, fmt.Sprintf("ステータス %q とタグ %s が食い違う（このステータスで使えるのは %s）", s.Status, tags[0], strings.Join(allowed, "・")))
		}
	}
	if strings.TrimSpace(s.Assignee) == "" && len(tags) > 0 {
		probs = append(probs, "担当者がいない")
	}
	return probs
}

// CheckScheme は規約そのものの崩れ（ファクトリーが付け替える値が一覧にない、など）を並べる。
func (t TeamConfig) CheckScheme() []string {
	if !t.Enabled() {
		return nil
	}
	ss := t.SubStatus
	var probs []string
	isSub := func(tag string) bool {
		for _, p := range ss.Prefixes {
			if strings.HasPrefix(tag, p) {
				return true
			}
		}
		return false
	}
	for _, tag := range ss.Tags {
		if !isSub(tag) {
			probs = append(probs, fmt.Sprintf("タグ %q の頭が prefixes（%s）のどれでもない", tag, strings.Join(ss.Prefixes, "・")))
		}
	}
	for from, tos := range ss.Transitions {
		for _, l := range append([]string{from}, tos...) {
			if !contains(ss.Tags, l) {
				probs = append(probs, fmt.Sprintf("遷移表のタグ %q が tags にない", l))
			}
		}
	}
	for from, tos := range ss.StatusTransitions {
		for _, st := range append([]string{from}, tos...) {
			if !contains(ss.Statuses, st) {
				probs = append(probs, fmt.Sprintf("ステータスの遷移表の %q が statuses にない", st))
			}
		}
	}
	for st, tags := range ss.ByStatus {
		if !contains(ss.Statuses, st) {
			probs = append(probs, fmt.Sprintf("byStatus の %q が statuses にない", st))
		}
		for _, tag := range tags {
			if !contains(ss.Tags, tag) {
				probs = append(probs, fmt.Sprintf("byStatus の %s のタグ %q が tags にない", st, tag))
			}
		}
	}
	for _, name := range []string{"start", "passed", "stopped"} {
		if _, ok := ss.Flow[name]; !ok {
			probs = append(probs, fmt.Sprintf("flow に %s がない（ファクトリーが付け替える値）", name))
		}
	}
	for name, f := range ss.Flow {
		if f.Tag != "" && !contains(ss.Tags, f.Tag) {
			probs = append(probs, fmt.Sprintf("flow.%s のタグ %q が tags にない", name, f.Tag))
		}
		if f.Status != "" && !contains(ss.Statuses, f.Status) {
			probs = append(probs, fmt.Sprintf("flow.%s のステータス %q が statuses にない", name, f.Status))
		}
	}
	sort.Strings(probs)
	return probs
}

// Apply は flow の1ステップを当てはめた次の状態を返す。遷移表にない変化ならエラー（ファクトリーは止める）。
// そのステップが flow にない（verify・work・notRed は省ける）ときは、状態を変えずに ok=false を返す。
func (t TeamConfig) Apply(s TicketState, step string) (next TicketState, ok bool, err error) {
	f, ok := t.SubStatus.Flow[step]
	if !ok {
		return s, false, nil
	}
	next = s
	if f.Tag != "" {
		cur := t.SubTags(s)
		if len(cur) != 1 {
			return s, true, fmt.Errorf("サブステータスのタグが1個ではないので付け替えられません（%s）", strings.Join(cur, "、"))
		}
		if cur[0] != f.Tag && !contains(t.SubStatus.Transitions[cur[0]], f.Tag) {
			return s, true, fmt.Errorf("%s → %s は遷移表にありません", cur[0], f.Tag)
		}
		next = t.WithSubTag(next, f.Tag)
	}
	if f.Status != "" && f.Status != s.Status {
		if !contains(t.SubStatus.StatusTransitions[s.Status], f.Status) {
			return s, true, fmt.Errorf("ステータス %s → %s は遷移表にありません", s.Status, f.Status)
		}
		next.Status = f.Status
	}
	return next, true, nil
}

// RunnableProblem は、ファクトリーが作業を始めてよくない理由（よければ空）。
func (t TeamConfig) RunnableProblem(s TicketState) string {
	r := t.SubStatus.Runnable
	if len(r.Status) > 0 && !contains(r.Status, s.Status) {
		return fmt.Sprintf("ステータスが %q（始められるのは %s）", s.Status, strings.Join(r.Status, "・"))
	}
	tag := t.SubTag(s)
	if len(r.Tags) > 0 && !contains(r.Tags, tag) {
		for _, step := range []string{"start", "verify", "work"} {
			if f, ok := t.SubStatus.Flow[step]; ok && f.Tag != "" && f.Tag == tag {
				return fmt.Sprintf("%s が付いている。ほかの実行が作業中なので取れない", tag)
			}
		}
		return fmt.Sprintf("サブステータスが %q（始められるのは %s）", tag, strings.Join(r.Tags, "・"))
	}
	return ""
}

// MemberMatches はチケットの担当者がこのメンバーか（メンバー名か、trackerIds のどれか）。
func (t TeamConfig) MemberMatches(assignee, member string) bool {
	a := strings.ToLower(strings.TrimSpace(assignee))
	if a == "" {
		return false
	}
	if a == strings.ToLower(member) {
		return true
	}
	for _, id := range t.Members[member].TrackerIDs {
		if a == strings.ToLower(strings.TrimSpace(id)) {
			return true
		}
	}
	return false
}

func contains(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}
