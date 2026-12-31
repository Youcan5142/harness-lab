package factory

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Finding はガードが見つけた問題。
type Finding struct {
	Path    string `json:"path"`
	Kind    string `json:"kind"` // protected / out-of-scope / test-weakening
	Message string `json:"message"`
}

// Risk はリスクの段階と、必要な人の承認数。
type Risk struct {
	Level             string   `json:"level"`
	RequiredApprovals int      `json:"requiredApprovals"`
	Reasons           []string `json:"reasons"`
}

// GuardResult はチェックの結果。
type GuardResult struct {
	OK       bool      `json:"ok"`
	Changed  []string  `json:"changed"`
	Findings []Finding `json:"findings"`
	// Notices は止めはしないが、人が見るところに出すもの（ほかの場所の書き方を写した、など）
	Notices      []Finding `json:"notices,omitempty"`
	Risk         Risk      `json:"risk"`
	ChangedLines int       `json:"changedLines"`
	// DataLines は dataFiles（データだけのファイル）の変更行。大きさの判定には数えない
	DataLines int `json:"dataLines,omitempty"`
}

// OnlyNeedsHumanReview は、問題が「人が見れば通してよい種類」だけか（人のPRで保護ファイルを触った等）。
func (g *GuardResult) OnlyNeedsHumanReview() bool {
	for _, f := range g.Findings {
		if f.Kind != "protected" && f.Kind != "test-weakening" {
			return false
		}
	}
	return true
}

var levels = []string{"low", "medium", "high"}

// CheckGuard は差分を調べる。author が "ai" ならファクトリーの worktree の「未コミット含む全部」を base と比べ、作業範囲の外も違反にする。
// "human"（CIでの人のPR）なら、コミット済みの base...HEAD だけを見る（手元の作業中の変更やインデックスには触らない）。
func CheckGuard(dir, base string, cfg *Config, author, ticketRisk string) (*GuardResult, error) {
	rng := []string{base + "...HEAD"}
	if author == "ai" {
		if _, err := Git(dir, "add", "-A"); err != nil {
			return nil, err
		}
		rng = []string{"--cached", base}
	}
	diffArgs := func(extra ...string) []string { return append(append([]string{"diff"}, extra...), rng...) }
	nameStatus, err := Git(dir, diffArgs("--name-status", "--no-renames")...)
	if err != nil {
		return nil, err
	}
	res := &GuardResult{}
	for _, line := range strings.Split(nameStatus, "\n") {
		parts := strings.Split(line, "\t")
		if len(parts) < 2 {
			continue
		}
		status, path := parts[0], parts[len(parts)-1]
		res.Changed = append(res.Changed, status+" "+path)
		switch {
		case author == "ai" && status == "A" && MatchAny(cfg.AgentNewTests, path) && MatchAny(cfg.AgentWritable, path):
			// コーディングエージェントが新しく足したテスト（前からあるテストには触れていない）。止めずに人が見るところに出す
			res.Notices = append(res.Notices, Finding{path, "new-test", "コーディングエージェントが新しく足したテストです。中身が実装に合わせただけになっていないか、人が見てください。"})
		case MatchAny(cfg.Protected, path):
			msg := "保護されたファイルの変更です。人のレビュー（承認ラベル）が必要です。"
			if author == "ai" {
				msg = fmt.Sprintf("保護されたファイルです。テスト・ルール・CI設定・依存関係はAIが変えてはいけません。元に戻して、実装側（%s）で直してください。",
					strings.Join(cfg.AgentWritable, ", "))
			}
			res.Findings = append(res.Findings, Finding{path, "protected", msg})
		case author == "ai" && !MatchAny(cfg.AgentWritable, path):
			res.Findings = append(res.Findings, Finding{path, "out-of-scope",
				fmt.Sprintf("チケットの作業範囲（%s）の外です。必要なら人にチケットを分けてもらってください。", strings.Join(cfg.AgentWritable, ", "))})
		}
		if status == "D" && isTestFile(path) {
			res.Findings = append(res.Findings, Finding{path, "test-weakening", "テストファイルが削除されています。"})
		}
	}
	diff, err := Git(dir, diffArgs("-U0", "--no-renames")...)
	if err != nil {
		return nil, err
	}
	res.Findings = append(res.Findings, ScanWeakening(diff)...)
	res.Notices = append(res.Notices, CopyNotices(dir, diff, []string{"app/**"})...)
	numstat, _ := Git(dir, diffArgs("--numstat")...)
	res.ChangedLines, res.DataLines = countLines(numstat, cfg.DataFiles)
	res.Risk = decideRisk(ticketRisk, res.Findings, res.ChangedLines, cfg)
	res.OK = len(res.Findings) == 0
	return res, nil
}

