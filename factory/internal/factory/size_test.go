package factory

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFuncSizes(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a.go")
	src := `package a

type T struct{}

func (t *T) Small(a, b int, c string) int { return a + b }

func Branchy(n int) int {
	if n > 0 && n < 10 || n == 99 {
		return 1
	}
	for i := 0; i < n; i++ {
		switch i {
		case 1:
		case 2, 3:
		default:
		}
	}
	f := func() { if true {} }
	f()
	return 0
}
`
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := funcSizes(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("関数は2つのはず: %+v", got)
	}
	if got[0].Name != "T.Small" || got[0].Params != 3 || got[0].Complexity != 1 || got[0].Lines != 1 {
		t.Errorf("Small の数え方が違う: %+v", got[0])
	}
	// 1 + if + && + || + for + case 2つ（default と無名関数の if は数えない）
	if got[1].Complexity != 7 {
		t.Errorf("Branchy の分岐は 7 のはず: %+v", got[1])
	}
}

func TestSecretsFindsTokensWithoutPrintingThem(t *testing.T) {
	fake := "gh" + "p_" + "Ab3Ab3Ab3Ab3Ab3Ab3Ab3Ab3Ab3Ab3Ab3Ab3"
	dir := archRepo(t, map[string]string{
		"config.txt":       "token=" + fake + "\n",
		"examples/key.txt": "-----BEGIN " + "PRIVATE KEY-----\n",
		"ok.txt":           "token=${GITHUB_TOKEN}\n",
	})
	g := &Gate{Root: dir, Config: &Config{Secrets: SecretsConfig{Allow: []string{"examples/**"}}}}
	s := g.secrets()
	if s.OK || len(s.Details) != 1 {
		t.Fatalf("config.txt の1件だけのはず: %+v", s.Details)
	}
	if !strings.Contains(s.Details[0], "config.txt:1") || strings.Contains(s.Details[0], fake) {
		t.Errorf("場所は出し、値は出さないはず: %s", s.Details[0])
	}
}
