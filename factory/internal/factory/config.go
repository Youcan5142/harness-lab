// Package factory は「チケット → 隔離 → Red確認 → コーディングエージェント → チェック → 検証 → 記録」を流すファクトリーツールの本体。
// 流れはこのGoコードで決め打ちにして、AIには実装だけをやらせる（流れまでAI任せにすると毎回動きが変わるため）。
package factory

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Config は harness/factory.json の中身。ファクトリーの設計図（Open Factory Spec の factory.yaml に近い役目）。
type Config struct {
	// Protected はAIが変えてはいけない場所（glob）。テスト・ルール・CI設定・依存関係など。
	Protected []string `json:"protected"`
	// AgentNewTests は、コーディングエージェントが「新しく足す」だけなら許すテストのファイル（glob）。作業範囲の中に限る。
	// 前からあるテストの書き換え・削除はいつも保護のまま。自分の書いたエラーの枝を自分でテストできるようにするため
	AgentNewTests []string `json:"agentNewTests"`
	// AgentWritable はAIが変えてよい場所（glob）。ここ以外は「作業範囲の外」として止める。
	AgentWritable []string `json:"agentWritable"`
	Coverage      struct {
		GoMinPercent float64 `json:"goMinPercent"`
		GoPackages   string  `json:"goPackages"`
	} `json:"coverage"`
	Mutation struct {
		GoMinEfficacy float64  `json:"goMinEfficacy"`
		GoPackages    []string `json:"goPackages"`
		// PerTicket が true なら、合格したチケットごとに「変えた行だけ」のミューテーションを回して、
		// 基準を下回ったら落とさずに「まだマージしない」にする（夜間まで待たずに、テストの弱さに気づくため）
		PerTicket bool `json:"perTicket"`
	} `json:"mutation"`
	// Visual はビジュアルリグレッションテスト（見本・スマホの幅の画面写真・人の OK）
	Visual VisualConfig `json:"visual"`
	// Sensors は自己点検（わざと壊す）に使う題材。写した先では、ここだけ自分のコードに合わせればよい
	Sensors SensorConfig `json:"sensors"`
	// DataFiles はデータだけのファイル（表・座標・文言など）。変更の大きさに数えず、ミューテーションからも外す
	DataFiles          []string `json:"dataFiles"`
	FuzzSeconds        int      `json:"fuzzSeconds"`
	MaxAttempts        int      `json:"maxAttempts"`
	AgentTimeoutMinute int      `json:"agentTimeoutMinutes"`
	AgentCommand       string   `json:"agentCommand"`
	// Agents は名前つきのコーディングエージェントの起動方法。シェルを通さずに引数の並びで起動するので、Windows でも引用符で困らない
	Agents        map[string]AgentPreset `json:"agents"`
	AgentEnvAllow []string               `json:"agentEnvAllow"`
	// AgentDenyCommands はコーディングエージェントに使わせないコマンド（Copilot のフックと Claude Code の deny で同じものを止める）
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
	// Manager はマネージャー（案を出すだけ。反映は人の承認のあと）
	Manager ManagerConfig `json:"manager"`
	// Integrations は Jira・Bitbucket につなぐ設定（atlassian.go）。接続先とトークンは環境変数で差し替える
	Integrations AtlassianConfig `json:"integrations"`
	// Explore はプロパティベーステスト（画面を手順を決めずに操作して、プロパティが破れないか探す。Playwright）
	Explore ExploreConfig `json:"explore"`
	Watch   WatchConfig   `json:"watch"`
	Browse  BrowseConfig  `json:"browse"`
	Size    SizeConfig    `json:"size"`
	Secrets SecretsConfig `json:"secrets"`
	// GoTestPackages は go test に渡すパッケージ。既定は ./...（ファクトリーの本体がある harness-lab ではファクトリーのテストを外す）
	GoTestPackages []string `json:"goTestPackages"`
	WebDir         string   `json:"webDir"`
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

// AgentPreset はコーディングエージェントを起動する引数の並び。{factory}・{prompt}・{prompt_text}・{evidence} を置き換える。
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

// GateConfig は検証ステージの入れ替え口。skip で組み込みのチェックを外し、extra で自分のチェックを足す。
type GateConfig struct {
	Skip  []string    `json:"skip"`
	Extra []ExtraStep `json:"extra"`
}

// ExtraStep は足すチェック。stages を省くと pr と nightly で回る。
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
	RecordLocally  bool     `json:"recordLocally"`  // 画面を変えたら手元でも record ステージを回す
}

