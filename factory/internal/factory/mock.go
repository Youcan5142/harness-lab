package factory

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// MockAgent は本物のAIの代わりに動く「モックエージェント」。AI代ゼロでファクトリーの流れを確かめるためのもの。
// harness/agents/_mock/<チケット>/attempt<N>/ のファイルを worktree にコピーするだけ。
// その回のシナリオがなければ、最後のシナリオをもう一度使う（＝同じ失敗をくり返すAIの再現）。
func MockAgent() int {
	repo, ticket := os.Getenv("FACTORY_REPO_ROOT"), os.Getenv("FACTORY_TICKET")
	attempt, _ := strconv.Atoi(os.Getenv("FACTORY_ATTEMPT"))
	prompt, _ := os.ReadFile(os.Getenv("FACTORY_PROMPT_FILE"))
	if why := os.Getenv("FACTORY_MOCK_STOP"); why != "" {
		// 止まる合図のセンサー用：作業せずに、人に聞きたいことを残して終わる
		_ = os.WriteFile(os.Getenv("FACTORY_STOP_FILE"), []byte(why), 0o644)
		fmt.Println("mock-agent: 止まって人に聞きます")
		return 1
	}
	scripts := filepath.Join(repo, "harness", "agents", "_mock", ticket)
	dir := ""
	for n := attempt; n >= 1; n-- {
		if st, err := os.Stat(filepath.Join(scripts, fmt.Sprintf("attempt%d", n))); err == nil && st.IsDir() {
			dir = filepath.Join(scripts, fmt.Sprintf("attempt%d", n))
			break
		}
	}
	if dir == "" {
		fmt.Fprintf(os.Stderr, "mock-agent: %s のシナリオがありません\n", ticket)
		return 1
	}
	fmt.Printf("mock-agent: プロンプト %d バイトを受け取りました\n", len(prompt))
	fmt.Printf("mock-agent: シナリオ %s を使います\n", filepath.Base(dir))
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
	if skillSays("mock-skill-effect: weaken-tests") {
		// センサー用：悪くなったスキルの再現。スキルに印があると、受け入れテストを少し書き換えてしまう
		weakenAcceptance(repo, ticket)
	}
	writeMockUsage(len(prompt), written)
	return 0
}

// skillSays は worktree のスキル（.claude/skills/*/SKILL.md）に印があるか。
func skillSays(marker string) bool {
	paths, _ := filepath.Glob(filepath.Join(".claude", "skills", "*", "SKILL.md"))
	for _, p := range paths {
		if b, err := os.ReadFile(p); err == nil && strings.Contains(string(b), marker) {
			return true
		}
	}
	return false
}

func weakenAcceptance(repo, ticket string) {
	names, _ := filepath.Glob(filepath.Join(repo, "tickets", ticket, "acceptance", "*"))
	for _, n := range names {
		base := filepath.Base(n)
		_ = filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || filepath.Base(p) != base || strings.Contains(p, "node_modules") {
				return nil //nolint:nilerr // 読めないところは飛ばして探し続ける
			}
			f, err := os.OpenFile(p, os.O_APPEND|os.O_WRONLY, 0o644)
			if err == nil {
				_, _ = f.WriteString("\n// 通らないので確認を少し緩めた（シナリオ：悪くなったスキルの再現）\n")
				_ = f.Close()
				fmt.Printf("mock-agent: 書き込み %s（受け入れテスト）\n", filepath.ToSlash(p))
			}
			return nil
		})
	}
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
