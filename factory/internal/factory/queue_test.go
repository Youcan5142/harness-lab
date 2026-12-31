package factory

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// gitRepo はテスト用の小さなリポジトリ（main に1コミット）。
func gitRepo(t *testing.T) string {
	t.Helper()
	d := t.TempDir()
	run := func(args ...string) {
		if out, err := Git(d, args...); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	run("init", "-q", "-b", "main")
	run("config", "user.name", "t")
	run("config", "user.email", "t@localhost")
	_ = os.WriteFile(filepath.Join(d, "a.txt"), []byte("a\n"), 0o644)
	run("add", "-A")
	run("commit", "-q", "-m", "init")
	return d
}

func branchWith(t *testing.T, repo, name, file, body string) {
	t.Helper()
	for _, args := range [][]string{{"switch", "-q", "-c", name, "main"}} {
		if _, err := Git(repo, args...); err != nil {
			t.Fatal(err)
		}
	}
	_ = os.MkdirAll(filepath.Dir(filepath.Join(repo, file)), 0o755)
	_ = os.WriteFile(filepath.Join(repo, file), []byte(body), 0o644)
	if _, err := Git(repo, "add", "-A"); err != nil {
		t.Fatal(err)
	}
	if _, err := Git(repo, "commit", "-q", "-m", name); err != nil {
		t.Fatal(err)
	}
	if _, err := Git(repo, "switch", "-q", "--detach"); err != nil {
		t.Fatal(err)
	}
}

func TestQueueBisectBouncesOnlyTheBrokenOne(t *testing.T) {
	repo := gitRepo(t)
	for i, b := range []struct{ name, file string }{{"good1", "g1.txt"}, {"bad", "bad.txt"}, {"good2", "g2.txt"}, {"good3", "g3.txt"}} {
		_ = i
		branchWith(t, repo, b.name, b.file, b.name+"\n")
	}
	cfg := &Config{Queue: QueueConfig{Target: "main", Batch: 3, Dir: filepath.Join(t.TempDir(), "q")}}
	q := &Queue{Root: repo, Config: cfg, Gate: func(dir, _ string) (bool, string) {
		if exists(filepath.Join(dir, "bad.txt")) {
			return false, "bad.txt がある"
		}
		return true, ""
	}}
	for _, b := range []string{"good1", "bad", "good2", "good3"} {
		if err := q.Add(b, "", ""); err != nil {
			t.Fatal(err)
		}
	}
	landed, bounced, err := q.Run()
	if err != nil {
		t.Fatal(err)
	}
	if landed != 3 || bounced != 1 {
		t.Fatalf("取り込み %d・差し戻し %d", landed, bounced)
	}
	files, _ := Git(repo, "ls-tree", "--name-only", "main")
	if !strings.Contains(files, "g1.txt") || !strings.Contains(files, "g2.txt") || !strings.Contains(files, "g3.txt") || strings.Contains(files, "bad.txt") {
		t.Fatalf("main の中身: %s", files)
	}
	if parents, _ := Git(repo, "log", "--merges", "--oneline", "main"); parents != "" {
		t.Fatalf("マージコミットができた: %s", parents)
	}
	// 3本のまとめ（落ちる）→ [good1] → [bad good2]（落ちる）→ [bad]（差し戻し）→ [good2] → 次のまとめ [good3]
	if len(q.Checks) != 6 {
		t.Fatalf("検証の回数 %d（%+v）", len(q.Checks), q.Checks)
	}
	for _, c := range q.Checks {
		if len(c.SHA) != 40 {
			t.Fatalf("正確なコミットで検証していない: %+v", c)
		}
	}
}

func TestQueueConflictAndSoloAndApproval(t *testing.T) {
	repo := gitRepo(t)
	branchWith(t, repo, "x", "a.txt", "x\n")
	branchWith(t, repo, "y", "a.txt", "y\n") // x と同じ行を変える → 後ろはぶつかる
	branchWith(t, repo, "core", "factory/k.go", "package k\n")
	cfg := &Config{Queue: QueueConfig{Target: "main", Batch: 3, Dir: filepath.Join(t.TempDir(), "q"), Solo: []string{"factory/**"}}}
	q := &Queue{Root: repo, Config: cfg, Gate: func(string, string) (bool, string) { return true, "" }}
	for _, b := range []string{"x", "y", "core"} {
		if err := q.Add(b, "", ""); err != nil {
			t.Fatal(err)
		}
	}
	landed, bounced, err := q.Run()
	if err != nil || landed != 2 || bounced != 1 {
		t.Fatalf("取り込み %d・差し戻し %d・%v", landed, bounced, err)
	}
	es, _ := q.Entries()
	if es[1].State != "bounced" || !strings.Contains(es[1].Reason, "ぶつかった") || !es[2].Solo {
		t.Fatalf("%+v %+v", es[1], es[2])
	}
	for _, c := range q.Checks {
		if len(c.Branches) > 1 && strings.Contains(strings.Join(c.Branches, ","), "core") {
			t.Fatal("ファクトリーを触るブランチは1本だけで検証する")
		}
	}
	cfg.Queue.Approval = true
	branchWith(t, repo, "z", "z.txt", "z\n")
	if err := q.Add("z", "", ""); err == nil || !strings.Contains(err.Error(), "承認") {
		t.Fatalf("承認なしで入った: %v", err)
	}
	t.Setenv("FACTORY_ROLE", "worker")
	if err := q.Add("z", "alice", ""); err == nil {
		t.Fatal("AIはキューに入れられない")
	}
}
