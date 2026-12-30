package factory

import (
	"reflect"
	"strings"
	"testing"
)

func TestExpandAgentArgsKeepsQuotesAndNewlines(t *testing.T) {
	text := "1行目 \"引用\" 'です'\n2行目 $(rm -rf /)"
	got := ExpandAgentArgs([]string{"tool", "-p", "{prompt_text}", "--share={evidence}/t.md", "{prompt}", "{factory}"}, "/bin/f", "/e/p.md", text, "/e")
	want := []string{"tool", "-p", text, "--share=/e/t.md", "/e/p.md", "/bin/f"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ExpandAgentArgs = %q, want %q", got, want)
	}
}

func TestResolveAgent(t *testing.T) {
	c := &Config{AgentCommand: "{factory} mock-agent", Agents: map[string]AgentPreset{
		"copilot": {Args: []string{"copilot", "-p", "{prompt_text}"}},
		"empty":   {},
	}}
	t.Setenv("FACTORY_AGENT", "")

	a, err := c.ResolveAgent("")
	if err != nil || a.Command != "{factory} mock-agent" || a.Args != nil {
		t.Fatalf("既定は agentCommand のはず: %+v, %v", a, err)
	}
	a, err = c.ResolveAgent("copilot")
	if err != nil || !reflect.DeepEqual(a.Args, []string{"copilot", "-p", "{prompt_text}"}) {
		t.Fatalf("名前で選べるはず: %+v, %v", a, err)
	}
	a, err = c.ResolveAgent("my-agent --flag {prompt}")
	if err != nil || a.Command != "my-agent --flag {prompt}" {
		t.Fatalf("空白を含む値はシェルのコマンドのはず: %+v, %v", a, err)
	}
	if _, err = c.ResolveAgent("copliot"); err == nil || !strings.Contains(err.Error(), "copilot") {
		t.Fatalf("打ち間違いは、あるものの一覧つきで止めるはず: %v", err)
	}
	if _, err = c.ResolveAgent("empty"); err == nil {
		t.Fatal("args が空なら止めるはず")
	}
	t.Setenv("FACTORY_AGENT", "copilot")
	a, err = c.ResolveAgent("")
	if err != nil || a.Label != "copilot" {
		t.Fatalf("環境変数 FACTORY_AGENT でも選べるはず: %+v, %v", a, err)
	}
}

func TestAgentModelAndBudgetArgs(t *testing.T) {
	c := &Config{Agents: map[string]AgentPreset{
		"claude": {Args: []string{"claude", "-p", "{prompt_text}"}, Models: map[string]string{"worker": "sonnet"},
			ModelArgs: []string{"--model", "{model}"}, BudgetArgs: []string{"--max-budget-usd", "{budget_left}"}, Usage: "claude-json"},
		"plain": {Args: []string{"tool"}, ModelArgs: []string{"--model", "{model}"}},
	}}
	t.Setenv("FACTORY_AGENT", "")
	t.Setenv("FACTORY_MODEL", "")
	a, err := c.ResolveAgent("claude")
	if err != nil {
		t.Fatal(err)
	}
	got := ExpandAgentArgs(a.FullArgs(1.25), "f", "p", "text", "e", "{model}", a.Model, "{budget_left}", "1.2500")
	want := []string{"claude", "-p", "text", "--model", "sonnet", "--max-budget-usd", "1.2500"}
	if !reflect.DeepEqual(got, want) || a.Usage != "claude-json" {
		t.Fatalf("args = %q, want %q", got, want)
	}
	if got := a.FullArgs(-1); len(got) != 5 {
		t.Fatalf("予算がなければ --max-budget-usd を付けない: %q", got)
	}
	p, _ := c.ResolveAgent("plain")
	if got := p.FullArgs(1); !reflect.DeepEqual(got, []string{"tool"}) {
		t.Fatalf("モデルが空なら --model を付けない: %q", got)
	}
	t.Setenv("FACTORY_MODEL", "opus")
	a, _ = c.ResolveAgent("claude")
	if a.Model != "opus" {
		t.Fatalf("FACTORY_MODEL で上書きできるはず: %s", a.Model)
	}
}
