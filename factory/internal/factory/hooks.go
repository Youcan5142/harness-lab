package factory

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// HookProtect は Claude Code の PreToolUse フック。保護ファイルへの書き込みを「書く前に」止める。
// guard（書いた後に見つける）より早い。終了コード 2 で止め、標準エラーの文がAIに返る。
// 入力が読めないときは止める側に倒す（Claude Code 公式ガイドの例と同じ。チェックが壊れたら通さない）。
func HookProtect(stdin []byte, root string, cfg *Config) int {
	var in struct {
		ToolInput struct {
			FilePath string `json:"file_path"`
		} `json:"tool_input"`
	}
	if err := json.Unmarshal(stdin, &in); err != nil {
		fmt.Fprintln(os.Stderr, "hook-protect: フックの入力を読めないので止めました。")
		return 2
	}
	if in.ToolInput.FilePath == "" {
		return 0
	}
	if reason := checkWritePath(in.ToolInput.FilePath, root, cfg); reason != "" {
		fmt.Fprintln(os.Stderr, reason)
		return 2
	}
	return 0
}

// HookStop は Claude Code の Stop フック。AIが「終わりました」と止まる前に smoke ステージを回し、落ちたら作業を続けさせる。
// stop_hook_active が true（すでにフックで続けさせた後）なら何もしない。無限ループを防ぐため。
func HookStop(stdin []byte, runSmoke func() (*GateResult, error)) int {
	var in struct {
		Active bool `json:"stop_hook_active"`
	}
	if json.Unmarshal(stdin, &in) == nil && in.Active {
		return 0
	}
	res, err := runSmoke()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	if res.OK {
		return 0 // 成功は静かに
	}
	fmt.Fprintln(os.Stderr, Feedback(res.FirstFailure()))
	return 2
}

// HookCopilot は GitHub Copilot（CLI と cloud agent）の preToolUse フック。
// 入力は {"toolName": "...", "toolArgs": ...}。toolArgs は JSON の文字列のことも、オブジェクトのこともある。
// 止めるときは {"permissionDecision":"deny","permissionDecisionReason":"…"} を1行で標準出力に書く（理由がAIに返る）。
// 入力が読めないときは終了コード 2 で止める（Copilot は 0 以外の終了で道具の実行を止める）。
// 注意：フックが時間切れになると Copilot は通してしまう。そのぶんはファクトリーの guard が書いた後に見つける。
func HookCopilot(stdin []byte, root string, cfg *Config, stdout *os.File) int {
	var in struct {
		ToolName string          `json:"toolName"`
		ToolArgs json.RawMessage `json:"toolArgs"`
	}
	if err := json.Unmarshal(stdin, &in); err != nil {
		fmt.Fprintln(os.Stderr, "hook-copilot: フックの入力を読めないので止めました。")
		return 2
	}
	args := map[string]any{}
	raw := []byte(in.ToolArgs)
	var str string
	if json.Unmarshal(raw, &str) == nil {
		raw = []byte(str) // 引数が JSON の文字列で来たとき
	}
	if len(strings.TrimSpace(string(raw))) > 0 && string(raw) != "null" {
		if err := json.Unmarshal(raw, &args); err != nil {
			fmt.Fprintln(os.Stderr, "hook-copilot: 道具の引数を読めないので止めました。")
			return 2
		}
	}
	if reason := CheckToolCall(in.ToolName, args, root, cfg); reason != "" {
		b, _ := json.Marshal(map[string]string{"permissionDecision": "deny", "permissionDecisionReason": reason})
		fmt.Fprintln(stdout, string(b))
	}
	return 0
}

