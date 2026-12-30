package factory

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDecisionLog(t *testing.T) {
	p := filepath.Join(t.TempDir(), "decisions.tsv")
	l := &DecisionLog{Path: p, Now: func() time.Time { return time.Date(2026, 12, 30, 1, 2, 3, 0, time.UTC) }}
	l.Add("red", "回した", "理由\tタブと\n改行", "=HYPERLINK(\"x\")", "-1")
	l.Add("attempt-1", "コミットした", "通った", "attempt-1/gate-pr.json", "合格")
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(lines) != 3 || lines[0] != "ts\tphase\tdecision\twhy\tevidence\tresult" {
		t.Fatalf("見出しは1回だけ、1判断1行のはず: %q", lines)
	}
	cells := strings.Split(lines[1], "\t")
	if len(cells) != 6 || cells[0] != "2026-12-30T01:02:03Z" || cells[3] != "理由 タブと 改行" {
		t.Fatalf("セルにタブや改行が残っている: %q", cells)
	}
	if cells[4] != `'=HYPERLINK("x")` || cells[5] != "'-1" {
		t.Fatalf("式として動く頭には ' を付けるはず: %q", cells)
	}
}
