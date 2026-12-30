package factory

import (
	"strings"
	"testing"
)

func TestExploreViolations(t *testing.T) {
	log := strings.Join([]string{
		"00:00.000 enterCidr(\"a.b.c.d/24\")",
		"00:00.041 submit()",
		"",
		"errorOrResultNotBoth was violated:",
		"",
		"as of 00:00.000, it should always be the case that:",
		"table =",
		"  cidr: 192.168.10.0/24",
		"",
		"countMatchesRange was violated:",
		"count = 3",
		"",
		"Test finished, finding 2 violations!",
		"Inspect the test results using:",
		"  bombadil browser inspect '/tmp/x'",
	}, "\n")
	v := violations(log)
	if len(v) != 2 {
		t.Fatalf("違反は2つのはず: %d 個 %v", len(v), v)
	}
	if v[0].name != "errorOrResultNotBoth" || v[1].name != "countMatchesRange" {
		t.Fatalf("性質の名前が違う: %q %q", v[0].name, v[1].name)
	}
	got := strings.Join(v[0].lines, "\n")
	if !strings.Contains(got, "cidr: 192.168.10.0/24") || strings.Contains(got, "countMatchesRange") {
		t.Fatalf("1つ目の違反の行がおかしい:\n%s", got)
	}
	if strings.Contains(strings.Join(v[1].lines, "\n"), "Inspect") {
		t.Fatalf("「Test finished」より後ろは違反の行に入れない: %v", v[1].lines)
	}
	if len(violations("00:00.000 submit()\nTest finished after time limit!")) != 0 {
		t.Fatal("違反がない出力から違反を作らない")
	}
}

func TestExploreTimeLimit(t *testing.T) {
	ex := ExploreConfig{TimeLimits: map[string]string{"record": "20s"}}.withDefaults()
	t.Setenv("FACTORY_EXPLORE_TIME", "")
	if got, err := ex.timeLimit("record"); err != nil || got != "20s" {
		t.Fatalf("段の時間を使うはず: %q %v", got, err)
	}
	if got, _ := ex.timeLimit("nightly"); got != "1m" {
		t.Fatalf("書いていない段は 1m のはず: %q", got)
	}
	t.Setenv("FACTORY_EXPLORE_TIME", "5s")
	if got, _ := ex.timeLimit("record"); got != "5s" {
		t.Fatalf("FACTORY_EXPLORE_TIME を優先するはず: %q", got)
	}
	for _, bad := range []string{"20", "1 m", "-5s", "5sec"} {
		t.Setenv("FACTORY_EXPLORE_TIME", bad)
		if _, err := ex.timeLimit("record"); err == nil {
			t.Fatalf("%q は時間として受け付けないはず", bad)
		}
	}
	if ex.Dir != "app/web/explore" || ex.Port != 8098 || ex.Health != "/api/health" {
		t.Fatalf("既定値がおかしい: %+v", ex)
	}
}

func TestExploreSkipsWithoutBrowser(t *testing.T) {
	t.Setenv("FACTORY_NO_BROWSER", "1")
	g := &Gate{Root: t.TempDir(), Config: &Config{WebDir: "app/web"}, Evidence: t.TempDir()}
	s := g.explore("nightly")
	if !s.OK || !s.Skipped {
		t.Fatalf("ブラウザなしなら飛ばすはず: %+v", s)
	}
}

func TestExploreSignatureIgnoresElapsedTime(t *testing.T) {
	a := &Step{ID: "explore", Details: []string{"errorOrResultNotBoth was violated:", "however at 00:00.508:", "count: 254 台"}}
	b := &Step{ID: "explore", Details: []string{"errorOrResultNotBoth was violated:", "however at 00:01.093:", "count: 254 台"}}
	if Signature(a) != Signature(b) {
		t.Fatalf("経過時間だけ違う失敗は同じ指紋のはず:\n%s\n%s", Signature(a), Signature(b))
	}
	c := &Step{ID: "explore", Details: []string{"countMatchesRange was violated:", "however at 00:00.508:", "count: 254 台"}}
	if Signature(a) == Signature(c) {
		t.Fatal("破れた性質が違えば、違う指紋のはず")
	}
}

func TestGuardCountsRemovedExploreProperties(t *testing.T) {
	diff := strings.Join([]string{
		"--- a/app/web/explore/spec.ts",
		"+++ b/app/web/explore/spec.ts",
		"-export const countMatchesRange = always(() => {",
		"+const unused = 1;",
	}, "\n")
	got := ScanWeakening(diff)
	if len(got) != 1 || got[0].Kind != "test-weakening" || got[0].Path != "app/web/explore/spec.ts" {
		t.Fatalf("性質を消したら弱体化として見つけるはず: %+v", got)
	}
	// 同じ数だけ書き直すのは弱体化ではない
	diff = strings.Join([]string{
		"+++ b/app/web/explore/spec.ts",
		"-export const a = always(() => x.current < 5);",
		"+export const a = always(() => x.current <= 5);",
	}, "\n")
	if got := ScanWeakening(diff); len(got) != 0 {
		t.Fatalf("書き直しは止めないはず: %+v", got)
	}
	if !isTestFile("app/web/explore/cidrs.json") || isTestFile("app/web/src/App.tsx") {
		t.Fatal("explore のフォルダはテスト扱い、画面のコードはテストではない")
	}
}
