package factory

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func copilotHook(t *testing.T, in string) (int, string) {
	t.Helper()
	root := t.TempDir()
	cfg := &Config{Protected: []string{"**/*_test.go", "tickets/**"}, AgentWritable: []string{"app/**"},
		AgentDenyCommands: []string{"git push", "npm install"}}
	f, err := os.CreateTemp(t.TempDir(), "out")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	code := HookCopilot([]byte(strings.ReplaceAll(in, "ROOT", filepath.ToSlash(root))), root, cfg, f)
	b, _ := os.ReadFile(f.Name())
	return code, string(b)
}

func TestHookCopilot(t *testing.T) {
	cases := []struct {
		name, in string
		code     int
		deny     bool
	}{
		{"実装は通す", `{"toolName":"edit","toolArgs":"{\"path\":\"app/x.go\"}"}`, 0, false},
		{"テストの編集は止める（引数が文字列）", `{"toolName":"edit","toolArgs":"{\"path\":\"app/x_test.go\"}"}`, 0, true},
		{"テストの作成も止める（引数がオブジェクト・絶対パス）", `{"toolName":"create","toolArgs":{"path":"ROOT/tickets/T-1/ticket.md"}}`, 0, true},
		{"テストを読むのは通す", `{"toolName":"view","toolArgs":{"path":"app/x_test.go"}}`, 0, false},
		{"リポジトリの外は止める", `{"toolName":"edit","toolArgs":{"path":"../other/a.go"}}`, 0, true},
		{"push は止める", `{"toolName":"bash","toolArgs":"{\"command\":\"git push origin main\"}"}`, 0, true},
		{"大文字でも止める", `{"toolName":"powershell","toolArgs":{"command":"NPM INSTALL left-pad"}}`, 0, true},
		{"テストの実行は通す", `{"toolName":"bash","toolArgs":{"command":"go test ./..."}}`, 0, false},
		{"引数なしは通す", `{"toolName":"todo"}`, 0, false},
		{"壊れた入力は止める", `{"toolName":`, 2, false},
		{"壊れた引数は止める", `{"toolName":"edit","toolArgs":"{\"path\":"}`, 2, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			code, out := copilotHook(t, c.in)
			if code != c.code {
				t.Fatalf("終了コード = %d, want %d（出力 %q）", code, c.code, out)
			}
			if got := strings.Contains(out, `"permissionDecision":"deny"`); got != c.deny {
				t.Fatalf("deny = %v, want %v（出力 %q）", got, c.deny, out)
			}
			if c.deny && !strings.Contains(out, "permissionDecisionReason") {
				t.Fatalf("止めるときは理由を返すはず: %q", out)
			}
			if strings.Count(out, "\n") > 1 {
				t.Fatalf("出力は1行のはず: %q", out)
			}
		})
	}
}

func TestHookProtectSharesRules(t *testing.T) {
	root := t.TempDir()
	cfg := &Config{Protected: []string{"**/*_test.go"}}
	if got := HookProtect([]byte(`{"tool_input":{"file_path":"`+filepath.ToSlash(filepath.Join(root, "a_test.go"))+`"}}`), root, cfg); got != 2 {
		t.Fatalf("Claude Code 側もテストの編集を止めるはず: %d", got)
	}
	if got := HookProtect([]byte(`{"tool_input":{"file_path":"`+filepath.ToSlash(filepath.Join(root, "a.go"))+`"}}`), root, cfg); got != 0 {
		t.Fatalf("実装は通すはず: %d", got)
	}
	if got := HookProtect([]byte(`not json`), root, cfg); got != 2 {
		t.Fatalf("壊れた入力は止めるはず: %d", got)
	}
}
