package factory

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// TicketProblems は全チケットの状態の崩れ（規約そのものの崩れも含む）。検証ステージと tickets check で使う。
func TicketProblems(root string, cfg *Config, tr Tracker) ([]string, error) {
	if !cfg.Team.Enabled() {
		return nil, nil
	}
	probs := append([]string{}, cfg.Team.CheckScheme()...)
	dirs, _ := filepath.Glob(filepath.Join(root, "tickets", "*", "ticket.md"))
	sortNatural(dirs)
	for _, p := range dirs {
		id := filepath.Base(filepath.Dir(p))
		t, err := LoadTicket(root, id)
		if err != nil {
			probs = append(probs, fmt.Sprintf("%s: %v", id, err))
			continue
		}
		st := t.State
		if tr != nil {
			if st, err = tr.Get(id, t.State); err != nil {
				probs = append(probs, fmt.Sprintf("%s: %v", id, err))
				continue
			}
		}
		for _, x := range cfg.Team.CheckLabels(st) {
			probs = append(probs, id+": "+x)
		}
	}
	return probs, nil
}

// tickets は検証ステージの1ステップ：チケットの担当者・ステータス・サブステータスのタグが規約どおりか。
// リポジトリの中のチケット（tickets/*/ticket.md）の値を見る。チケット管理の今の値は tickets check で見る。
func (g *Gate) tickets() *Step {
	start := time.Now()
	s := &Step{ID: "tickets", Title: "チケットの状態（担当・ステータス・タグ）", OK: true}
	if !g.Config.Team.Enabled() {
		s.Skipped, s.Summary = true, "team の設定がないので飛ばした"
		return s
	}
	probs, err := TicketProblems(g.Root, g.Config, nil)
	if err != nil {
		s.OK, s.Summary = false, err.Error()
		return s
	}
	s.Details = probs
	s.OK = len(probs) == 0
	n, _ := filepath.Glob(filepath.Join(g.Root, "tickets", "*", "ticket.md"))
	s.Summary = summary(s, fmt.Sprintf("%d 枚すべて規約どおり", len(n)), fmt.Sprintf("崩れ %d 件", len(probs)))
	s.Seconds = time.Since(start).Seconds()
	return s
}

// TicketsList はチケットの今の状態を並べる（チケット管理の写し）。
func TicketsList(root string, cfg *Config, tr Tracker) error {
	dirs, _ := filepath.Glob(filepath.Join(root, "tickets", "*", "ticket.md"))
	sortNatural(dirs)
	fmt.Printf("%-10s %-8s %-6s %-10s %s\n", "チケット", "担当", "優先度", "ステータス", "サブステータス")
	for _, p := range dirs {
		id := filepath.Base(filepath.Dir(p))
		t, err := LoadTicket(root, id)
		if err != nil {
			continue
		}
		st, err := tr.Get(id, t.State)
		if err != nil {
			return err
		}
		mark := ""
		if len(cfg.Team.CheckLabels(st)) > 0 {
			mark = "  ⚠ 崩れあり（tickets check）"
		}
		fmt.Printf("%-10s %-8s %-6s %-10s %s%s\n", id, st.Assignee, st.Priority, st.Status, strings.Join(cfg.Team.SubTags(st), "、"), mark)
	}
	return nil
}

// TicketReset はチケット管理の写しを消して、チケットに書いた最初の値に戻す（人がやる操作。デモのやり直し用）。
func TicketReset(root string, cfg *Config, dir, id string) error {
	p := filepath.Join(dir, id+".json")
	if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// sortNatural は数字の部分を数として並べる（SG-2 が SG-10 より前に来る）。
func sortNatural(s []string) {
	sort.SliceStable(s, func(i, j int) bool { return naturalLess(s[i], s[j]) })
}

func naturalLess(a, b string) bool {
	for a != "" && b != "" {
		da, db := digitsPrefix(a), digitsPrefix(b)
		if da != "" && db != "" {
			ta, tb := strings.TrimLeft(da, "0"), strings.TrimLeft(db, "0")
			if len(ta) != len(tb) {
				return len(ta) < len(tb)
			}
			if ta != tb {
				return ta < tb
			}
			a, b = a[len(da):], b[len(db):]
			continue
		}
		if a[0] != b[0] {
			return a[0] < b[0]
		}
		a, b = a[1:], b[1:]
	}
	return len(a) < len(b)
}

func digitsPrefix(s string) string {
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	return s[:i]
}
