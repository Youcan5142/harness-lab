package factory

import (
	"path/filepath"
	"testing"
)

// --base を付けると、合格したけれどまだマージされていないブランチの上に worktree を作る（積み上げ）。
func TestPrepareWorktreeOnBase(t *testing.T) {
	repo := gitRepo(t)
	branchWith(t, repo, "ai/alice/T-001", "t1.txt", "t1\n")
	if _, err := Git(repo, "switch", "-q", "main"); err != nil {
		t.Fatal(err)
	}
	r := &Runner{Root: repo, Config: &Config{}, Base: "ai/alice/T-001"}
	wt := filepath.Join(t.TempDir(), "wt")
	if err := r.prepareWorktree(wt, "ai/alice/T-002"); err != nil {
		t.Fatal(err)
	}
	if !exists(filepath.Join(wt, "t1.txt")) {
		t.Fatal("--base の上に作られていない（t1.txt がない）")
	}
	r2 := &Runner{Root: repo, Config: &Config{}}
	wt2 := filepath.Join(t.TempDir(), "wt2")
	if err := r2.prepareWorktree(wt2, "ai/alice/T-003"); err != nil {
		t.Fatal(err)
	}
	if exists(filepath.Join(wt2, "t1.txt")) {
		t.Fatal("--base なしなのに積み上がっている")
	}
	r3 := &Runner{Root: repo, Config: &Config{}, Base: "no-such-branch"}
	if err := r3.prepareWorktree(filepath.Join(t.TempDir(), "wt3"), "ai/alice/T-004"); err == nil {
		t.Fatal("ない起点でも worktree ができてしまった")
	}
}
