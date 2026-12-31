package factory

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// repoTeam はリポジトリの harness/factory.json の team（仮の日本語のタグ）。
func repoTeam(t *testing.T) TeamConfig {
	t.Helper()
	cfg, err := LoadConfig("../../..")
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Team.Enabled() {
		t.Fatal("harness/factory.json に team がない")
	}
	return cfg.Team
}

func st(status string, labels ...string) TicketState {
	return TicketState{Assignee: "alice", Status: status, Labels: labels}
}

func TestSchemeIsConsistent(t *testing.T) {
	if p := repoTeam(t).CheckScheme(); len(p) > 0 {
		t.Fatalf("規約そのものが崩れている: %q", p)
	}
}

func TestCheckLabels(t *testing.T) {
	team := repoTeam(t)
	cases := []struct {
		name string
		s    TicketState
		want string // 空なら崩れなし
	}{
		{"着手可", st("To Do", "AI-着手可", "frontend"), ""},
		{"完了はタグなし", st("完了", "frontend"), ""},
		{"タグがない", st("進行中"), "タグがない"},
		{"タグが2個", st("進行中", "AI-作業中", "人-回答待ち"), "ちょうど1個"},
		{"規約にないタグ", st("進行中", "AI-寝てる"), "規約にない"},
		{"頭の書き間違い（小文字）", st("To Do", "AI-着手可", "ai-着手可"), "書き間違い"},
		{"頭の書き間違い（全角）", st("To Do", "AI-着手可", "ＡＩ－作業中"), "書き間違い"},
		{"頭の書き間違い（コロン）", st("To Do", "AI-着手可", "人：仕様待ち"), "書き間違い"},
		{"ステータスと食い違い", st("To Do", "人-レビュー待ち"), "食い違う"},
		{"完了にタグが残る", st("完了", "人-レビュー待ち"), "タグを付けない"},
		{"知らないステータス", st("Doing", "AI-作業中"), "規約にない"},
		{"担当がいない", TicketState{Status: "To Do", Labels: []string{"AI-着手可"}}, "担当者がいない"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := strings.Join(team.CheckLabels(c.s), " / ")
			if c.want == "" && got != "" || c.want != "" && !strings.Contains(got, c.want) {
				t.Fatalf("CheckLabels = %q, want %q", got, c.want)
			}
		})
	}
}

func TestApplyAndRunnable(t *testing.T) {
	team := repoTeam(t)
	s := st("To Do", "AI-着手可", "frontend")
	if why := team.RunnableProblem(s); why != "" {
		t.Fatalf("着手可なら始められるはず: %s", why)
	}
	next, ok, err := team.Apply(s, "start")
	if err != nil || !ok || next.Status != "進行中" || team.SubTag(next) != "AI-作業中" || !contains(next.Labels, "frontend") {
		t.Fatalf("start = %+v %v %v", next, ok, err)
	}
	if why := team.RunnableProblem(next); !strings.Contains(why, "取れない") {
		t.Fatalf("作業中は取れないはず: %q", why)
	}
	if _, _, err := team.Apply(st("To Do", "人-仕様待ち"), "passed"); err == nil {
		t.Fatal("人-仕様待ち → 人-レビュー待ち は遷移表にないので止まるはず")
	}
	if _, ok, _ := team.Apply(s, "nothing"); ok {
		t.Fatal("flow にないステージは何もしない")
	}
}

func TestASCIISchemeWorksToo(t *testing.T) {
	var team TeamConfig
	if err := json.Unmarshal([]byte(`{"subStatus":{"prefixes":["ai:","human:"],"tags":["ai:ready","ai:working","human:review"],
	 "transitions":{"ai:ready":["ai:working"],"ai:working":["human:review"]},
	 "statuses":["todo","doing","review"],"statusTransitions":{"todo":["doing"],"doing":["review"]},
	 "byStatus":{"todo":["ai:ready"],"doing":["ai:working"],"review":["human:review"]},
	 "runnable":{"status":["todo"],"tags":["ai:ready"]},
	 "flow":{"start":{"status":"doing","tag":"ai:working"},"passed":{"status":"review","tag":"human:review"},"stopped":{"tag":"ai:ready"}}}}`), &team); err != nil {
		t.Fatal(err)
	}
	if p := team.CheckLabels(st("todo", "ai:ready")); len(p) > 0 {
		t.Fatalf("英数字のタグでも通るはず: %q", p)
	}
	if p := strings.Join(team.CheckLabels(st("todo", "ai:ready", "AI:Ready")), ""); !strings.Contains(p, "書き間違い") {
		t.Fatalf("大文字の書き間違いを見つけるはず: %q", p)
	}
	next, _, err := team.Apply(st("todo", "ai:ready"), "start")
	if err != nil || team.SubTag(next) != "ai:working" {
		t.Fatalf("start = %+v %v", next, err)
	}
}

