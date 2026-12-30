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
