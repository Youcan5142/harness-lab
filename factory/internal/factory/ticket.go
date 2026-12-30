package factory

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Ticket は tickets/<ID>/ticket.md。先頭の --- で囲んだ部分に設定を書く。
type Ticket struct {
	ID            string
	Title         string
	Risk          string
	Lang          string // go / web
	AcceptanceDir string // 受け入れテストを入れる場所（Goはパッケージのフォルダ）
	Text          string
	Dir           string
}

// LoadTicket はチケットを読む。
func LoadTicket(root, id string) (*Ticket, error) {
	dir := filepath.Join(root, "tickets", id)
	b, err := os.ReadFile(filepath.Join(dir, "ticket.md"))
	if err != nil {
		return nil, fmt.Errorf("チケットがありません: %w", err)
	}
	t := &Ticket{ID: id, Text: string(b), Dir: dir, Title: id, Risk: "medium", Lang: "go"}
	for _, line := range strings.Split(t.Text, "\n") {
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
		}
	}
	if t.AcceptanceDir == "" {
		return nil, fmt.Errorf("%s に acceptance_dir（受け入れテストを置く場所）がありません", id)
	}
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
