package factory

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScaffoldWritesHarnessWithoutApp(t *testing.T) {
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	if !exists(filepath.Join(root, "harness", "templates")) {
		t.Skip("ひな形（harness/templates）がない。写した先のリポジトリでは飛ばす")
	}
	dest := t.TempDir()
	wrote, err := Scaffold(root, dest, "example.com/demo", false)
	if err != nil {
		t.Fatal(err)
	}
	read := func(rel string) string {
		b, err := os.ReadFile(filepath.Join(dest, rel))
		if err != nil {
			t.Fatalf("%s がない: %v", rel, err)
		}
		return string(b)
	}
	if !strings.HasPrefix(read("go.mod"), "module example.com/demo\n") {
		t.Errorf("go.mod のモジュール名が変わっていない")
	}
	if main := read("factory/cmd/factory/main.go"); !strings.Contains(main, `"example.com/demo/factory/internal/factory"`) {
		t.Errorf("import がモジュール名に直っていない")
	}
	for _, rel := range []string{"AGENTS.md", "HARNESS.md", "harness/factory.json", "harness/architecture.json", ".github/workflows/factory.yml", ".claude/skills/browser-tools/SKILL.md"} {
		_ = read(rel)
	}
	if cfg := read("harness/factory.json"); strings.Contains(cfg, "app/") {
		t.Errorf("サンプルのアプリの場所が設定に残っている")
	}
	for _, rel := range wrote {
		if strings.HasPrefix(rel, "app/") || strings.HasPrefix(rel, "docs/") || strings.HasPrefix(rel, "tickets/T-") {
			t.Errorf("写さないはずの %s を写した", rel)
		}
	}
	if _, err := Scaffold(root, dest, "example.com/demo", false); err == nil {
		t.Errorf("空でないフォルダには --force なしで写さないはず")
	}
	if _, err := Scaffold(root, t.TempDir(), "", false); err == nil {
		t.Errorf("モジュール名なしは断るはず")
	}
}
