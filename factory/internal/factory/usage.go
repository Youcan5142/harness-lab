package factory

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Usage はコーディングエージェントが1回の試行で使った量。取れないAIでは Known が false（「不明」）。
// 数字はAIの道具が出す見積もりで、請求額とずれることがある。
type Usage struct {
	Known        bool     `json:"known"`
	InputTokens  int64    `json:"inputTokens,omitempty"`
	OutputTokens int64    `json:"outputTokens,omitempty"`
	CostUSD      *float64 `json:"costUSD,omitempty"`
	Source       string   `json:"source,omitempty"` // claude-json / file / mock
	Note         string   `json:"note,omitempty"`
}

// Tokens は入力と出力の合計。
func (u Usage) Tokens() int64 { return u.InputTokens + u.OutputTokens }

// Add は試行ごとの使用量を足す。1回でも不明があれば、合計も「一部不明」になる。
func (u *Usage) Add(x Usage) {
	if !x.Known {
		u.Note = "一部の試行は使用量が不明"
		return
	}
	u.Known = true
	u.InputTokens += x.InputTokens
	u.OutputTokens += x.OutputTokens
	if x.CostUSD != nil {
		c := *x.CostUSD
		if u.CostUSD != nil {
			c += *u.CostUSD
		}
		u.CostUSD = &c
	}
	if u.Source == "" {
		u.Source = x.Source
	}
}

// String は人が読む形。
func (u Usage) String() string {
	if !u.Known {
		return "不明（このコーディングエージェントは使用量を出さない）"
	}
	s := fmt.Sprintf("入力 %d・出力 %d トークン", u.InputTokens, u.OutputTokens)
	if u.CostUSD != nil {
		s += fmt.Sprintf("、約 $%.4f", *u.CostUSD)
	} else {
		s += "、費用は不明"
	}
	if u.Source == "mock" {
		s += "（モックエージェントの擬似値）"
	}
	if u.Note != "" {
		s += "（" + u.Note + "）"
	}
	return s
}

// ReadUsage はコーディングエージェントの使用量を読む。how は agents の usage（claude-json / file / 空）。
//   - claude-json：Claude Code の -p --output-format json の出力（total_cost_usd と usage）
//   - file：コーディングエージェント（か、それを包むスクリプト）が FACTORY_USAGE_FILE に書いた JSON
func ReadUsage(how, output, usageFile string) Usage {
	switch how {
	case "claude-json":
		var out struct {
			Cost  *float64 `json:"total_cost_usd"`
			Usage struct {
				In          int64 `json:"input_tokens"`
				Out         int64 `json:"output_tokens"`
				CacheRead   int64 `json:"cache_read_input_tokens"`
				CacheCreate int64 `json:"cache_creation_input_tokens"`
			} `json:"usage"`
		}
		// 最後の JSON の行を読む（前に警告などが出ることがある）
		lines := strings.Split(strings.TrimSpace(output), "\n")
		for i := len(lines) - 1; i >= 0; i-- {
			if json.Unmarshal([]byte(lines[i]), &out) == nil && (out.Cost != nil || out.Usage.Out > 0) {
				return Usage{Known: true, Source: how, CostUSD: out.Cost,
					InputTokens: out.Usage.In + out.Usage.CacheRead + out.Usage.CacheCreate, OutputTokens: out.Usage.Out}
			}
		}
		return Usage{Note: "Claude Code の JSON 出力から読めなかった"}
	case "jsonl":
		// Copilot CLI の --output-format=json（JSONL）。使用量の項目名は公式の説明にないので、
		// どこかに inputTokens / outputTokens（か input_tokens / output_tokens）があれば足し、なければ「不明」
		var in, out int64
		found := false
		for _, l := range strings.Split(output, "\n") {
			var v any
			if json.Unmarshal([]byte(strings.TrimSpace(l)), &v) != nil {
				continue
			}
			walkJSON(v, func(k string, n float64) {
				switch strings.ToLower(strings.ReplaceAll(k, "_", "")) {
				case "inputtokens":
					in += int64(n)
					found = true
				case "outputtokens":
					out += int64(n)
					found = true
				}
			})
		}
		if !found {
			return Usage{Note: "Copilot CLI の出力に使用量の項目が見つからなかった（項目名は公式に未記載）。終わりの統計は agent.log に残る"}
		}
		return Usage{Known: true, Source: how, InputTokens: in, OutputTokens: out, Note: "費用はAIクレジットで数えるため、金額は不明"}
	case "file":
		b, err := os.ReadFile(usageFile)
		if err != nil {
			return Usage{Note: "使用量のファイルがない"}
		}
		var u struct {
			In     int64    `json:"inputTokens"`
			Out    int64    `json:"outputTokens"`
			Cost   *float64 `json:"costUSD"`
			Source string   `json:"source"`
		}
		if json.Unmarshal(b, &u) != nil {
			return Usage{Note: "使用量のファイルを読めなかった"}
		}
		src := u.Source
		if src == "" {
			src = how
		}
		return Usage{Known: true, Source: src, InputTokens: u.In, OutputTokens: u.Out, CostUSD: u.Cost}
	}
	return Usage{}
}

// Budget は1チケットの予算。0 は上限なし。
type Budget struct {
	MaxCostUSD      float64 `json:"maxCostUSDPerTicket"`
	MaxTokens       int64   `json:"maxTokensPerTicket"`
	StopWhenUnknown bool    `json:"stopWhenUnknown"`
	// MaxAICredits は Copilot CLI に渡す AIクレジットの上限（--max-ai-credits、30以上。0なら渡さない）。
	// ファクトリーの予算（費用・トークン）は試行のあいだで止め、こちらは1回の試行の中で Copilot 自身が止める
	MaxAICredits int `json:"maxAICreditsPerAttempt"`
}

// Over は合計が予算を超えたかと、その理由。
func (b Budget) Over(total Usage) (bool, string) {
	if !total.Known {
		if b.StopWhenUnknown && (b.MaxCostUSD > 0 || b.MaxTokens > 0) {
			return true, "使用量が分からないので、予算を守れているか確かめられない（stopWhenUnknown）"
		}
		return false, ""
	}
	if b.MaxCostUSD > 0 && total.CostUSD != nil && *total.CostUSD >= b.MaxCostUSD {
		return true, fmt.Sprintf("費用が約 $%.4f で、予算 $%.4f に届いた", *total.CostUSD, b.MaxCostUSD)
	}
	if b.MaxTokens > 0 && total.Tokens() >= b.MaxTokens {
		return true, fmt.Sprintf("トークンが %d で、予算 %d に届いた", total.Tokens(), b.MaxTokens)
	}
	return false, ""
}

// Left は残りの費用（上限なしや不明なら負の値）。Claude Code の --max-budget-usd に渡す。
func (b Budget) Left(total Usage) float64 {
	if b.MaxCostUSD <= 0 {
		return -1
	}
	used := 0.0
	if total.CostUSD != nil {
		used = *total.CostUSD
	}
	return b.MaxCostUSD - used
}

// walkJSON は JSON の数値の項目を全部たどる。
func walkJSON(v any, f func(key string, n float64)) {
	switch x := v.(type) {
	case map[string]any:
		for k, c := range x {
			if n, ok := c.(float64); ok {
				f(k, n)
			} else {
				walkJSON(c, f)
			}
		}
	case []any:
		for _, c := range x {
			walkJSON(c, f)
		}
	}
}
