package factory

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// 録画で確かめる：画面の変更は、E2E（Playwright）で操作した動画とトレースをエビデンスに残す。
// 人はコードを1行ずつ読む代わりに、録画を見て「本当に押せるか・表示されるか」を判断する。

// collectRecordings は E2E の出力（test-results/）から、動画・トレース・画面写真をエビデンスフォルダに写す。
func (g *Gate) collectRecordings() []string {
	src := filepath.Join(g.webDir(), "test-results")
	dst := filepath.Join(g.Evidence, "recordings")
	var out []string
	_ = filepath.WalkDir(src, func(p string, e os.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return nil //nolint:nilerr // 読めないものは飛ばし、撮れた録画だけを集める
		}
		ext := strings.ToLower(filepath.Ext(p))
		if ext != ".webm" && ext != ".zip" && ext != ".png" {
			return nil
		}
		rel, _ := filepath.Rel(src, p)
		to := filepath.Join(dst, rel)
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return nil //nolint:nilerr // 写せなかった録画は飛ばす（後で「録画がない」として落ちる）
		}
		if copyFile(p, to) == nil {
			out = append(out, filepath.ToSlash(filepath.Join("recordings", rel)))
		}
		return nil
	})
	sort.Strings(out)
	if len(out) > 0 {
		_ = writeJSON(filepath.Join(g.Evidence, "recordings.json"), out)
	}
	return out
}

func copyFile(from, to string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(to)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

// Videos は録画のうち動画だけ。
func Videos(recs []string) []string {
	var out []string
	for _, r := range recs {
		if strings.HasSuffix(r, ".webm") {
			out = append(out, r)
		}
	}
	return out
}

// uiChanges は base と比べて変わった画面のファイル（テストは除く）。
func (g *Gate) uiChanges() ([]string, string, error) {
	base := g.Base
	if base == "" {
		if mb, err := Git(g.Root, "merge-base", "HEAD", "origin/main"); err == nil {
			base = mb
		} else {
			return nil, "", nil
		}
	}
	out, err := Git(g.Root, "diff", "--name-only", base)
	if err != nil {
		return nil, base, err
	}
	var ui []string
	for _, f := range strings.Split(out, "\n") {
		f = strings.TrimSpace(f)
		if f != "" && MatchAny(g.Config.RecordingFor, f) && !isTestFile(f) {
			ui = append(ui, f)
		}
	}
	return ui, base, nil
}

// recording は record ステージの最後のチェック：画面を変えたのに録画がなければ落とす（録画のない画面の変更はマージしない）。
func (g *Gate) recording() *Step {
	start := time.Now()
	s := &Step{ID: "recording", Title: "録画（画面の変更には操作の動画）", OK: true}
	defer func() { s.Seconds = time.Since(start).Seconds() }()
	ui, base, err := g.uiChanges()
	if err != nil {
		s.OK, s.Summary = false, err.Error()
		return s
	}
	if base == "" {
		s.Skipped, s.Summary = true, "比べる元（--base か origin/main）がないので飛ばした"
		return s
	}
	if len(ui) == 0 {
		s.Summary = "画面の変更なし"
		return s
	}
	vids := Videos(g.recordings)
	if len(vids) == 0 {
		s.OK = false
		s.Summary = fmt.Sprintf("画面を %d ファイル変えたのに、操作の録画がない", len(ui))
		s.Details = append([]string{"録画のない画面の変更はマージしません。E2E（Playwright）が動く環境（CI の record）で撮ってください"}, ui...)
		return s
	}
	phones := PhoneShots(g.recordings, g.Config.Visual.phone())
	if len(phones) == 0 {
		s.OK = false
		s.Summary = fmt.Sprintf("画面を %d ファイル変えたのに、スマホの幅の画面写真がない", len(ui))
		s.Details = []string{"Playwright の設定に、スマホの幅のプロジェクト（" + g.Config.Visual.phone() + "）を入れてください。遊ぶ・使うのがスマホなら、その幅で人が見ます"}
		return s
	}
	s.Summary = fmt.Sprintf("画面の変更 %d ファイル・録画 %d 本・スマホの幅の画面写真 %d 枚", len(ui), len(vids), len(phones))
	s.Details = append(append([]string{}, vids...), phones...)
	return s
}
