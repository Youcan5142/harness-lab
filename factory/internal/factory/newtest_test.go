package factory

import (
	"os"
	"path/filepath"
	"testing"
)

// コーディングエージェントは新しいテストを足せるが、前からあるテストは書き換えられない。
func TestGuardLetsAgentAddButNotChangeTests(t *testing.T) {
	repo := gitRepo(t)
	if err := os.MkdirAll(filepath.Join(repo, "app/x"), 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(repo, "app/x/old_test.go"), []byte("package x\n"), 0o644)
	if _, err := Git(repo, "add", "-A"); err != nil {
		t.Fatal(err)
	}
	if _, err := Git(repo, "commit", "-q", "-m", "old"); err != nil {
		t.Fatal(err)
	}
	cfg := &Config{Protected: []string{"**/*_test.go"}, AgentWritable: []string{"app/**"}, AgentNewTests: []string{"**/*_test.go"}, LargeChangeLines: 200}
	_ = os.WriteFile(filepath.Join(repo, "app/x/new_test.go"), []byte("package x\n"), 0o644)
	res, err := CheckGuard(repo, "HEAD", cfg, "ai", "low")
	if err != nil {
		t.Fatal(err)
	}
	if !res.OK || len(res.Notices) == 0 || res.Notices[0].Kind != "new-test" {
		t.Fatalf("新しいテストは通して知らせに出すはず: %+v", res)
	}
	_ = os.WriteFile(filepath.Join(repo, "app/x/old_test.go"), []byte("package x\n// 書き換え\n"), 0o644)
	res, err = CheckGuard(repo, "HEAD", cfg, "ai", "low")
	if err != nil {
		t.Fatal(err)
	}
	if res.OK {
		t.Fatal("前からあるテストの書き換えを通してしまった")
	}
	cfg.AgentNewTests = nil
	_ = os.WriteFile(filepath.Join(repo, "app/x/old_test.go"), []byte("package x\n"), 0o644)
	res, _ = CheckGuard(repo, "HEAD", cfg, "ai", "low")
	if res.OK {
		t.Fatal("agentNewTests が空なら、新しいテストも保護のまま")
	}
}
