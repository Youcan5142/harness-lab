package factory

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// HookProtect は Claude Code の PreToolUse フック。保護ファイルへの書き込みを「書く前に」止める。
// guard（書いた後に見つける）より早い。終了コード 2 で止め、標準エラーの文がAIに返る。
// 入力が読めないときは止める側に倒す（Claude Code 公式ガイドの例と同じ。見張りが壊れたら通さない）。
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
	abs, _ := filepath.Abs(in.ToolInput.FilePath)
	rel, err := filepath.Rel(root, abs)
	if err != nil || strings.HasPrefix(rel, "..") {
		fmt.Fprintf(os.Stderr, "%s はリポジトリの外です。作業場所の中だけを変更してください。\n", in.ToolInput.FilePath)
		return 2
	}
	rel = filepath.ToSlash(rel)
	if MatchAny(cfg.Protected, rel) {
		fmt.Fprintf(os.Stderr, "%s は保護されたファイルです。テスト・ルール・CI設定・依存関係は変更できません。実装（%s）で直してください。\n",
			rel, strings.Join(cfg.AgentWritable, ", "))
		return 2
	}
	return 0
}

// HookStop は Claude Code の Stop フック。AIが「終わりました」と止まる前に smoke 段を回し、落ちたら作業を続けさせる。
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
