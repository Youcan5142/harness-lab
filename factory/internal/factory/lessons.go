package factory

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Lessons は⑦改善：記録（history.jsonl）から「何度も起きている失敗」を数えて、ルール化の候補を出す。
// 同じ失敗が threshold 回たまったら、強制の段階を1つ上げる（文書 → AIレビュー → ツール → 構造テスト）。
func Lessons(root string, cfg *Config, threshold int) error {
	path := filepath.Join(Abs(root, cfg.EvidenceRoot), "history.jsonl")
	f, err := os.Open(path)
	if err != nil {
		fmt.Println("記録がまだありません。factory run を回すと history.jsonl にたまります。")
		return nil
	}
	defer f.Close()
	counts := map[string]int{}
	runs, passed := 0, 0
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		var rec RunRecord
		if json.Unmarshal(sc.Bytes(), &rec) != nil {
			continue
		}
		runs++
		if rec.Result == "passed" {
			passed++
		}
		seen := map[string]bool{}
		for _, t := range rec.Tags {
			if !seen[t] { // 1回の実行の中の重複は1回と数える
				counts[t]++
				seen[t] = true
			}
		}
	}
	fmt.Printf("記録 %d 件（合格 %d / それ以外 %d）\n\n回数  失敗の種類\n", runs, passed, runs-passed)
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if counts[keys[i]] != counts[keys[j]] {
			return counts[keys[i]] > counts[keys[j]]
		}
		return keys[i] < keys[j]
	})
	var cands []string
	for _, k := range keys {
		mark := ""
		if counts[k] >= threshold {
			mark = "  ← ルール化の候補"
			cands = append(cands, k)
		}
		fmt.Printf("%4d  %s%s\n", counts[k], k, mark)
	}
	if len(cands) == 0 {
		fmt.Printf("\n%d 回以上くり返している失敗はありません。\n", threshold)
		return nil
	}
	fmt.Println("\nおすすめの次の一手（harness/lessons.md の段階表を参照）:")
	for _, k := range cands {
		fmt.Printf("- %s: %s\n", k, suggest(k))
	}
	return nil
}

func suggest(tag string) string {
	switch strings.SplitN(tag, ":", 2)[0] {
	case "rule":
		return "Lintでは止まっている。AGENTS.md に1行足して、最初から避けさせる（センサーにガイドを足す）"
	case "test":
		return "同じ受け入れ条件で毎回つまずく。チケットの書き方か仕様があいまい。ヒントをチケットに足す"
	case "guard":
		return "AIが保護ファイルを触りにいく。エディタのフック（hook-protect）で書く前に止める。プロンプトの書き方も見直す"
	case "breaker":
		return "AIが詰まっている。チケットを小さく分けるか、人が先に方針を決める"
	case "gate":
		return "その段の直し方（FixHint）がAIに伝わっていないかも。エラー文を具体的にする"
	}
	return "lessons.md に書いて様子を見る"
}
