package factory

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// MockAgent は本物のAIの代わりに動く「台本どおりのAI」。AI代ゼロで工場の流れを確かめるためのもの。
// harness/agents/_mock/<チケット>/attempt<N>/ のファイルを作業場所にコピーするだけ。
// その回の台本がなければ、最後の台本をもう一度使う（＝同じ失敗をくり返すAIの再現）。
func MockAgent() int {
	repo, ticket := os.Getenv("FACTORY_REPO_ROOT"), os.Getenv("FACTORY_TICKET")
	attempt, _ := strconv.Atoi(os.Getenv("FACTORY_ATTEMPT"))
	prompt, _ := os.ReadFile(os.Getenv("FACTORY_PROMPT_FILE"))
	scripts := filepath.Join(repo, "harness", "agents", "_mock", ticket)
	dir := ""
	for n := attempt; n >= 1; n-- {
		if st, err := os.Stat(filepath.Join(scripts, fmt.Sprintf("attempt%d", n))); err == nil && st.IsDir() {
			dir = filepath.Join(scripts, fmt.Sprintf("attempt%d", n))
			break
		}
	}
	if dir == "" {
		fmt.Fprintf(os.Stderr, "mock-agent: %s の台本がありません\n", ticket)
		return 1
	}
	fmt.Printf("mock-agent: プロンプト %d バイトを受け取りました\n", len(prompt))
	fmt.Printf("mock-agent: 台本 %s を使います\n", filepath.Base(dir))
	written := 0
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		dest := filepath.Join(".", rel)
		_ = os.MkdirAll(filepath.Dir(dest), 0o755)
		if err := os.WriteFile(dest, b, 0o644); err != nil {
			return err
		}
		written += len(b)
		now := time.Now()
		_ = os.Chtimes(dest, now, now) // 本物のエディタと同じく「今変更した」ことにする
		fmt.Printf("mock-agent: 書き込み %s\n", filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	writeMockUsage(len(prompt), written)
	return 0
}

// writeMockUsage は使用量の擬似値を書く。本物のAIの数字ではない。予算で止まる流れを AI代ゼロで確かめるためのもの。
// 入力は「指示＋リポジトリを読んだぶん（2万トークンと仮定）」、出力は書いたファイルの大きさから見積もり、
// 単価は入力 $3・出力 $15（100万トークンあたり）と仮定する。
func writeMockUsage(promptBytes, writtenBytes int) {
	path := os.Getenv("FACTORY_USAGE_FILE")
	if path == "" {
		return
	}
	in := int64(promptBytes/3 + 20000)
	out := int64(writtenBytes/3 + 500)
	cost := float64(in)*3/1e6 + float64(out)*15/1e6
	b, _ := json.Marshal(map[string]any{"inputTokens": in, "outputTokens": out, "costUSD": cost, "source": "mock"})
	_ = os.WriteFile(path, b, 0o644)
}
