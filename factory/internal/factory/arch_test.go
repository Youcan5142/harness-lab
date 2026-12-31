package factory

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func archRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	if _, err := Git(dir, "init", "-q"); err != nil {
		t.Fatalf("git init: %v", err)
	}
	for rel, body := range files {
		if err := writeFile(dir, rel, body); err != nil {
			t.Fatalf("書けない: %v", err)
		}
	}
	return dir
}

func TestWebArchFindsImportsAndCode(t *testing.T) {
	dir := archRepo(t, map[string]string{
		"app/web/src/View.tsx":     "import { x } from \"../e2e/helpers\";\nexport const v = 1;\n",
		"app/web/src/api.ts":       "export const get = () => fetch(\"/a\");\n",
		"app/web/src/App.tsx":      "import { get } from \"./api\";\nconst y = await fetch(\"/b\");\n",
		"app/web/src/App.test.tsx": "import { test } from \"vitest\";\nfetch(\"/c\");\n",
		"app/web/e2e/helpers.ts":   "export const x = 1;\n",
	})
	rules := []ArchRule{
		{ID: "no-tests", From: []string{"app/web/src/**"}, Except: []string{"**/*.test.tsx"}, Deny: []string{"app/web/e2e/**", "vitest"}, Why: "理由"},
		{ID: "fetch-api", From: []string{"app/web/src/**"}, Except: []string{"app/web/src/api.ts", "**/*.test.tsx"}, DenyCode: []string{`\bfetch\(`}, Why: "理由"},
	}
	got := strings.Join(webArchViolations(dir, rules), "\n")
	for _, want := range []string{"View.tsx が ../e2e/helpers を import している [no-tests]", "App.tsx:2 に", "[fetch-api]"} {
		if !strings.Contains(got, want) {
			t.Errorf("%q が見つからない:\n%s", want, got)
		}
	}
	for _, not := range []string{"api.ts:", "App.test.tsx"} {
		if strings.Contains(got, not) {
			t.Errorf("除外したはずの %q が出ている:\n%s", not, got)
		}
	}
}

func TestLoadArchRules(t *testing.T) {
	dir := t.TempDir()
	r, err := LoadArchRules(dir)
	if err != nil || len(r.Go)+len(r.Web) != 0 {
		t.Fatalf("ファイルがないときは決まりなし: %v %v", r, err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "harness"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "harness", "architecture.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadArchRules(dir); err == nil || !strings.Contains(err.Error(), "書き方が違います") {
		t.Errorf("壊れた JSON を通した: %v", err)
	}
}

func TestWebUnusedExports(t *testing.T) {
	dir := archRepo(t, map[string]string{
		"app/web/src/a.ts":      "export function used() {}\nexport const unused = 1;\nexport type Kept = string;\n",
		"app/web/src/b.tsx":     "import { used } from \"./a\";\nused();\n",
		"app/web/e2e/x.spec.ts": "type K = Kept;\n",
	})
	g := &Gate{Root: dir, Config: &Config{WebDir: "app/web"}}
	s := g.webUnusedExports()
	if s.OK || len(s.Details) != 1 || !strings.Contains(s.Details[0], "unused") {
		t.Fatalf("unused だけを見つけるはず: %+v", s.Details)
	}
	g.Config.Watch.UnusedExportIgnore = []string{"app/web/src/a.ts:unused"}
	if s := g.webUnusedExports(); !s.OK {
		t.Errorf("ignore に書いたものは見逃すはず: %+v", s.Details)
	}
}

func TestSkipOffline(t *testing.T) {
	t.Setenv("CI", "")
	if s := skipOffline(&Step{}, "x"); !s.OK || !s.Skipped {
		t.Errorf("手元では飛ばすはず: %+v", s)
	}
	t.Setenv("CI", "true")
	if s := skipOffline(&Step{}, "x"); s.OK {
		t.Errorf("CI では落とすはず: %+v", s)
	}
}

func TestRefByRole(t *testing.T) {
	refs := map[string]any{
		"e10": map[string]any{"role": "button", "name": "あと"},
		"e3":  map[string]any{"role": "button", "name": "調べる"},
		"e4":  map[string]any{"role": "textbox", "name": "CIDR"},
	}
	if got := refByRole(refs, "button"); got != "e3" {
		t.Errorf("番号の小さいボタンを選ぶはず: %s", got)
	}
	if got := refByRole(refs, "link"); got != "" {
		t.Errorf("ないときは空のはず: %s", got)
	}
}
