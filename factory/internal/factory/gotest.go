package factory

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func jsonUnmarshal(b []byte, v any) error { return json.Unmarshal(b, v) }

type testEvent struct {
	Action  string
	Package string
	Test    string
	Output  string
}

// parseGoTestJSON は `go test -json` の出力から、落ちたテストと理由（ファイル:行と got/want）を抜き出す。
func parseGoTestJSON(out string) (failed []string, passed int) {
	outputs := map[string][]string{}
	sc := bufio.NewScanner(strings.NewReader(out))
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		var e testEvent
		if json.Unmarshal(sc.Bytes(), &e) != nil {
			continue
		}
		key := e.Package + " " + e.Test
		switch e.Action {
		case "output":
			l := strings.TrimRight(e.Output, "\n")
			if t := strings.TrimSpace(l); t != "" && !strings.HasPrefix(t, "=== ") && !strings.HasPrefix(t, "--- ") &&
				!strings.HasPrefix(t, "FAIL") && !strings.HasPrefix(t, "PASS") && !strings.HasPrefix(t, "ok ") && !strings.HasPrefix(t, "coverage:") {
				outputs[key] = append(outputs[key], t)
			}
		case "pass":
			if e.Test != "" {
				passed++
			}
		case "fail":
			if e.Test != "" {
				msg := outputs[key]
				if len(msg) > 4 {
					msg = msg[:4]
				}
				failed = append(failed, fmt.Sprintf("FAILED %s: %s", e.Test, strings.Join(msg, " / ")))
			} else if len(outputs[key]) > 0 && !hasTestFailure(failed, outputs[key]) {
				// テスト以前に落ちた（コンパイルエラーなど）
				for _, l := range outputs[key] {
					if regexp.MustCompile(`\.go:\d+`).MatchString(l) {
						failed = append(failed, "BUILD "+e.Package+": "+l)
					}
				}
			}
		}
	}
	return failed, passed
}

func hasTestFailure(failed, lines []string) bool { return len(failed) > 0 && len(lines) == 0 }

func (g *Gate) goTest(label, run string, coverage bool) *Step {
	start := time.Now()
	s := &Step{ID: "go-test-" + label, Title: "Goのテスト（" + label + "）"}
	args := []string{"test", "-json", "-count=1"}
	if run != "" {
		args = append(args, "-run", run)
	}
	profile := filepath.Join(g.Evidence, "go-cover-"+label+".out")
	if coverage {
		args = append(args, "-coverprofile="+profile, "-coverpkg="+g.Config.Coverage.GoPackages)
		s.Title = "Goのテスト＋カバレッジ（" + label + "）"
	}
	args = append(args, g.Config.goTestPackages()...)
	r := Run(g.Root, 10*time.Minute, nil, "go", args...)
	s.Log = r.Output
	failed, passed := parseGoTestJSON(r.Output)
	s.Details = failed
	s.OK = r.OK()
	s.Summary = fmt.Sprintf("成功 %d / 失敗 %d", passed, len(failed))
	if s.OK && coverage {
		pct, err := goCoverage(g.Root, profile)
		if err != nil {
			s.OK = false
			s.Summary += "、カバレッジを読めません"
		} else {
			s.OK = pct >= g.Config.Coverage.GoMinPercent
			s.Summary += fmt.Sprintf("、命令カバレッジ %.1f%%（基準 %.0f%%）", pct, g.Config.Coverage.GoMinPercent)
			if !s.OK {
				s.Details = append(s.Details, "カバレッジ: "+s.Summary)
			}
		}
	}
	s.Seconds = time.Since(start).Seconds()
	return s
}

func goCoverage(root, profile string) (float64, error) {
	r := Run(root, time.Minute, nil, "go", "tool", "cover", "-func="+profile)
	if !r.OK() {
		return 0, fmt.Errorf("%s", r.Output)
	}
	m := regexp.MustCompile(`total:\s+\(statements\)\s+([\d.]+)%`).FindStringSubmatch(r.Output)
	if m == nil {
		return 0, fmt.Errorf("total がありません")
	}
	return strconv.ParseFloat(m[1], 64)
}