func TestFileTrackerOnlyOneClaimWins(t *testing.T) {
	team := repoTeam(t)
	tr := FileTracker{Dir: t.TempDir()}
	from := st("To Do", "AI-着手可")
	to, _, _ := team.Apply(from, "start")
	var wg sync.WaitGroup
	var mu sync.Mutex
	wins, conflicts := 0, 0
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := tr.Update("T-9", from, to)
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				wins++
			case errors.Is(err, ErrConflict):
				conflicts++
			default:
				t.Errorf("想定外のエラー: %v", err)
			}
		}()
	}
	wg.Wait()
	if wins != 1 || conflicts != 19 {
		t.Fatalf("同時に取ったら1つだけ勝つはず: 勝ち %d・負け %d", wins, conflicts)
	}
	got, err := tr.Get("T-9", from)
	if err != nil || team.SubTag(got) != "AI-作業中" {
		t.Fatalf("Get = %+v %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(tr.Dir, "T-9.lock")); !os.IsNotExist(err) {
		t.Fatal("ロックのファイルが残っている")
	}
}

func TestMemberMatches(t *testing.T) {
	team := TeamConfig{Members: map[string]MemberInfo{"alice": {TrackerIDs: []string{"Alice Example", "alice@example.com"}}}}
	for _, a := range []string{"alice", "Alice Example", "ALICE@example.com"} {
		if !team.MemberMatches(a, "alice") {
			t.Fatalf("%q は alice のはず", a)
		}
	}
	if team.MemberMatches("bob", "alice") || team.MemberMatches("", "alice") {
		t.Fatal("ほかの人や空は alice ではない")
	}
	if ValidMember("../x") || ValidMember("Alice") || !ValidMember("alice-2") {
		t.Fatal("メンバー名の形の確かめ方がおかしい")
	}
}

func TestImportFromJira(t *testing.T) {
	team := repoTeam(t)
	team.Members = map[string]MemberInfo{"alice": {TrackerIDs: []string{"acc-123"}}}
	issue := `{"key":"PROJ-7","fields":{"summary":"一括割り当て","labels":["AI-着手可","frontend"],
	 "status":{"name":"To Do"},"priority":{"name":"高"},"assignee":{"accountId":"acc-123","displayName":"Alice E"},
	 "customfield_10101":"app/api/internal/ipplan","customfield_10102":{"value":"go"},
	 "description":{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"## 完了条件"}]},
	   {"type":"paragraph","content":[{"type":"text","text":"- [ ] AC1: 台数ぶん返す"}]}]}}}`
	root := t.TempDir()
	if _, err := ImportTicketWith(root, []byte(issue), false, team); err != nil {
		t.Fatal(err)
	}
	tk, err := LoadTicket(root, "PROJ-7")
	if err != nil {
		t.Fatal(err)
	}
	want := TicketState{Assignee: "alice", Priority: "高", Status: "To Do", Labels: []string{"AI-着手可", "frontend"}}
	if tk.State.Assignee != want.Assignee || tk.State.Status != want.Status || strings.Join(tk.State.Labels, ",") != "AI-着手可,frontend" || tk.Lang != "go" {
		t.Fatalf("取り込んだ状態 = %+v lang=%s", tk.State, tk.Lang)
	}
	if p := team.CheckLabels(tk.State); len(p) > 0 {
		t.Fatalf("日本語のタグで規約どおりのはず: %q", p)
	}
	if got := tk.AcceptanceCriteria(); len(got) != 1 {
		t.Fatalf("ADF の説明文から完了条件を読めるはず: %q", got)
	}
}
