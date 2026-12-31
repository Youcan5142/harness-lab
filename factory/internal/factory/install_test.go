package factory

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func installRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	if !exists(filepath.Join(root, "harness", "templates")) {
		t.Skip("ひな形（harness/templates）がない")
	}
	return root
}

func emptyGitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if _, err := Git(dir, "init", "-q"); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestInstallAndUninstall(t *testing.T) {
	root := installRoot(t)
	target := emptyGitRepo(t)
	if err := os.WriteFile(filepath.Join(target, "CLAUDE.md"), mustRead(t, filepath.Join(root, "CLAUDE.md")), 0o644); err != nil {
		t.Fatal(err) // 同じ中身のファイルが前からある
	}
	var out bytes.Buffer
	if err := Install(root, InstallOptions{Target: target, With: []string{"watch"}, Out: &out}); err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
	m := readManifest(t, target)
	if strings.Join(m.Parts, ",") != "base,watch" || m.HarnessLab.Commit == "" {
		t.Errorf("コンポーネントと版が記録されていない: %+v", m)
	}
	for _, f := range m.Files {
		if f.Path == "CLAUDE.md" {
			t.Errorf("前からあったファイルを、入れたものとして記録した")
		}
		if strings.HasPrefix(f.Path, "factory/") || strings.HasPrefix(f.Path, "app/") {
			t.Errorf("ファクトリーの本体やアプリを入れた: %s", f.Path)
		}
	}
	agents := string(mustRead(t, filepath.Join(target, "AGENTS.md")))
	if !strings.Contains(agents, "（`watch`）") || !strings.Contains(agents, "定期スキャン") {
		t.Errorf("AGENTS.md に入れたコンポーネントの一覧がない:\n%s", agents)
	}
	if cfg := string(mustRead(t, filepath.Join(target, "harness", "factory.json"))); !strings.Contains(cfg, `"e2e"`) || strings.Contains(cfg, "app/") {
		t.Errorf("選ばなかったコンポーネントのチェックを外していない、またはアプリの場所が残っている:\n%s", cfg)
	}
	if err := Install(root, InstallOptions{Target: target, Out: &out}); err == nil {
		t.Errorf("二重に入れられた")
	}

	// 人が書き換えたファイルは、外すときに残す
	goals := filepath.Join(target, "harness", "goals.md")
	if err := os.WriteFile(goals, append(mustRead(t, goals), "- 自分で足した\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := Uninstall(target, false, &out); err != nil {
		t.Fatal(err)
	}
	if !exists(goals) || !exists(filepath.Join(target, "CLAUDE.md")) {
		t.Errorf("書き換えたファイルか、前からあったファイルを消した")
	}
	for _, rel := range []string{"AGENTS.md", "factory.sh", manifestPath, ".claude/skills/debugging/SKILL.md"} {
		if exists(filepath.Join(target, rel)) {
			t.Errorf("%s が残っている", rel)
		}
	}
	if !strings.Contains(out.String(), "harness/goals.md") {
		t.Errorf("残したファイルを知らせていない:\n%s", out.String())
	}
}

func TestInstallStopsOnClashWithoutWriting(t *testing.T) {
	root := installRoot(t)
	target := emptyGitRepo(t)
	if err := os.WriteFile(filepath.Join(target, "AGENTS.md"), []byte("# 自分の AGENTS.md\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	err := Install(root, InstallOptions{Target: target, Out: &out})
	if err == nil || !strings.Contains(out.String(), "ぶつかる   AGENTS.md") || !strings.Contains(out.String(), "- 1: # 自分の AGENTS.md") {
		t.Fatalf("ぶつかったら違いを見せて止まるはず: %v\n%s", err, out.String())
	}
	if exists(filepath.Join(target, "factory.sh")) || exists(filepath.Join(target, manifestPath)) {
		t.Errorf("止まったのに、ほかのファイルを書いた")
	}
	if err := Install(root, InstallOptions{Target: target, With: []string{"nope"}, Out: &out}); err == nil {
		t.Errorf("知らないコンポーネントを通した")
	}
}

func TestInstallDryRunWritesNothing(t *testing.T) {
	root := installRoot(t)
	target := emptyGitRepo(t)
	var out bytes.Buffer
	if err := Install(root, InstallOptions{Target: target, With: []string{"e2e", "browse"}, DryRun: true, Out: &out}); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(target)
	if len(entries) != 1 { // .git だけ
		t.Errorf("お試しなのに書いた: %v", entries)
	}
	if !strings.Contains(out.String(), "足す       .claude/skills/browser-tools/SKILL.md") {
		t.Errorf("使い分けのスキル（基本セット）が一覧にない:\n%s", out.String())
	}
}

func TestAskParts(t *testing.T) {
	var out bytes.Buffer
	got := AskParts(strings.NewReader("y\n\nyes\nn\n\nY\n"), &out) // e2e・explore・browse・watch・atlassian・night の順に聞く
	if strings.Join(got, ",") != "e2e,browse,night" {
		t.Errorf("y と答えたコンポーネントだけのはず: %v", got)
	}
}

func mustRead(t *testing.T, p string) []byte {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func readManifest(t *testing.T, target string) Manifest {
	t.Helper()
	var m Manifest
	if err := jsonUnmarshal(mustRead(t, filepath.Join(target, manifestPath)), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// 基本セットだけを入れても、インストール先の文書のリンクが切れていない（Windows の CI で見つかった：
// 使い分けのスキルを選べるコンポーネントに入れていて、基本セットの AGENTS.md から読めなかった）。
func TestInstallBaseOnlyKeepsDocsLinked(t *testing.T) {
	root := installRoot(t)
	target := emptyGitRepo(t)
	var out bytes.Buffer
	if err := Install(root, InstallOptions{Target: target, Out: &out}); err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
	cfg, err := LoadConfig(target)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Size.Allow) > 0 || len(cfg.Size.Files) > 0 {
		t.Fatalf("harness-lab の関数の大きさの設定（ファクトリーのコード用）を写してはいけない: %+v", cfg.Size)
	}
	if s := (&Gate{Root: target, Config: cfg}).docs(); !s.OK {
		t.Fatalf("基本セットだけで文書の確かめが落ちた: %s %v", s.Summary, s.Details)
	}
}
