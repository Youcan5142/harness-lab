package factory

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// ticketID は T-001 や PROJ-123 の形。フォルダ名に使うので、これ以外は受け付けない
var ticketID = regexp.MustCompile(`^[A-Z][A-Z0-9]*-[0-9]+$`)

// Ticket は tickets/<ID>/ticket.md。先頭の --- で囲んだ部分に設定を書く。
type Ticket struct {
	ID            string
	Title         string
	Risk          string
	Lang          string // go / web
	AcceptanceDir string // 受け入れテストを入れる場所（Goはパッケージのフォルダ）
	Text          string
	Dir           string
	References    []string // 見た目の見本（tickets/<id>/reference/ のファイル、リポジトリからの相対パス）
	// State は担当者・優先度・ステータス・タグ（チケット管理の写し。最初の値）
	State TicketState
	// Touches は触りそうな場所（マネージャーがぶつかりを見つけるのに使う。なければ acceptance_dir）
	Touches []string
	// Split は「分けてほしい親チケット」の印。Parent は分けてできた子チケットの親
	Split  bool
	Parent string
}

// Places は触りそうな場所。touches がなければ受け入れテストの置き場所。
func (t *Ticket) Places() []string {
	if len(t.Touches) > 0 {
		return t.Touches
	}
	return []string{t.AcceptanceDir}
}

// LoadTicket はチケットを読む。
func LoadTicket(root, id string) (*Ticket, error) {
	if !ticketID.MatchString(id) {
		return nil, fmt.Errorf("チケットID %q の形が違います（例：T-001、PROJ-123）", id)
	}
	dir := filepath.Join(root, "tickets", id)
	b, err := os.ReadFile(filepath.Join(dir, "ticket.md"))
	if err != nil {
		return nil, fmt.Errorf("チケットがありません: %w", err)
	}
	t := &Ticket{ID: id, Text: string(b), Dir: dir, Title: id, Risk: "medium", Lang: "go"}
	for _, line := range frontmatter(t.Text) {
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		if i := strings.Index(v, " #"); i >= 0 {
			v = v[:i]
		}
		v = strings.TrimSpace(v)
		switch strings.TrimSpace(k) {
		case "title":
			t.Title = v
		case "risk":
			t.Risk = v
		case "lang":
			t.Lang = v
		case "acceptance_dir":
			t.AcceptanceDir = v
		case "assignee":
			t.State.Assignee = v
		case "priority":
			t.State.Priority = v
		case "status":
			t.State.Status = v
		case "labels":
			t.State.Labels = splitLabels(v)
		case "touches":
			t.Touches = splitLabels(v)
		case "split":
			t.Split = v == "true"
		case "parent":
			t.Parent = v
		}
	}
	if t.AcceptanceDir == "" {
		return nil, fmt.Errorf("%s に acceptance_dir（受け入れテストを置く場所）がありません", id)
	}
	t.References = References(root, t)
	return t, nil
}

// TestPrefix は受け入れテストの名前の先頭（Go: TestT001、画面: "T-001"）。
func (t *Ticket) TestPrefix() string {
	if t.Lang == "web" {
		return t.ID
	}
	return "Test" + strings.ReplaceAll(t.ID, "-", "")
}

// AcceptanceCriteria はチケットの「- [ ] AC…」の行。
func (t *Ticket) AcceptanceCriteria() []string {
	var out []string
	for _, l := range strings.Split(t.Text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "- [ ] AC") {
			out = append(out, strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(l), "- [ ]")))
		}
	}
	return out
}

// splitLabels は「a, b, c」をタグの一覧にする。
func splitLabels(v string) []string {
	var out []string
	for _, l := range strings.Split(v, ",") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	sort.Strings(out)
	return out
}

// frontmatter は先頭の --- と --- の間の行。本文に「title: …」と書いてあっても設定として読まない
func frontmatter(text string) []string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return nil
	}
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			return lines[1:i]
		}
	}
	return nil
}

// TicketInput は外のチケット管理（Jira・GitHub Issues など）から受け取る形。
// 変換するのは外側の小さなコンポーネントの役目で、ファクトリーはこの形だけを知っている。
type TicketInput struct {
	ID            string   `json:"id"`
	Title         string   `json:"title"`
	Risk          string   `json:"risk"`
	Lang          string   `json:"lang"`
	AcceptanceDir string   `json:"acceptanceDir"`
	Body          string   `json:"body"`
	Source        string   `json:"source"`
	Assignee      string   `json:"assignee"`
	Priority      string   `json:"priority"`
	Status        string   `json:"status"`
	Labels        []string `json:"labels"`
	Touches       []string `json:"touches"`
	Parent        string   `json:"parent"`
}

// ErrTicketExists は同じIDのチケットがもうあるとき。
var ErrTicketExists = errors.New("同じIDのチケットがもうあります")

// ImportTicket は JSON から tickets/<ID>/ticket.md を作る。受け入れテストは作らない（人が書いて固定する）。
func ImportTicket(root string, data []byte, force bool) (string, error) {
	return ImportTicketWith(root, data, force, TeamConfig{})
}

