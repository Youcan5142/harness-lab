package factory

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFixLabels(t *testing.T) {
	team := repoTeam(t)
	cases := []struct {
		name string
		in   TicketState
		want string // 直したあとのサブステータス。"-" は直し方が決まらない
	}{
		{"表記ゆれを正しい名前に", st("To Do", "ＡＩ－着手可"), "AI-着手可"},
		{"完了ならタグを外す", st("完了", "人-レビュー待ち"), ""},
		{"タグがなければ最初のタグ", st("To Do"), "人-仕様待ち"},
		{"2個は決められない", st("進行中", "AI-作業中", "人-回答待ち"), "-"},
		{"崩れていなければ何もしない", st("To Do", "AI-着手可"), "-"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := team.FixLabels(c.in)
			if c.want == "-" {
				if got != nil && len(team.CheckLabels(*got)) == 0 && len(team.CheckLabels(c.in)) > 0 {
					t.Fatalf("決められないはずなのに直した: %+v", got)
				}
				return
			}
			if got == nil || team.SubTag(*got) != c.want || len(team.CheckLabels(*got)) > 0 {
				t.Fatalf("FixLabels = %+v, want %q", got, c.want)
			}
		})
	}
}

func TestOverlapAndNextID(t *testing.T) {
	if !overlap([]string{"app/api/internal/ipplan"}, []string{"app/api/internal/ipplan/"}) || !overlap([]string{"app/api"}, []string{"app/api/internal/x"}) {
		t.Fatal("同じ場所・中の場所は重なる")
	}
	if overlap([]string{"app/api/internal/ip"}, []string{"app/api/internal/ipplan"}) {
		t.Fatal("名前の頭が同じだけの別の場所は重ならない")
	}
	root := t.TempDir()
	for _, d := range []string{"T-001", "T-002"} {
		_ = os.MkdirAll(filepath.Join(root, "tickets", d), 0o755)
	}
	if got := nextTicketID(root, "T-005"); got != "T-003" {
		t.Fatalf("nextTicketID = %s", got)
	}
}

func TestDecideRules(t *testing.T) {
	cfg, err := LoadConfig("../../..")
	if err != nil {
		t.Fatal(err)
	}
	c := *cfg
	c.Manager.Dir = t.TempDir()
	path := filepath.Join(c.Manager.Dir, "proposals-x.json")
	set := &ProposalSet{ID: "x", Proposals: []Proposal{
		{ID: "P01", Kind: "assign", Applicable: true},
		{ID: "P02", Kind: "order"},
	}}
	if err := writeJSON(path, set); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []struct{ id, by, d, want string }{
		{"P01", "manager", "approve", "メンバーではない"},
		{"P02", "alice", "approve", "知らせだけ"},
		{"P09", "alice", "approve", "ありません"},
		{"P01", "alice", "maybe", "--approve"},
	} {
		if err := ManagerDecide("", &c, path, bad.id, bad.by, bad.d, ""); err == nil || !strings.Contains(err.Error(), bad.want) {
			t.Fatalf("%+v: err = %v", bad, err)
		}
	}
	t.Setenv("FACTORY_ROLE", "manager")
	if err := ManagerDecide("", &c, path, "P01", "alice", "approve", ""); err == nil {
		t.Fatal("管理AIは承認できない")
	}
	if _, _, err := ManagerApply("", &c, FileTracker{Dir: t.TempDir()}, path); err == nil {
		t.Fatal("管理AIは反映できない")
	}
	t.Setenv("FACTORY_ROLE", "")
	c.Manager.Approvers = []string{"bob"}
	if err := ManagerDecide("", &c, path, "P01", "alice", "approve", ""); err == nil || !strings.Contains(err.Error(), "承認できる人") {
		t.Fatalf("approvers にいない人は承認できない: %v", err)
	}
	if err := ManagerDecide("", &c, path, "P01", "bob", "approve", ""); err != nil {
		t.Fatal(err)
	}
}

func TestManagerHookOnlyProposals(t *testing.T) {
	cfg, err := LoadConfig("../../..")
	if err != nil {
		t.Fatal(err)
	}
	root, _ := filepath.Abs("../../..")
	t.Setenv("FACTORY_ROLE", "manager")
	work := t.TempDir()
	t.Setenv("FACTORY_MANAGER_WORK", work)
	for _, c := range []struct {
		tool string
		args map[string]any
		deny bool
	}{
		{"Read", map[string]any{"file_path": "tickets/T-001/ticket.md"}, false},
		{"Write", map[string]any{"file_path": "tickets/T-001/ticket.md"}, true},
		{"Write", map[string]any{"file_path": ".factory/tracker/T-001.json"}, true},
		{"Write", map[string]any{"file_path": ".factory/manager/notes.md"}, false},
		{"Write", map[string]any{"file_path": filepath.Join(work, "output.json")}, false},
		{"Bash", map[string]any{"command": "./factory.sh tickets"}, false},
		{"Bash", map[string]any{"command": "./factory.sh tickets; rm -rf tickets"}, true},
		{"Bash", map[string]any{"command": "./factory.sh manager apply"}, true},
		{"Bash", map[string]any{"command": "git push"}, true},
	} {
		got := CheckToolCall(c.tool, c.args, root, cfg)
		if (got != "") != c.deny {
			t.Fatalf("%s %v: %q", c.tool, c.args, got)
		}
	}
}
