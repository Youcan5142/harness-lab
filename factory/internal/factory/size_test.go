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

// 見逃しの一覧（allow）はラチェット：載っている関数は通すが、上限の中に収まったら「一覧から消す」と落とす。
func TestSizeAllowIsARatchet(t *testing.T) {
	root := emptyGitRepo(t)
	long := "package a\n\nfunc Long() int {\n" + strings.Repeat("\t_ = 1\n", 70) + "\treturn 0\n}\n\nfunc Short() int { return 1 }\n"
	if err := os.WriteFile(filepath.Join(root, "a.go"), []byte(long), 0o644); err != nil {
		t.Fatal(err)
	}
	run := func(allow ...string) *Step {
		g := &Gate{Root: root, Config: &Config{Size: SizeConfig{Files: []string{"**/*.go"}, Except: []string{"x"}, Allow: allow}}}
		return g.goSize()
	}
	if s := run(); s.OK {
		t.Fatalf("一覧なしなら Long で落ちるはず: %s", s.Summary)
	}
	if s := run("a.go:Long"); !s.OK || !strings.Contains(s.Summary, "借り 1 個") {
		t.Fatalf("一覧に載っていれば通るはず: %s %v", s.Summary, s.Details)
	}
	if s := run("a.go:Long", "a.go:Short"); s.OK || !strings.Contains(strings.Join(s.Details, "\n"), "a.go:Short はもう上限の中") {
		t.Fatalf("上限の中の関数が一覧に残っていたら落ちるはず: %s %v", s.Summary, s.Details)
	}
}