// ImportTicketWith は Jira の課題の JSON（key と fields）も受け付ける。
func ImportTicketWith(root string, data []byte, force bool, team TeamConfig) (string, error) {
	in, isJira, err := FromJira(data, team)
	if err != nil {
		return "", err
	}
	if !isJira {
		if err := json.Unmarshal(data, &in); err != nil {
			return "", fmt.Errorf("チケットの JSON を読めません: %w", err)
		}
	}
	if !ticketID.MatchString(in.ID) {
		return "", fmt.Errorf("id %q の形が違います（例：T-001、PROJ-123）", in.ID)
	}
	if strings.TrimSpace(in.Title) == "" || strings.ContainsAny(in.Title, "\r\n") {
		return "", fmt.Errorf("%s: title が空か、改行が入っています", in.ID)
	}
	if in.Risk == "" {
		in.Risk = "medium"
	}
	if in.Risk != "low" && in.Risk != "medium" && in.Risk != "high" {
		return "", fmt.Errorf("%s: risk は low・medium・high のどれか（%q になっています）", in.ID, in.Risk)
	}
	if in.Lang == "" {
		in.Lang = "go"
	}
	if in.Lang != "go" && in.Lang != "web" {
		return "", fmt.Errorf("%s: lang は go か web（%q になっています）", in.ID, in.Lang)
	}
	if in.AcceptanceDir == "" || notRelative(in.AcceptanceDir) || strings.Contains(in.AcceptanceDir, "..") || strings.ContainsAny(in.AcceptanceDir, "\r\n") {
		return "", fmt.Errorf("%s: acceptanceDir はリポジトリの中の相対パスで書いてください（%q になっています）", in.ID, in.AcceptanceDir)
	}
	if !strings.Contains(in.Body, "- [ ] AC") {
		return "", fmt.Errorf("%s: 本文に完了条件（- [ ] AC1: …）がありません。完了条件のないチケットはファクトリーに入れません", in.ID)
	}
	dir := filepath.Join(root, "tickets", in.ID)
	path := filepath.Join(dir, "ticket.md")
	if _, err := os.Stat(path); err == nil && !force {
		return "", fmt.Errorf("%s: %w（上書きするなら --force）", in.ID, ErrTicketExists)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "---\nid: %s\ntitle: %s\nrisk: %s\nlang: %s\nacceptance_dir: %s\n", in.ID, in.Title, in.Risk, in.Lang, in.AcceptanceDir)
	if in.Parent != "" && !ticketID.MatchString(in.Parent) {
		return "", fmt.Errorf("%s: parent %q の形が違います", in.ID, in.Parent)
	}
	for _, x := range in.Touches {
		if x == "" || notRelative(x) || strings.Contains(x, "..") || strings.ContainsAny(x, "\r\n,") {
			return "", fmt.Errorf("%s: touches はリポジトリの中の相対パスで書いてください（%q）", in.ID, x)
		}
	}
	if len(in.Touches) > 0 {
		fmt.Fprintf(&b, "touches: %s\n", strings.Join(in.Touches, ", "))
	}
	for _, kv := range [][2]string{{"source", in.Source}, {"parent", in.Parent}, {"assignee", in.Assignee}, {"priority", in.Priority}, {"status", in.Status}} {
		if strings.ContainsAny(kv[1], "\r\n,") && kv[0] != "source" {
			return "", fmt.Errorf("%s: %s に改行かカンマが入っています", in.ID, kv[0])
		}
		if kv[1] != "" && !strings.ContainsAny(kv[1], "\r\n") {
			fmt.Fprintf(&b, "%s: %s\n", kv[0], kv[1])
		}
	}
	if len(in.Labels) > 0 {
		for _, l := range in.Labels {
			if strings.ContainsAny(l, "\r\n,") || strings.TrimSpace(l) == "" {
				return "", fmt.Errorf("%s: タグ %q に改行かカンマが入っているか、空です", in.ID, l)
			}
		}
		ls := append([]string{}, in.Labels...)
		sort.Strings(ls)
		fmt.Fprintf(&b, "labels: %s\n", strings.Join(ls, ", "))
	}
	b.WriteString("---\n\n")
	b.WriteString(strings.TrimSpace(strings.ReplaceAll(in.Body, "\r\n", "\n")))
	b.WriteString("\n")
	if err := os.MkdirAll(filepath.Join(dir, "acceptance"), 0o755); err != nil {
		return "", err
	}
	return path, os.WriteFile(path, []byte(b.String()), 0o644)
}

// notRelative はリポジトリの中を指す相対パスでないとき true。filepath.IsAbs だけだと、
// Windows では「/etc」や「C:x」を絶対パスと見なさないので、先頭の / と \ とドライブ名も弾く（Windows の CI で見つかった穴）。
func notRelative(p string) bool {
	return filepath.IsAbs(p) || strings.HasPrefix(p, "/") || strings.HasPrefix(p, `\`) || strings.Contains(p, ":")
}
