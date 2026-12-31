package factory

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// プロパティベーステスト：画面を手順を決めずに操作して、app/web/explore/properties.ts に書いた
// 「どの状態でも成り立つはずのプロパティ」が破れないか探す。E2E は決まった手順を確かめる。こちらは、
// 書いた人が思いつかなかった操作の組み合わせを探す。Playwright だけで動くので、Windows・Mac・Linux のどれでも回る。
// 破れたら、どのプロパティがどんな値で破れたか・直前の操作・最後の画面・くり返し方（シード）を返す。

// ExploreConfig は harness/factory.json の explore。
type ExploreConfig struct {
	// Config はプロパティベーステストの Playwright の設定（webDir から）
	Config string `json:"config"`
	// TimeLimits はステージごとに歩き回る時間（例：20s、3m）
	TimeLimits map[string]string `json:"timeLimits"`
}

func (e ExploreConfig) withDefaults() ExploreConfig {
	if e.Config == "" {
		e.Config = "playwright.explore.config.ts"
	}
	if e.TimeLimits == nil {
		e.TimeLimits = map[string]string{}
	}
	return e
}

var exploreTime = regexp.MustCompile(`^(\d+)([smh])$`)

// seconds はステージの時間（秒）。FACTORY_EXPLORE_TIME があればそれを使う（センサーや手元で短くするため）。
func (e ExploreConfig) seconds(stage string) (int, error) {
	t := os.Getenv("FACTORY_EXPLORE_TIME")
	if t == "" {
		t = e.TimeLimits[stage]
	}
	if t == "" {
		t = "1m"
	}
	m := exploreTime.FindStringSubmatch(t)
	if m == nil {
		return 0, fmt.Errorf("explore の時間は 20s・2m のように書きます: %q", t)
	}
	n, _ := strconv.Atoi(m[1])
	switch m[2] {
	case "m":
		n *= 60
	case "h":
		n *= 3600
	}
	if n <= 0 {
		return 0, fmt.Errorf("explore の時間は1秒以上にします: %q", t)
	}
	return n, nil
}

// exploreResult はプロパティベーステストが添付する結果（explore.spec.ts の explore-result）。
type exploreResult struct {
	OK        bool `json:"ok"`
	Seed      int  `json:"seed"`
	Step      int  `json:"step"`
	Runs      int  `json:"runs"`
	Steps     int  `json:"steps"`
	Violation *struct {
		Property string          `json:"property"`
		Reason   string          `json:"reason"`
		Snapshot json.RawMessage `json:"snapshot"`
	} `json:"violation"`
	Actions []string `json:"actions"`
}