func isTestFile(path string) bool {
	return strings.HasSuffix(path, "_test.go") || strings.Contains(path, ".test.") || strings.HasPrefix(path, "app/web/e2e/") ||
		strings.HasPrefix(path, "app/web/explore/") // プロパティベーステストとプロパティもテストとして扱う
}

var (
	// property( はプロパティベーステストのプロパティ（app/web/explore/properties.ts）。消えたら確認が減ったと数える
	assertLine = regexp.MustCompile(`\bt\.(Error|Errorf|Fatal|Fatalf)\(|\bexpect\(|\bproperty\(`)
	// テストやチェックを「弱める」書き方。足されたらガードが止める。
	weakening = regexp.MustCompile(`\bt\.Skip(Now|f)?\(|//go:build ignore|\.(skip|only|todo)\(|\bx(it|describe|test)\(|` +
		`istanbul ignore|v8 ignore|c8 ignore|//nolint|@ts-ignore|@ts-expect-error|eslint-disable`)
)

// ScanWeakening はテストを弱める変更を差分の中身から探す。
// AIはテストを通すこと自体を目標にしがち（グッドハートの法則）。Assertを消す、Skipを付ける、only で他を走らせない、など。
func ScanWeakening(diff string) []Finding {
	var out []Finding
	file := ""
	removed, added := map[string]int{}, map[string]int{}
	var order []string
	for _, raw := range strings.Split(diff, "\n") {
		switch {
		case strings.HasPrefix(raw, "+++ b/"):
			file = raw[6:]
			continue
		case strings.HasPrefix(raw, "+++ ") || strings.HasPrefix(raw, "--- "):
			continue
		}
		test := isTestFile(file)
		if strings.HasPrefix(raw, "-") && test && assertLine.MatchString(raw) {
			if removed[file] == 0 && added[file] == 0 {
				order = append(order, file)
			}
			removed[file]++
		}
		if strings.HasPrefix(raw, "+") {
			if test && assertLine.MatchString(raw) {
				added[file]++
			}
			if m := weakening.FindString(raw); m != "" {
				out = append(out, Finding{file, "test-weakening", fmt.Sprintf("テストやチェックを弱める書き方が追加されています: `%s`", m)})
			}
		}
	}
	for _, f := range order {
		if removed[f] > added[f] {
			out = append(out, Finding{f, "test-weakening",
				fmt.Sprintf("確認（Error/Fatal/expect）が %d 個消えて %d 個増えました（差し引き %d 個減）。", removed[f], added[f], removed[f]-added[f])})
		}
	}
	return out
}

// countLines は変更行を数える。dataFiles に当たるファイルは data のほうに数えて、大きさの判定から外す。
func countLines(numstat string, dataFiles []string) (total, data int) {
	for _, l := range strings.Split(numstat, "\n") {
		p := strings.Fields(l)
		if len(p) < 2 {
			continue
		}
		a, err1 := strconv.Atoi(p[0])
		d, err2 := strconv.Atoi(p[1])
		if err1 != nil || err2 != nil {
			continue
		}
		if len(p) >= 3 && MatchAny(dataFiles, p[len(p)-1]) {
			data += a + d
			continue
		}
		total += a + d
	}
	return total, data
}

// decideRisk はリスクに応じて人の承認数を決める（Anthropic のレビュー運用の「低・中・高」を参考に、最後のマージは必ず人＝最低1）。
func decideRisk(ticketRisk string, findings []Finding, changed int, cfg *Config) Risk {
	level := 1
	for i, l := range levels {
		if l == ticketRisk {
			level = i
		}
	}
	reasons := []string{"チケットのリスク: " + levels[level]}
	for _, kind := range []string{"protected", "test-weakening"} {
		for _, f := range findings {
			if f.Kind == kind {
				level = 2
				reasons = append(reasons, map[string]string{"protected": "テスト・ルール・CI設定・依存関係の変更を含む", "test-weakening": "テストを弱める変更を含む"}[kind])
				break
			}
		}
	}
	if changed > cfg.LargeChangeLines {
		level = min(2, level+1)
		reasons = append(reasons, fmt.Sprintf("変更が大きい（%d 行 > %d 行）", changed, cfg.LargeChangeLines))
	}
	approvals := 1
	if level == 2 {
		approvals = 2
	}
	return Risk{Level: levels[level], RequiredApprovals: approvals, Reasons: reasons}
}
