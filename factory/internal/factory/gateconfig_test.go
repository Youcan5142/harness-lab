package factory

import (
	"runtime"
	"testing"
)

func TestGateSkipAndExtra(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("sh を使う例なので Windows では飛ばす")
	}
	root := t.TempDir()
	cfg := &Config{Gate: GateConfig{
		Skip: []string{"go-*", "banned", "arch", "secrets", "web-*"},
		Extra: []ExtraStep{
			{ID: "ok-step", Title: "通るチェック", Stages: []string{"smoke"}, Args: []string{"node", "-e", "console.log('fine')"}},
			{ID: "pr-only", Title: "prだけ", Args: []string{"node", "-e", "process.exit(1)"}},
		},
	}}
	g := &Gate{Root: root, Config: cfg, Evidence: t.TempDir(), Quiet: true}
	res, err := g.Run("smoke")
	if err != nil {
		t.Fatal(err)
	}
	if !res.OK || len(res.Steps) != 1 || res.Steps[0].ID != "ok-step" {
		t.Fatalf("smoke は足したチェック1つだけのはず: %+v", res.Steps)
	}

	cfg.Gate.Extra = []ExtraStep{{ID: "fails", Title: "落ちるチェック", Stages: []string{"smoke"},
		Args: []string{"node", "-e", "console.log('lint.txt:3: error L001: 書き方が違う');process.exit(1)"}, DetailPattern: `error L\d+`}}
	res, err = g.Run("smoke")
	if err != nil {
		t.Fatal(err)
	}
	f := res.FirstFailure()
	if res.OK || f == nil || f.ID != "fails" || len(f.Details) != 1 {
		t.Fatalf("落ちたチェックと、その理由の行が返るはず: %+v", f)
	}
}

func TestExtraStepStages(t *testing.T) {
	x := ExtraStep{}
	if x.runsIn("smoke") || !x.runsIn("pr") || !x.runsIn("nightly") {
		t.Fatal("stages を省いたら pr と nightly だけで回るはず")
	}
	if !(GateConfig{Skip: []string{"web-*"}}).skips("web-test-pr") || (GateConfig{Skip: []string{"web-*"}}).skips("go-build") {
		t.Fatal("末尾の * は前方一致のはず")
	}
}