// CheckToolCall は道具の呼び出しを見て、止める理由を返す（通すなら空）。Copilot と Claude Code で同じ判定を使う。
func CheckToolCall(tool string, args map[string]any, root string, cfg *Config) string {
	var paths []string
	for _, k := range []string{"path", "file_path", "filePath", "file", "target"} {
		if v, ok := args[k].(string); ok && v != "" {
			paths = append(paths, v)
		}
	}
	if vs, ok := args["paths"].([]any); ok {
		for _, v := range vs {
			if s, ok := v.(string); ok {
				paths = append(paths, s)
			}
		}
	}
	if os.Getenv("FACTORY_ROLE") == "manager" {
		return checkManagerCall(tool, args, paths, root, cfg)
	}
	if !isReadOnlyTool(tool) {
		for _, p := range paths {
			if reason := checkWritePath(p, root, cfg); reason != "" {
				return reason
			}
		}
	}
	if cmd, ok := args["command"].(string); ok {
		low := strings.ToLower(cmd)
		for _, d := range cfg.AgentDenyCommands {
			if strings.Contains(low, strings.ToLower(d)) {
				return fmt.Sprintf("コマンド %q は使えません（禁止：%s）。依存の追加・push・フックの迂回は人がやります。", d, strings.Join(cfg.AgentDenyCommands, "、"))
			}
		}
	}
	return ""
}

// isReadOnlyTool は読むだけの道具。読むのは保護ファイルでもかまわない（テストを読んで実装するのが仕事）。
func isReadOnlyTool(tool string) bool {
	switch strings.ToLower(tool) {
	case "view", "read", "glob", "grep", "search", "ls", "list":
		return true
	}
	return false
}

func checkWritePath(p, root string, cfg *Config) string {
	abs := p
	if !filepath.IsAbs(abs) {
		abs = filepath.Join(root, p)
	}
	rel, err := filepath.Rel(root, filepath.Clean(abs))
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Sprintf("%s はリポジトリの外です。worktree の中だけを変更してください。", p)
	}
	rel = filepath.ToSlash(rel)
	if MatchAny(cfg.Protected, rel) || (runtime.GOOS == "windows" && matchAnyFold(cfg.Protected, rel)) {
		return fmt.Sprintf("%s は保護されたファイルです。テスト・ルール・CI設定・依存関係は変更できません。実装（%s）で直してください。",
			rel, strings.Join(cfg.AgentWritable, ", "))
	}
	return ""
}

// checkManagerCall はマネージャーの道具の呼び出し。読むのは自由、書いてよいのは提案の置き場所だけ、
// コマンドは manager.allowCommands の頭で始まる読むだけのものだけ。
func checkManagerCall(tool string, args map[string]any, paths []string, root string, cfg *Config) string {
	if !isReadOnlyTool(tool) {
		okDirs := []string{cfg.managerDir(root)}
		if w := os.Getenv("FACTORY_MANAGER_WORK"); w != "" {
			okDirs = append(okDirs, w)
		}
		for _, p := range paths {
			abs := p
			if !filepath.IsAbs(abs) {
				abs = filepath.Join(root, p)
			}
			abs = filepath.Clean(abs)
			inside := false
			for _, d := range okDirs {
				if rel, err := filepath.Rel(filepath.Clean(d), abs); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
					inside = true
				}
			}
			if !inside {
				return fmt.Sprintf("マネージャーは %s を書き換えられません。書けるのは提案の置き場所（%s）だけです。担当者・ステータス・タグを変えたいときは、案として出してください。", p, cfg.Manager.Dir)
			}
		}
	}
	if cmd, ok := args["command"].(string); ok {
		c := strings.TrimSpace(cmd)
		if strings.ContainsAny(c, ";&|><`$") {
			return "マネージャーのコマンドは1つずつ、つながずに使ってください（; & | > < ` $ は使えません）"
		}
		for _, a := range cfg.Manager.AllowCommands {
			if c == a || strings.HasPrefix(c, a+" ") {
				return ""
			}
		}
		return fmt.Sprintf("マネージャーはコマンド %q を使えません。使えるのは読むだけのもの（%s）です。", c, strings.Join(cfg.Manager.AllowCommands, "、"))
	}
	return ""
}

// matchAnyFold は大文字と小文字を区別せずに比べる（Windows のファイルは App.TSX でも app.tsx でも同じものを指すので、
// 書き方を変えて保護をすり抜けられないようにする）。
func matchAnyFold(patterns []string, path string) bool {
	low := make([]string, len(patterns))
	for i, p := range patterns {
		low[i] = strings.ToLower(p)
	}
	return MatchAny(low, strings.ToLower(path))
}
