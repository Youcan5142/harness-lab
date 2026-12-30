package factory

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadUsageClaudeJSON(t *testing.T) {
	out := "warning: something\n" + `{"type":"result","total_cost_usd":0.0123,"usage":{"input_tokens":100,"output_tokens":50,"cache_read_input_tokens":1000,"cache_creation_input_tokens":10}}`
	u := ReadUsage("claude-json", out, "")
	if !u.Known || u.InputTokens != 1110 || u.OutputTokens != 50 || u.CostUSD == nil || *u.CostUSD != 0.0123 {
		t.Fatalf("ReadUsage = %+v", u)
	}
	if u := ReadUsage("claude-json", "plain text", ""); u.Known {
		t.Fatalf("JSON でなければ不明のはず: %+v", u)
	}
}

func TestReadUsageFileAndUnknown(t *testing.T) {
	p := filepath.Join(t.TempDir(), "usage.json")
	if err := os.WriteFile(p, []byte(`{"inputTokens":10,"outputTokens":5,"costUSD":0.5,"source":"mock"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	u := ReadUsage("file", "", p)
	if !u.Known || u.Tokens() != 15 || *u.CostUSD != 0.5 || !strings.Contains(u.String(), "擬似値") {
		t.Fatalf("ReadUsage = %+v %s", u, u.String())
	}
	if u := ReadUsage("file", "", filepath.Join(t.TempDir(), "none.json")); u.Known {
		t.Fatalf("ファイルがなければ不明: %+v", u)
	}
	if u := ReadUsage("", "", ""); u.Known || !strings.Contains(u.String(), "不明") {
		t.Fatalf("取り方がなければ不明: %+v", u)
	}
}

func TestBudget(t *testing.T) {
	c := func(v float64) *float64 { return &v }
	var total Usage
	total.Add(Usage{Known: true, InputTokens: 100, OutputTokens: 100, CostUSD: c(0.03)})
	b := Budget{MaxCostUSD: 0.05}
	if over, _ := b.Over(total); over {
		t.Fatal("$0.03 は予算 $0.05 の内のはず")
	}
	total.Add(Usage{Known: true, InputTokens: 100, OutputTokens: 100, CostUSD: c(0.03)})
	if over, why := b.Over(total); !over || !strings.Contains(why, "予算") {
		t.Fatalf("合計 $0.06 は予算を超えたはず: %v %s", over, why)
	}
	if left := b.Left(total); left > 0 {
		t.Fatalf("残りはないはず: %f", left)
	}
	if over, _ := (Budget{MaxTokens: 300}).Over(total); !over {
		t.Fatal("400 トークンは 300 を超えたはず")
	}
	var unknown Usage
	unknown.Add(Usage{})
	if over, _ := (Budget{MaxCostUSD: 1}).Over(unknown); over {
		t.Fatal("不明なら既定では止めない")
	}
	if over, _ := (Budget{MaxCostUSD: 1, StopWhenUnknown: true}).Over(unknown); !over {
		t.Fatal("stopWhenUnknown なら不明で止める")
	}
	if (Budget{}).Left(total) >= 0 {
		t.Fatal("上限なしなら負の値")
	}
}

func TestReadUsageJSONL(t *testing.T) {
	out := "{\"type\":\"assistant.message\",\"data\":{\"content\":\"done\"}}\n{\"type\":\"result\",\"usage\":{\"input_tokens\":1200,\"output_tokens\":300}}\n"
	u := ReadUsage("jsonl", out, "")
	if !u.Known || u.InputTokens != 1200 || u.OutputTokens != 300 || u.CostUSD != nil {
		t.Fatalf("%+v", u)
	}
	if u := ReadUsage("jsonl", "{\"type\":\"assistant.message\"}\nplain text\n", ""); u.Known {
		t.Fatalf("項目がなければ不明: %+v", u)
	}
}

func TestCreditArgsOnlyFrom30(t *testing.T) {
	a := Agent{Args: []string{"copilot"}, CreditArgs: []string{"--max-ai-credits", "{ai_credits}"}}
	if got := a.FullArgs(0, 29); len(got) != 1 {
		t.Fatalf("30未満は渡さない: %v", got)
	}
	if got := ExpandAgentArgs(a.FullArgs(0, 30), "", "", "", "", "{ai_credits}", "30"); len(got) != 3 || got[2] != "30" {
		t.Fatalf("%v", got)
	}
}
