// Package factory は「チケット → 隔離 → Red確認 → 作業AI → 見張り → 検証 → 記録」を流す工場ツールの本体。
// 流れはこのGoコードで決め打ちにして、AIには実装だけをやらせる（流れまでAI任せにすると毎回動きが変わるため）。
package factory

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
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
	FuzzSeconds        int      `json:"fuzzSeconds"`
	MaxAttempts        int      `json:"maxAttempts"`
	AgentTimeoutMinute int      `json:"agentTimeoutMinutes"`
	AgentCommand       string   `json:"agentCommand"`
	AgentEnvAllow      []string `json:"agentEnvAllow"`
	EvidenceRoot       string   `json:"evidenceRoot"`
	WorkRoot           string   `json:"workRoot"`
	LargeChangeLines   int      `json:"largeChangeLines"`
	AgentsMdMaxLines   int      `json:"agentsMdMaxLines"`
	WebDir             string   `json:"webDir"`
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
