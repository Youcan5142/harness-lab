// Package factory は「チケット → 隔離 → Red確認 → 作業AI → 見張り → 検証 → 記録」を流す工場ツールの本体。
// 流れはこのGoコードで決め打ちにして、AIには実装だけをやらせる（流れまでAI任せにすると毎回動きが変わるため）。
package factory

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Config は harness/factory.json の中身。工場の設計図（Open Factory Spec の factory.yaml に近い役目）。
type Config struct {
	// Protected はAIが変えてはいけない場所（glob）。テスト・ルール・CI設定・依存関係など。
	Protected []string `json:"protected"`
	// AgentWritable はAIが変えてよい場所（glob）。ここ以外は「作業範囲の外」として止める。
	AgentWritable []string `json:"agentWritable"`
	Coverage      struct {
		GoMinPercent float64 `json:"goMinPercent"`
		GoPackages   string  `json:"goPackages"`
	} `json:"coverage"`
	Mutation struct {
		GoMinEfficacy float64  `json:"goMinEfficacy"`
		GoPackages    []string `json:"goPackages"`
	} `json:"mutation"`
	FuzzSeconds        int    `json:"fuzzSeconds"`
	MaxAttempts        int    `json:"maxAttempts"`
	AgentTimeoutMinute int    `json:"agentTimeoutMinutes"`
	AgentCommand       string `json:"agentCommand"`
	// Agents は名前つきの作業AIの起動方法。シェルを通さずに引数の並びで起動するので、Windows でも引用符で困らない
	Agents        map[string]AgentPreset `json:"agents"`
	AgentEnvAllow []string               `json:"agentEnvAllow"`
	// AgentDenyCommands は作業AIに使わせないコマンド（Copilot のフックと Claude Code の deny で同じものを止める）
	AgentDenyCommands []string   `json:"agentDenyCommands"`
	EvidenceRoot      string     `json:"evidenceRoot"`
	WorkRoot          string     `json:"workRoot"`
	LargeChangeLines  int        `json:"largeChangeLines"`
	AgentsMdMaxLines  int        `json:"agentsMdMaxLines"`
	Gate              GateConfig `json:"gate"`
	// Budget は1チケットの予算。超えたら次の試行をせずに止める
	Budget Budget `json:"budget"`
	// Team はチーム開発（担当者・サブステータスのタグ・メンバーごとの隔離）
	Team TeamConfig `json:"team"`
	// RecordingFor は「変えたら録画が要る」画面のファイル
	RecordingFor []string `json:"recordingFor"`
	// Night は無人で回すとき（--mode night）の安全線
	Night NightConfig `json:"night"`
	// Queue はマージキュー（取り込み先に書くのはキューだけ）
	Queue QueueConfig `json:"queue"`
	// Manager は管理役（案を出すだけ。反映は人の承認のあと）
	Manager ManagerConfig `json:"manager"`
	WebDir  string        `json:"webDir"`
}

// LoadConfig は root/harness/factory.json を読む。
func LoadConfig(root string) (*Config, error) {
	path := filepath.Join(root, "harness", "factory.json")
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%s を読めません: %w", path, err)
	}
	c := &Config{MaxAttempts: 3, AgentTimeoutMinute: 20, EvidenceRoot: ".factory/evidence", WorkRoot: ".factory/work",
		LargeChangeLines: 200, AgentsMdMaxLines: 60, WebDir: "app/web", FuzzSeconds: 10}
	if err := json.Unmarshal(b, c); err != nil {
		return nil, fmt.Errorf("%s の書き方が違います: %w", path, err)
	}
	return c, nil
}

// Abs は root からの相対パスを絶対パスにする（共有フォルダのような絶対パスはそのまま）。
func Abs(root, p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(root, p)
}

func writeJSON(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

// AgentPreset は作業AIを起動する引数の並び。{factory}・{prompt}・{prompt_text}・{evidence} を置き換える。
type AgentPreset struct {
	Args []string `json:"args"`
	// Models は役割（worker・reviewer・summary）ごとのモデル。空ならツールの既定
	Models map[string]string `json:"models"`
	// ModelArgs はモデルを渡す引数（{model} が置き換わる）。モデルが空なら付けない
	ModelArgs []string `json:"modelArgs"`
	// BudgetArgs は残りの予算を道具自身の上限として渡す引数（{budget_left}）。予算がなければ付けない
	BudgetArgs []string `json:"budgetArgs"`
	// CreditArgs は AIクレジットの上限を渡す引数（{ai_credits}。Copilot CLI の --max-ai-credits）
	CreditArgs []string `json:"creditArgs"`
	// Usage は使用量の読み方：claude-json / file / 空（不明）
	Usage string `json:"usage"`
	Note  string `json:"note"`
}

// GateConfig は検証の段の入れ替え口。skip で組み込みの手を外し、extra で自分の手を足す。
type GateConfig struct {
	Skip  []string    `json:"skip"`
	Extra []ExtraStep `json:"extra"`
}

// ExtraStep は足す手。stages を省くと pr と nightly で回る。
type ExtraStep struct {
	ID             string   `json:"id"`
	Title          string   `json:"title"`
	Stages         []string `json:"stages"`
	Args           []string `json:"args"`
	Dir            string   `json:"dir"`
	TimeoutMinutes int      `json:"timeoutMinutes"`
	DetailPattern  string   `json:"detailPattern"`
}

func (c GateConfig) skips(id string) bool {
	for _, s := range c.Skip {
		if s == id || (strings.HasSuffix(s, "*") && strings.HasPrefix(id, strings.TrimSuffix(s, "*"))) {
			return true
		}
	}
	return false
}

func (x ExtraStep) runsIn(stage string) bool {
	if len(x.Stages) == 0 {
		return stage == "pr" || stage == "nightly"
	}
	for _, s := range x.Stages {
		if s == stage {
			return true
		}
	}
	return false
}

// NightConfig は夜間モード（人が見ていない間に回す）の安全線。
type NightConfig struct {
	HumanOnly      []string `json:"humanOnly"`      // 触ったら朝に人が承認するまでマージしない場所（ログイン・決済など）
	RerunGate      bool     `json:"rerunGate"`      // 合格したらもう一度検証し、結果が変わったら「不安定」としてマージしない
	OnePRPerTicket bool     `json:"onePRPerTicket"` // 1チケット1PR：前のブランチが残っていたら始めない
	RequireBudget  bool     `json:"requireBudget"`  // 予算の上限なしでは回さない
	RecordLocally  bool     `json:"recordLocally"`  // 画面を変えたら手元でも record の段を回す
}
