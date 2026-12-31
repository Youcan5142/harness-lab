package factory

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestImportTicketRoundTrip(t *testing.T) {
	root := t.TempDir()
	in := `{"id":"PROJ-12","title":"一括割り当て","risk":"high","lang":"go","acceptanceDir":"app/api/internal/ipplan",
"source":"jira","body":"## 完了条件\n- [ ] AC1: 台数ぶん返す\ntitle: 本文の行は設定ではない"}`
	path, err := ImportTicket(root, []byte(in), false)
	if err != nil {
		t.Fatalf("ImportTicket: %v", err)
	}
	if path != filepath.Join(root, "tickets", "PROJ-12", "ticket.md") {
		t.Fatalf("path = %s", path)
	}
	tk, err := LoadTicket(root, "PROJ-12")
	if err != nil {
		t.Fatalf("LoadTicket: %v", err)
	}
	if tk.Title != "一括割り当て" || tk.Risk != "high" || tk.AcceptanceDir != "app/api/internal/ipplan" {
		t.Fatalf("本文の title: 行で上書きされてはいけない: %+v", tk)
	}
	if got := tk.AcceptanceCriteria(); len(got) != 1 || got[0] != "AC1: 台数ぶん返す" {
		t.Fatalf("AcceptanceCriteria = %q", got)
	}
	if tk.TestPrefix() != "TestPROJ12" {
		t.Fatalf("TestPrefix = %s", tk.TestPrefix())
	}
	if _, err := os.Stat(filepath.Join(root, "tickets", "PROJ-12", "acceptance")); err != nil {
		t.Fatalf("acceptance フォルダがない: %v", err)
	}
	if _, err := ImportTicket(root, []byte(in), false); !errors.Is(err, ErrTicketExists) {
		t.Fatalf("2回目は止まるはず: %v", err)
	}
	if _, err := ImportTicket(root, []byte(in), true); err != nil {
		t.Fatalf("--force なら上書きできるはず: %v", err)
	}
}

func TestImportTicketRejects(t *testing.T) {
	ok := `"title":"x","acceptanceDir":"app/api/internal/ipplan","body":"- [ ] AC1: x"`
	cases := map[string]string{
		"壊れたJSON":      `{`,
		"IDでフォルダの外へ":   `{"id":"../T-1",` + ok + `}`,
		"小文字のID":       `{"id":"t-1",` + ok + `}`,
		"タイトルに改行":      `{"id":"T-1","title":"a\nrisk: low","acceptanceDir":"a","body":"- [ ] AC1: x"}`,
		"知らないrisk":     `{"id":"T-1","risk":"none",` + ok + `}`,
		"知らないlang":     `{"id":"T-1","lang":"cobol",` + ok + `}`,
		"外を指す受け入れ場所":   `{"id":"T-1","title":"x","acceptanceDir":"../etc","body":"- [ ] AC1: x"}`,
		"絶対パスの受け入れ場所":  `{"id":"T-1","title":"x","acceptanceDir":"/etc","body":"- [ ] AC1: x"}`,
		"Windowsの絶対パス": `{"id":"T-1","title":"x","acceptanceDir":"C:\\Windows","body":"- [ ] AC1: x"}`,
		"ドライブ名つき":      `{"id":"T-1","title":"x","acceptanceDir":"C:tmp","body":"- [ ] AC1: x"}`,
		"バックスラッシュ始まり":  `{"id":"T-1","title":"x","acceptanceDir":"\\etc","body":"- [ ] AC1: x"}`,
		"完了条件がない":      `{"id":"T-1","title":"x","acceptanceDir":"a","body":"いい感じに"}`,
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := ImportTicket(t.TempDir(), []byte(in), false); err == nil {
				t.Fatalf("止まるはずが通った: %s", in)
			}
		})
	}
}

func TestLoadTicketRejectsBadID(t *testing.T) {
	if _, err := LoadTicket(t.TempDir(), "../../etc"); err == nil || !strings.Contains(err.Error(), "形が違います") {
		t.Fatalf("フォルダの外を指すIDは止めるはず: %v", err)
	}
}

func TestSortNatural(t *testing.T) {
	s := []string{"tickets/SG-10/ticket.md", "tickets/SG-2/ticket.md", "tickets/T-001/ticket.md", "tickets/SG-1/ticket.md", "tickets/SELF-1/ticket.md"}
	sortNatural(s)
	want := "tickets/SELF-1/ticket.md tickets/SG-1/ticket.md tickets/SG-2/ticket.md tickets/SG-10/ticket.md tickets/T-001/ticket.md"
	if got := strings.Join(s, " "); got != want {
		t.Fatalf("got %s", got)
	}
}