// SensorConfig は自己点検（sensors）がわざと壊す場所と、流す題材のチケット。空の項目はこのサンプルの値になる。
type SensorConfig struct {
	GoTicket    string      `json:"goTicket"`    // モックエージェントで流す Go のチケット（harness/agents/_mock/<id>/ にシナリオ）
	WebTicket   string      `json:"webTicket"`   // モックエージェントで流す画面のチケット
	LabelTicket string      `json:"labelTicket"` // タグを崩してみるチケット（ラベル「AI-着手可」・ステータス「To Do」のもの）
	GoDir       string      `json:"goDir"`       // 壊すファイルを足す Go のパッケージのフォルダ（パッケージ名はフォルダ名）
	GoCall      string      `json:"goCall"`      // そのパッケージの、値とエラーの2つを返す呼び出し（例：ParseSubnet("x")）
	GoBreak     SensorBreak `json:"goBreak"`     // 1文字ずらすと Go のテストが落ちる場所
	WebBreak    SensorBreak `json:"webBreak"`    // 1文字ずらすと画面のテストが落ちる場所
	WebFile     string      `json:"webFile"`     // 見た目を変えたことにする画面のファイル（中に export がある）
	CopyFrom    string      `json:"copyFrom"`    // 写されたことにする Go のファイル（30行以上）
	// ExploreBreak は「決まった手順のテストは通るが、プロパティベーステストではプロパティが破れる」壊し方
	ExploreBreak SensorBreak `json:"exploreBreak"`
	ExploreSays  string      `json:"exploreSays"` // そのとき破れるはずのプロパティの名前
	// LeakBreak は「画面の見た目は変わらないが、操作のたびにイベントリスナーが増える」壊し方（CDP で測るプロパティが発火する）
	LeakBreak SensorBreak `json:"leakBreak"`
}

// SensorBreak は「この文字をこう変えるとテストが落ちる」の1か所。
type SensorBreak struct {
	File string `json:"file"`
	Old  string `json:"old"`
	New  string `json:"new"`
}

func (s SensorConfig) withDefaults() SensorConfig {
	def := func(v *string, d string) {
		if *v == "" {
			*v = d
		}
	}
	def(&s.GoTicket, "T-001")
	def(&s.WebTicket, "T-004")
	def(&s.LabelTicket, "T-002")
	def(&s.GoDir, "app/api/internal/ipplan")
	def(&s.GoCall, `ParseSubnet("x")`)
	if s.GoBreak.File == "" {
		s.GoBreak = SensorBreak{"app/api/internal/ipplan/ipv4.go", "return IPv4(v), nil", "return IPv4(v + 1), nil"}
	}
	if s.WebBreak.File == "" {
		s.WebBreak = SensorBreak{"app/web/src/SubnetView.tsx", " 台`", "台`"}
	}
	def(&s.WebFile, "app/web/src/App.tsx")
	def(&s.CopyFrom, "app/api/internal/ipplan/subnet.go")
	if s.ExploreBreak.File == "" {
		s.ExploreBreak = SensorBreak{"app/web/src/App.tsx", "      setInfo(null);\n", ""}
	}
	def(&s.ExploreSays, "errorOrResultNotBoth")
	if s.LeakBreak.File == "" {
		s.LeakBreak = SensorBreak{"app/web/src/App.tsx", "    e.preventDefault();\n", "    e.preventDefault();\n    window.addEventListener(\"resize\", () => setCidr((c) => c));\n"}
	}
	return s
}

// GoPackage は GoDir のパッケージ名。
func (s SensorConfig) GoPackage() string { return path.Base(s.GoDir) }

func (c *Config) goTestPackages() []string {
	if len(c.GoTestPackages) > 0 {
		return c.GoTestPackages
	}
	return []string{"./..."}
}