// explore は検証のチェック。stage は時間を選ぶのに使う。dist（画面のビルド）が先にある前提。
func (g *Gate) explore(stage string) *Step {
	ex := g.Config.Explore.withDefaults()
	title := "プロパティベーステスト（画面を歩き回る）"
	if os.Getenv("FACTORY_NO_BROWSER") == "1" {
		return &Step{ID: "explore", Title: title, OK: true, Skipped: true, Summary: "ブラウザなしとして飛ばした（FACTORY_NO_BROWSER）"}
	}
	secs, err := ex.seconds(stage)
	if err != nil {
		return &Step{ID: "explore", Title: title, Summary: err.Error()}
	}
	out := filepath.Join(g.Evidence, "explore")
	_ = os.RemoveAll(out)
	if err := os.MkdirAll(out, 0o755); err != nil {
		return &Step{ID: "explore", Title: title, Summary: err.Error()}
	}
	report := filepath.Join(out, "explore-results.json")
	if st := g.ensureNodeModules(); st != nil {
		return st
	}
	r := Run(g.webDir(), time.Duration(secs+300)*time.Second,
		append(plainEnv(), "EXPLORE_SECONDS="+strconv.Itoa(secs), "EXPLORE_REPORT="+report),
		"npx", "playwright", "test", "-c", ex.Config)
	s := &Step{ID: "explore", Title: title, OK: r.OK(), Seconds: r.Duration.Seconds(), Log: r.Output}
	if !s.OK && strings.Contains(s.Log, "Executable doesn't exist") {
		if os.Getenv("CI") == "true" {
			s.Summary = "ブラウザがありません（CIでは必須）"
			s.Details = []string{"CI で `npx playwright install --with-deps chromium` を先に実行してください"}
			return s
		}
		s.OK, s.Skipped, s.Summary = true, true, "この環境にブラウザがないので飛ばした（CIでは必須）"
		return s
	}
	res, files := readExploreReport(report)
	shots := g.keepExploreFiles(files, out)
	switch {
	case s.OK && res != nil:
		s.Summary = fmt.Sprintf("%d 秒・%d 本・%d 回操作して、プロパティはすべて成り立った", secs, res.Runs, res.Steps)
	case s.OK:
		s.Summary = fmt.Sprintf("%d 秒歩き回って、プロパティはすべて成り立った", secs)
	case res != nil && res.Violation != nil:
		v := res.Violation
		s.Summary = fmt.Sprintf("プロパティが破れた：%s（シード %d の %d ステップ目）", v.Property, res.Seed, res.Step)
		snap := string(v.Snapshot)
		var c bytes.Buffer
		if json.Compact(&c, v.Snapshot) == nil {
			snap = c.String()
		}
		s.Details = append(s.Details, v.Property+"："+v.Reason, "画面の値："+snap, "直前の操作：")
		s.Details = append(s.Details, res.Actions...)
		s.Details = append(s.Details, shots...)
		s.Details = append(s.Details,
			fmt.Sprintf("同じ操作をくり返す（%s で）：EXPLORE_SEED=%d EXPLORE_STEPS=%d npx playwright test -c %s",
				filepath.ToSlash(g.Config.WebDir), res.Seed, res.Step, ex.Config))
	case r.TimedOut:
		s.Summary = "時間切れ"
	default:
		s.Summary = "プロパティベーステストが動かなかった（プロパティの違反ではない）"
		s.Details = grep(s.Log, `(?i)error`, 10)
	}
	return s
}

// readExploreReport は Playwright の JSON の結果から、プロパティベーステストの結果と添付ファイル（最後の画面・トレース）を取り出す。
func readExploreReport(path string) (*exploreResult, map[string]string) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, nil
	}
	var rep struct {
		Suites []struct {
			Specs []struct {
				Tests []struct {
					Results []struct {
						Attachments []struct {
							Name string `json:"name"`
							Path string `json:"path"`
							Body string `json:"body"`
						} `json:"attachments"`
					} `json:"results"`
				} `json:"tests"`
			} `json:"specs"`
		} `json:"suites"`
	}
	if json.Unmarshal(b, &rep) != nil {
		return nil, nil
	}
	var res *exploreResult
	files := map[string]string{}
	for _, su := range rep.Suites {
		for _, sp := range su.Specs {
			for _, t := range sp.Tests {
				for _, r := range t.Results {
					for _, a := range r.Attachments {
						switch {
						case a.Name == "explore-result" && a.Body != "":
							if raw, err := base64.StdEncoding.DecodeString(a.Body); err == nil {
								var x exploreResult
								if json.Unmarshal(raw, &x) == nil {
									res = &x
								}
							}
						case a.Path != "":
							files[a.Name] = a.Path
						}
					}
				}
			}
		}
	}
	return res, files
}

// keepExploreFiles は最後の画面とトレースをエビデンスフォルダに写し、人が見る場所を返す。
func (g *Gate) keepExploreFiles(files map[string]string, out string) []string {
	var lines []string
	for _, k := range []struct{ name, file, say string }{
		{"last-screen", "last.png", "最後の画面"},
		{"explore-trace", "trace.zip", "操作の記録（npx playwright show-trace で1ステップずつ見る）"},
	} {
		src, ok := files[k.name]
		if !ok {
			continue
		}
		if copyFile(src, filepath.Join(out, k.file)) == nil {
			lines = append(lines, fmt.Sprintf("%s：エビデンスの explore/%s", k.say, k.file))
		}
	}
	return lines
}
