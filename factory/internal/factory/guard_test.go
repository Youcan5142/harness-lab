package factory

import (
	"strings"
	"testing"
)

func TestScanWeakeningFindsRemovedAssertsAndSkips(t *testing.T) {
	diff := strings.Join([]string{
		"diff --git a/app/x/a_test.go b/app/x/a_test.go",
		"--- a/app/x/a_test.go",
		"+++ b/app/x/a_test.go",
		"-\t\tt.Errorf(\"got %v\", got)",
		"-\t\tt.Fatal(\"boom\")",
		"+\tt.Skip(\"あとで\")",
		"diff --git a/app/web/src/A.test.tsx b/app/web/src/A.test.tsx",
		"+++ b/app/web/src/A.test.tsx",
		"+  it.only(\"これだけ\", () => {",
		"diff --git a/app/api/internal/x/x.go b/app/api/internal/x/x.go",
		"+++ b/app/api/internal/x/x.go",
		"+\treturn v //nolint",
	}, "\n")
	got := ScanWeakening(diff)
	var kinds []string
	for _, f := range got {
		kinds = append(kinds, f.Path+" "+f.Message)
	}
	text := strings.Join(kinds, "\n")
	for _, want := range []string{"t.Skip(", ".only(", "//nolint", "差し引き 2 個減"} {
		if !strings.Contains(text, want) {
			t.Errorf("%q が見つかっていない:\n%s", want, text)
		}
	}
}

func TestScanWeakeningAllowsReplacingAsserts(t *testing.T) {
	diff := "+++ b/app/x/a_test.go\n-\tt.Errorf(\"old\")\n+\tt.Errorf(\"new %v\", x)\n"
	if got := ScanWeakening(diff); len(got) != 0 {
		t.Errorf("言い換えは弱体化ではない: %+v", got)
	}
}

func TestDecideRisk(t *testing.T) {
	cfg := &Config{LargeChangeLines: 100}
	if r := decideRisk("low", nil, 10, cfg); r.Level != "low" || r.RequiredApprovals != 1 {
		t.Errorf("小さい変更は low・承認1: %+v", r)
	}
	if r := decideRisk("low", nil, 500, cfg); r.Level != "medium" {
		t.Errorf("大きい変更は1段階上がる: %+v", r)
	}
	if r := decideRisk("medium", []Finding{{Kind: "protected"}}, 1, cfg); r.Level != "high" || r.RequiredApprovals != 2 {
		t.Errorf("保護ファイルを触ると high・承認2: %+v", r)
	}
}

func TestSignatureIgnoresTimesAndPaths(t *testing.T) {
	a := &Step{ID: "go-test-pr", Details: []string{"FAILED TestX: /tmp/a/b/x_test.go:10: got 1 (0.01s)"}}
	b := &Step{ID: "go-test-pr", Details: []string{"FAILED TestX: /home/c/x_test.go:10: got 1 (0.53s)"}}
	if Signature(a) != Signature(b) {
		t.Errorf("同じ失敗は同じ指紋になるべき:\n%s\n%s", Signature(a), Signature(b))
	}
}

func TestParseGoTestJSON(t *testing.T) {
	out := `{"Action":"run","Package":"p","Test":"TestA"}
{"Action":"output","Package":"p","Test":"TestA","Output":"=== RUN   TestA\n"}
{"Action":"output","Package":"p","Test":"TestA","Output":"    a_test.go:9: got 2, want 3\n"}
{"Action":"fail","Package":"p","Test":"TestA"}
{"Action":"pass","Package":"p","Test":"TestB"}
`
	failed, passed := parseGoTestJSON(out)
	if passed != 1 || len(failed) != 1 || !strings.Contains(failed[0], "a_test.go:9: got 2, want 3") {
		t.Errorf("failed=%v passed=%d", failed, passed)
	}
}
