package factory

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExploreSeconds(t *testing.T) {
	ex := ExploreConfig{TimeLimits: map[string]string{"record": "20s", "nightly": "3m"}}.withDefaults()
	t.Setenv("FACTORY_EXPLORE_TIME", "")
	for stage, want := range map[string]int{"record": 20, "nightly": 180, "explore": 60} {
		if got, err := ex.seconds(stage); err != nil || got != want {
			t.Fatalf("%s の時間は %d 秒のはず: %d %v", stage, want, got, err)
		}
	}
	t.Setenv("FACTORY_EXPLORE_TIME", "1h")
	if got, _ := ex.seconds("record"); got != 3600 {
		t.Fatalf("FACTORY_EXPLORE_TIME を優先するはず: %d", got)
	}
	for _, bad := range []string{"20", "1 m", "-5s", "5sec", "0s"} {
		t.Setenv("FACTORY_EXPLORE_TIME", bad)
		if _, err := ex.seconds("record"); err == nil {
			t.Fatalf("%q は時間として受け付けないはず", bad)
		}
	}
	if ex.Config != "playwright.explore.config.ts" {
		t.Fatalf("既定の設定ファイルがおかしい: %q", ex.Config)
	}
}

func TestReadExploreReport(t *testing.T) {
	body := base64.StdEncoding.EncodeToString([]byte(`{"ok":false,"seed":42,"step":4,"runs":1,"steps":4,` +
		`"violation":{"property":"errorOrResultNotBoth","reason":"エラーと結果の表が同時に出ている","snapshot":{"alert":"x"}},` +
		`"actions":["1. 「調べる」を押す"]}`))
	rep := `{"suites":[{"specs":[{"tests":[{"results":[{"attachments":[` +
		`{"name":"explore-result","contentType":"application/json","body":"` + body + `"},` +
		`{"name":"last-screen","path":"/tmp/x/last.png"},{"name":"explore-trace","path":"/tmp/x/t.zip"}]}]}]}]}]}`
	p := filepath.Join(t.TempDir(), "r.json")
	if err := os.WriteFile(p, []byte(rep), 0o644); err != nil {
		t.Fatal(err)
	}
	res, files := readExploreReport(p)
	if res == nil || res.Violation == nil || res.Violation.Property != "errorOrResultNotBoth" || res.Seed != 42 || res.Step != 4 {
		t.Fatalf("結果を読めていない: %+v", res)
	}
	if !strings.Contains(string(res.Violation.Snapshot), `"alert"`) || len(res.Actions) != 1 {
		t.Fatalf("画面の値と操作を読めていない: %+v", res)
	}
	if files["last-screen"] != "/tmp/x/last.png" || files["explore-trace"] != "/tmp/x/t.zip" {
		t.Fatalf("添付ファイルを読めていない: %v", files)
	}
	if r, f := readExploreReport(filepath.Join(t.TempDir(), "none.json")); r != nil || f != nil {
		t.Fatal("ないファイルからは何も作らない")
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
	a := &Step{ID: "explore", Details: []string{"errorOrResultNotBoth：x", "at 00:00.508", "count: 254 台"}}
	b := &Step{ID: "explore", Details: []string{"errorOrResultNotBoth：x", "at 00:01.093", "count: 254 台"}}
	if Signature(a) != Signature(b) {
		t.Fatalf("経過時間だけ違う失敗は同じ指紋のはず:\n%s\n%s", Signature(a), Signature(b))
	}
	c := &Step{ID: "explore", Details: []string{"countMatchesRange：x", "at 00:00.508", "count: 254 台"}}
	if Signature(a) == Signature(c) {
		t.Fatal("破れたプロパティが違えば、違う指紋のはず")
	}
}

func TestGuardCountsRemovedExploreProperties(t *testing.T) {
	diff := strings.Join([]string{
		"--- a/app/web/explore/properties.ts",
		"+++ b/app/web/explore/properties.ts",
		`-  property("countMatchesRange", (s) =>`,
		"+  // 消した",
	}, "\n")
	got := ScanWeakening(diff)
	if len(got) != 1 || got[0].Kind != "test-weakening" || got[0].Path != "app/web/explore/properties.ts" {
		t.Fatalf("プロパティを消したら弱体化として見つけるはず: %+v", got)
	}
	diff = strings.Join([]string{
		"+++ b/app/web/explore/properties.ts",
		`-  property("a", (s) => (s.alert ? null : "x")),`,
		`+  property("a", (s) => (s.alert !== null ? null : "x")),`,
	}, "\n")
	if got := ScanWeakening(diff); len(got) != 0 {
		t.Fatalf("書き直しは止めないはず: %+v", got)
	}
	if !isTestFile("app/web/explore/cidrs.json") || isTestFile("app/web/src/App.tsx") {
		t.Fatal("explore のフォルダはテスト扱い、画面のコードはテストではない")
	}
}
