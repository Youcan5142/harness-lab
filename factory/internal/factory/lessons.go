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
	// メンバーごとの history-<名前>.jsonl と、チームを使わないときの history.jsonl を全部読む
	paths, _ := filepath.Glob(filepath.Join(Abs(root, cfg.EvidenceRoot), "history*.jsonl"))
	if len(paths) == 0 {
		fmt.Println("記録がまだありません。factory run を回すと history.jsonl にたまります。")
		return nil
	}
	sort.Strings(paths)
	counts := map[string]int{}
	type mstat struct {
		runs, passed, unknown int
		cost                  float64
		tokens                int64
	}
	byMember := map[string]*mstat{}
	runs, passed := 0, 0
	for _, path := range paths {
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 1024*1024), 1024*1024)
		for sc.Scan() {
			var rec RunRecord
			if json.Unmarshal(sc.Bytes(), &rec) != nil {
				continue
			}
			runs++
			m := rec.Member
			if m == "" {
				m = "（チームなし）"
			}
			if byMember[m] == nil {
				byMember[m] = &mstat{}
			}
			st := byMember[m]
			st.runs++
			if rec.Result == "passed" {
				passed++
				st.passed++
			}
			if rec.Usage.Known && rec.Usage.CostUSD != nil {
				st.cost += *rec.Usage.CostUSD
				st.tokens += rec.Usage.Tokens()
			} else if rec.Result != "not-red" {
				st.unknown++
			}
			seen := map[string]bool{}
			for _, t := range rec.Tags {
				if !seen[t] { // 1回の実行の中の重複は1回と数える
					counts[t]++
					seen[t] = true
				}
			}
		}
		_ = f.Close()
	}
	if len(byMember) > 0 {
		fmt.Println("メンバー        実行  合格  費用（見積もり）  トークン")
		names := make([]string, 0, len(byMember))
		for k := range byMember {
			names = append(names, k)
		}
		sort.Strings(names)
		for _, k := range names {
			st := byMember[k]
			note := ""
			if st.unknown > 0 {
				note = fmt.Sprintf("（使用量が不明な実行 %d 件）", st.unknown)
			}
			fmt.Printf("%-14s %4d  %4d  $%-14.4f %d%s\n", k, st.runs, st.passed, st.cost, st.tokens, note)
		}
		fmt.Println()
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
		return "そのステージの修正方法（FixHint）がAIに伝わっていないかも。エラー文を具体的にする"
	}
	return "lessons.md に書いて様子を見る"
}
