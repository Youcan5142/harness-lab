package factory

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

// Agent は1回の実行で使うコーディングエージェント。Args があればシェルを通さずに起動し、なければ Command をシェルで動かす。
type Agent struct {
	Label      string
	Command    string
	Args       []string
	Model      string
	ModelArgs  []string
	BudgetArgs []string
	CreditArgs []string
	Usage      string
}

// ResolveAgent は --agent の値（なければ環境変数 FACTORY_AGENT、それもなければ agentCommand）からコーディングエージェントを決める。
// 値が agents の名前ならその引数の並びを使い、そうでなければ1行のシェルコマンドとして扱う。
func (c *Config) ResolveAgent(override string) (Agent, error) {
	name := override
	if name == "" {
		name = os.Getenv("FACTORY_AGENT")
	}
	if name == "" {
		return Agent{Label: "agentCommand（" + c.AgentCommand + "）", Command: c.AgentCommand, Usage: "file"}, nil
	}
	if p, ok := c.Agents[name]; ok {
		if len(p.Args) == 0 {
			return Agent{}, fmt.Errorf("harness/factory.json の agents.%s に args がありません", name)
		}
		a := Agent{Label: name, Args: p.Args, Model: p.Models["worker"], ModelArgs: p.ModelArgs, BudgetArgs: p.BudgetArgs, CreditArgs: p.CreditArgs, Usage: p.Usage}
		if m := os.Getenv("FACTORY_MODEL"); m != "" {
			a.Model = m // その場だけ別のモデルで試したいとき
		}
		if a.Model != "" {
			a.Label += "（モデル " + a.Model + "）"
		}
		return a, nil
	}
	if !strings.ContainsAny(name, " \t") {
		names := make([]string, 0, len(c.Agents))
		for k := range c.Agents {
			names = append(names, k)
		}
		sort.Strings(names)
		return Agent{}, fmt.Errorf("コーディングエージェント %q は harness/factory.json の agents にありません（あるもの：%s）。シェルのコマンドを渡すときは空白を含めて書いてください", name, strings.Join(names, "、"))
	}
	return Agent{Label: "コマンド（" + name + "）", Command: name, Usage: "file"}, nil
}

// FullArgs は1回の試行の引数。モデルと残りの予算は、決まっているときだけ足す。
func (a Agent) FullArgs(budgetLeft float64, credits ...int) []string {
	args := append([]string{}, a.Args...)
	if a.Model != "" {
		args = append(args, a.ModelArgs...)
	}
	if budgetLeft > 0 {
		args = append(args, a.BudgetArgs...)
	}
	if len(credits) > 0 && credits[0] >= 30 { // Copilot CLI の AIクレジットの上限は30以上
		args = append(args, a.CreditArgs...)
	}
	return args
}

// ExpandAgentArgs は引数の中の {factory}・{prompt}・{prompt_text}・{evidence}・{model}・{budget_left} を置き換える。
// 引数ごとに置き換えるだけでシェルは通さないので、指示文に引用符や改行があっても壊れない。
func ExpandAgentArgs(args []string, self, prompt, promptText, evidence string, extra ...string) []string {
	pairs := []string{"{factory}", self, "{prompt_text}", promptText, "{prompt}", prompt, "{evidence}", evidence}
	r := strings.NewReplacer(append(pairs, extra...)...)
	out := make([]string, len(args))
	for i, a := range args {
		out[i] = r.Replace(a)
	}
	return out
}
