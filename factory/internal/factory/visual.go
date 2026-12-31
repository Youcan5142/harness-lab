package factory

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ビジュアルリグレッションテスト。テストは「ボタンがある」「文字が出る」までしか見ないので、
// 画面を変えたPRは、人がスマホの幅の画面写真を見本と見比べて OK（ラベル）を出すまでマージしない。

// VisualConfig はビジュアルリグレッションテストの設定。
type VisualConfig struct {
	// Label は人が見た目を見て OK を出すラベル（GitHub のラベル、Jira なら承認の印）
	Label string `json:"label"`
	// RequireReference が true なら、画面を変えるチケットに見本（tickets/<id>/reference/）がないとマージしない
	RequireReference bool `json:"requireReference"`
	// PhoneProject は E2E の中でスマホの幅を撮る Playwright のプロジェクト名（画面写真のパスに入る）
	PhoneProject string `json:"phoneProject"`
}

func (v VisualConfig) label() string {
	if v.Label == "" {
		return "visual-ok"
	}
	return v.Label
}

func (v VisualConfig) phone() string {
	if v.PhoneProject == "" {
		return "phone"
	}
	return v.PhoneProject
}

// References はチケットの見本（tickets/<id>/reference/ のファイル）をリポジトリからの相対パスで返す。
func References(root string, t *Ticket) []string {
	entries, err := os.ReadDir(filepath.Join(t.Dir, "reference"))
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() {
			out = append(out, filepath.ToSlash(relPath(root, filepath.Join(t.Dir, "reference", e.Name()))))
		}
	}
	sort.Strings(out)
	return out
}

// PhoneShots は録画のうち、スマホの幅で撮った画面写真。
func PhoneShots(recs []string, project string) []string {
	var out []string
	for _, r := range recs {
		if strings.HasSuffix(r, ".png") && strings.Contains(r, "-"+project+"/") {
			out = append(out, r)
		}
	}
	return out
}

// VisualCheck は CI の見た目ステージ：base から画面のファイルが変わっていて、人の OK がなければ落とす。
func VisualCheck(root, base string, cfg *Config, approved bool) (bool, string) {
	g := &Gate{Root: root, Config: cfg, Base: base}
	ui, _, err := g.uiChanges()
	if err != nil {
		return false, err.Error()
	}
	if len(ui) == 0 {
		return true, "画面の変更なし"
	}
	if approved {
		return true, fmt.Sprintf("画面の変更 %d ファイル。人が見た目を見て OK（%s）を出している", len(ui), cfg.Visual.label())
	}
	return false, fmt.Sprintf("画面を %d ファイル変えた。record ステージのスマホの幅の画面写真を見本と見比べて、よければラベル %s を付けてください（%s）",
		len(ui), cfg.Visual.label(), strings.Join(ui, ", "))
}
