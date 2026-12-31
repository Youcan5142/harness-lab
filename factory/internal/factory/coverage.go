package factory

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

// ハーネスのカバレッジ：チェックが黙っているのは「品質がいい」からか「見逃している」からかを、数字で分けるための指標。
// センサーのテスト（sensors）が、わざと壊したものを何件見つけたか（検出率）と、検証のチェックのうち
// 「壊して発火するのを確かめたチェック」がどれだけあるか（チェックのカバレッジ）を出す。発火するか確かめていないチェックは一覧にする。

// sensorAlias は、同じ確かめ方を範囲だけ変えたチェック（smoke は pr の一部）。片方を確かめれば、もう片方も確かめたことにする。
var sensorAlias = map[string]string{"go-test-smoke": "go-test-pr", "web-test-smoke": "web-test-pr"}

// HarnessCoverage は sensors が evidence/_sensors/harness-coverage.json に書く中身。
type HarnessCoverage struct {
	Sabotages    int      `json:"sabotages"`    // わざと壊した数（ファクトリーの止まり方のセンサーも含む）
	Fired        int      `json:"fired"`        // そのうち狙った理由で発火した数
	Skipped      int      `json:"skipped"`      // この環境では確かめられなかった数（ブラウザがない手元など）
	Detection    float64  `json:"detection"`    // 検出率（%）= fired / (sabotages - skipped)
	Steps        int      `json:"steps"`        // 検証のチェックの数（全部のステージを合わせ、重ならないように数える）
	Covered      []string `json:"covered"`      // 壊して発火するのを確かめたチェック
	Uncovered    []string `json:"uncovered"`    // まだ確かめていないチェック
	StepCoverage float64  `json:"stepCoverage"` // チェックのカバレッジ（%）= covered / steps
}

func harnessCoverage(g *Gate, sabotaged map[string]bool, total, fired, skipped int) HarnessCoverage {
	c := HarnessCoverage{Sabotages: total, Fired: fired, Skipped: skipped}
	if n := total - skipped; n > 0 {
		c.Detection = round1(float64(fired) * 100 / float64(n))
	}
	seen := map[string]bool{}
	for _, stage := range Stages {
		for _, id := range g.StepIDs(stage) {
			if seen[id] {
				continue
			}
			seen[id] = true
			key := id
			if a, ok := sensorAlias[id]; ok {
				key = a
			}
			if sabotaged[key] {
				c.Covered = append(c.Covered, id)
			} else {
				c.Uncovered = append(c.Uncovered, id)
			}
		}
	}
	sort.Strings(c.Covered)
	sort.Strings(c.Uncovered)
	c.Steps = len(seen)
	if c.Steps > 0 {
		c.StepCoverage = round1(float64(len(c.Covered)) * 100 / float64(c.Steps))
	}
	return c
}

func round1(f float64) float64 { return float64(int(f*10+0.5)) / 10 }

func (c HarnessCoverage) String() string {
	s := fmt.Sprintf("ハーネスのカバレッジ：検出率 %.1f%%（%d/%d 件）、チェックのカバレッジ %.1f%%（%d/%d チェック）",
		c.Detection, c.Fired, c.Sabotages-c.Skipped, c.StepCoverage, len(c.Covered), c.Steps)
	if len(c.Uncovered) > 0 {
		s += fmt.Sprintf("\n  まだ壊して確かめていないチェック：%v", c.Uncovered)
	}
	return s
}

// coverageTrend は前回の結果と比べた一言を返し、今回の結果を履歴（1行1回の JSON）に足す。
// チェックの数字が上がっているか下がっているかを、回すたびに見えるようにする（Fowler のサイトの記事の「センサーの履歴」）。
func coverageTrend(path string, now HarnessCoverage) string {
	var prev *HarnessCoverage
	if b, err := os.ReadFile(path); err == nil {
		lines := strings.Split(strings.TrimSpace(string(b)), "\n")
		var p struct {
			HarnessCoverage
			At string `json:"at"`
		}
		if json.Unmarshal([]byte(lines[len(lines)-1]), &p) == nil {
			prev = &p.HarnessCoverage
		}
	}
	rec, _ := json.Marshal(struct {
		HarnessCoverage
		At string `json:"at"`
	}{now, time.Now().Format(time.RFC3339)})
	if f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
		_, _ = f.Write(append(rec, '\n'))
		_ = f.Close()
	}
	if prev == nil {
		return "（初回。次からは前回と比べる）"
	}
	return fmt.Sprintf("（前回と比べて 検出率 %+.1f、チェックのカバレッジ %+.1f、確かめていないチェック %+d）",
		now.Detection-prev.Detection, now.StepCoverage-prev.StepCoverage, len(now.Uncovered)-len(prev.Uncovered))
}
