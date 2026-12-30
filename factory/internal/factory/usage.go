package factory

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Usage は作業AIが1回の試行で使った量。取れないAIでは Known が false（「不明」）。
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
		return "不明（この作業AIは使用量を出さない）"
	}
	s := fmt.Sprintf("入力 %d・出力 %d トークン", u.InputTokens, u.OutputTokens)
	if u.CostUSD != nil {
		s += fmt.Sprintf("、約 $%.4f", *u.CostUSD)
	} else {
		s += "、費用は不明"
	}
	if u.Source == "mock" {
		s += "（台本AIの擬似値）"
	}
	if u.Note != "" {
		s += "（" + u.Note + "）"
	}
	return s
}

// ReadUsage は作業AIの使用量を読む。how は agents の usage（claude-json / file / 空）。
//   - claude-json：Claude Code の -p --output-format json の出力（total_cost_usd と usage）
//   - file：作業AI（か、それを包むスクリプト）が FACTORY_USAGE_FILE に書いた JSON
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