// goFuzz は Fuzz で始まるテストを、それぞれ決まった秒数だけランダムな入力で叩く。
func (g *Gate) goFuzz() *Step {
	start := time.Now()
	s := &Step{ID: "go-fuzz", Title: "ファズテスト（ランダム入力）", OK: true}
	list := Run(g.Root, 5*time.Minute, nil, "go", "test", "-list", "^Fuzz", "./app/...")
	// `go test -list` は「関数名…」のあとに「ok パッケージ名」を出すので、たまった名前をそのパッケージで回す
	var pending []string
	count := 0
	for _, l := range strings.Split(list.Output, "\n") {
		l = strings.TrimSpace(l)
		switch {
		case strings.HasPrefix(l, "Fuzz"):
			pending = append(pending, l)
		case strings.HasPrefix(l, "ok"):
			f := strings.Fields(l)
			for _, name := range pending {
				r := Run(g.Root, time.Duration(g.Config.FuzzSeconds+120)*time.Second, nil, "go", "test", "-run", "^$",
					"-fuzz", "^"+name+"$", "-fuzztime", fmt.Sprintf("%ds", g.Config.FuzzSeconds), f[1])
				count++
				s.Log += r.Output
				if !r.OK() {
					s.OK = false
					s.Details = append(s.Details, grep(r.Output, `Failing input|_test\.go:\d+|testdata`, 6)...)
				}
			}
			pending = nil
		}
	}
	s.Seconds = time.Since(start).Seconds()
	s.Summary = summary(s, fmt.Sprintf("%d 個 × %d 秒、壊れる入力なし", count, g.Config.FuzzSeconds), "壊れる入力が見つかりました（testdata/fuzz に保存）")
	return s
}

// goMutation は gremlins で「わざと壊したコード」にテストが気づくかを数える。
// カバレッジは「その行が動いた」しか分からないが、こちらは「テストが結果を確かめたか」が分かる。
func (g *Gate) goMutation() *Step {
	return g.mutationRun("go-mutation", "ミューテーションテスト（gremlins）", "mutation-go.json", g.Config.Mutation.GoPackages, "")
}

// mutationRun は gremlins を流す。diff が空でなければ、その起点から変わった行だけを試す（チケットごとの確かめ）。
// dataFiles（データだけのファイル）は外す。座標や表の数字を変えても「テストが弱い」ことにはならないので。
func (g *Gate) mutationRun(id, title, report string, pkgs []string, diff string) *Step {
	start := time.Now()
	s := &Step{ID: id, Title: title}
	out := filepath.Join(g.Evidence, report)
	_ = os.MkdirAll(g.Evidence, 0o755)
	name, args, err := goTool(g.Root, "gremlins")
	if err != nil {
		s.Summary, s.Seconds = err.Error(), time.Since(start).Seconds()
		return s
	}
	args = append(args, "unleash", "--output", out)
	for _, d := range g.Config.DataFiles {
		args = append(args, "--exclude-files", globRegexp(d))
	}
	if diff != "" {
		args = append(args, "--diff", diff)
	}
	args = append(args, pkgs...)
	r := Run(g.Root, 30*time.Minute, nil, name, args...)
	s.Log = r.Output
	if diff != "" && (r.Code == 20 || strings.Contains(r.Output, "no mutant")) {
		s.OK, s.Summary, s.Seconds = true, "変わった行に試せる変異はない", time.Since(start).Seconds()
		return s
	}
	var rep struct {
		Efficacy float64 `json:"test_efficacy"`
		Killed   int     `json:"mutants_killed"`
		Lived    int     `json:"mutants_lived"`
		Files    []struct {
			FileName  string `json:"file_name"`
			Mutations []struct {
				Type, Status, Original, Mutated string
				Line                            int
			} `json:"mutations"`
		} `json:"files"`
	}
	b, err := os.ReadFile(out)
	if err != nil || json.Unmarshal(b, &rep) != nil {
		s.Summary = "レポートを読めません"
		s.Details = grep(r.Output, ".", 10)
		s.Seconds = time.Since(start).Seconds()
		return s
	}
	for _, f := range rep.Files {
		for _, m := range f.Mutations {
			if m.Status == "LIVED" {
				s.Details = append(s.Details, fmt.Sprintf("生き残り %s:%d %s: `%s` → `%s`", filepath.Base(f.FileName), m.Line, m.Type,
					strings.TrimSpace(m.Original), strings.TrimSpace(m.Mutated)))
			}
		}
	}
	if rep.Killed+rep.Lived == 0 {
		s.OK, s.Summary, s.Seconds = r.OK(), "試せる変異はない", time.Since(start).Seconds()
		return s
	}
	s.OK = r.OK() && rep.Efficacy >= g.Config.Mutation.GoMinEfficacy
	s.Summary = fmt.Sprintf("有効率 %.1f%%（基準 %.0f%%）、生き残り %d", rep.Efficacy, g.Config.Mutation.GoMinEfficacy, rep.Lived)
	s.Seconds = time.Since(start).Seconds()
	return s
}

// globRegexp は dataFiles の書き方（** と *）を gremlins の --exclude-files に渡す正規表現にする。
func globRegexp(glob string) string {
	var b strings.Builder
	for i := 0; i < len(glob); i++ {
		switch {
		case strings.HasPrefix(glob[i:], "**/"):
			b.WriteString("(.*/)?")
			i += 2
		case strings.HasPrefix(glob[i:], "**"):
			b.WriteString(".*")
			i++
		case glob[i] == '*':
			b.WriteString("[^/]*")
		default:
			b.WriteString(regexp.QuoteMeta(glob[i : i+1]))
		}
	}
	return b.String() + "$"
}
