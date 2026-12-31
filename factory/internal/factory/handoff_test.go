package factory

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestHandoffAgentWaitsForDone(t *testing.T) {
	repo, wt := t.TempDir(), t.TempDir()
	t.Setenv("FACTORY_REPO_ROOT", repo)
	t.Setenv("FACTORY_TICKET", "SG-1")
	t.Setenv("FACTORY_ATTEMPT", "2")
	t.Setenv("FACTORY_PROMPT_FILE", filepath.Join(wt, "prompt.md"))
	t.Chdir(wt)
	done := make(chan int)
	go func() { done <- HandoffAgent(10 * time.Millisecond) }()
	var req *HandoffRequest
	for i := 0; i < 200 && req == nil; i++ {
		time.Sleep(10 * time.Millisecond)
		req, _ = LoadHandoff(repo)
	}
	if req == nil || req.Ticket != "SG-1" || req.Attempt != 2 || req.Worktree == "" {
		t.Fatalf("依頼が出ない: %+v", req)
	}
	if err := os.WriteFile(req.Done, []byte("できた"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code := <-done; code != 0 {
		t.Fatalf("終了コード %d", code)
	}
	if _, err := LoadHandoff(repo); err == nil {
		t.Fatal("終わったのに依頼が残っている")
	}
}

func TestHandoffAgentGiveUp(t *testing.T) {
	repo := t.TempDir()
	t.Setenv("FACTORY_REPO_ROOT", repo)
	t.Setenv("FACTORY_TICKET", "SG-1")
	t.Setenv("FACTORY_ATTEMPT", "1")
	t.Chdir(t.TempDir())
	done := make(chan int)
	go func() { done <- HandoffAgent(10 * time.Millisecond) }()
	var req *HandoffRequest
	for i := 0; i < 200 && req == nil; i++ {
		time.Sleep(10 * time.Millisecond)
		req, _ = LoadHandoff(repo)
	}
	if req == nil {
		t.Fatal("依頼が出ない")
	}
	_ = os.WriteFile(req.GiveUp, []byte("わからない"), 0o644)
	if code := <-done; code != 1 {
		t.Fatalf("あきらめたのに終了コード %d", code)
	}
}

func TestHandoffAgentNeedsFactory(t *testing.T) {
	t.Setenv("FACTORY_REPO_ROOT", "")
	if code := HandoffAgent(time.Millisecond); code != 1 {
		t.Fatalf("ファクトリーの外から呼んだのに %d", code)
	}
}

func TestHandoffAgentManager(t *testing.T) {
	repo := t.TempDir()
	t.Setenv("FACTORY_REPO_ROOT", repo)
	t.Setenv("FACTORY_TICKET", "")
	t.Setenv("FACTORY_ATTEMPT", "")
	t.Setenv("FACTORY_ROLE", "manager")
	t.Setenv("FACTORY_MANAGER_INPUT", "/x/input.json")
	t.Setenv("FACTORY_MANAGER_OUTPUT", "/x/output.json")
	t.Chdir(t.TempDir())
	done := make(chan int)
	go func() { done <- HandoffAgent(10 * time.Millisecond) }()
	var req *HandoffRequest
	for i := 0; i < 200 && req == nil; i++ {
		time.Sleep(10 * time.Millisecond)
		req, _ = LoadHandoff(repo)
	}
	if req == nil || req.Role != "manager" || req.Input != "/x/input.json" || req.Output != "/x/output.json" {
		t.Fatalf("マネージャーの依頼になっていない: %+v", req)
	}
	_ = os.WriteFile(req.Done, nil, 0o644)
	if code := <-done; code != 0 {
		t.Fatalf("終了コード %d", code)
	}
}
