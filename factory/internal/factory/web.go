package factory

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func (g *Gate) webDir() string { return filepath.Join(g.Root, g.Config.WebDir) }

// ensureNodeModules は画面側の依存が入っていなければ npm ci で入れる（package-lock.json どおりに）。
func (g *Gate) ensureNodeModules() *Step {
	if _, err := os.Stat(filepath.Join(g.webDir(), "node_modules")); err == nil {
		return nil
	}
	s, _ := g.cmd("web-deps", "画面の依存（npm ci）", 10*time.Minute, g.webDir(), "npm", "ci", "--no-audit", "--no-fund")
	if !s.OK {
		s.Summary = "npm ci に失敗"
		s.Details = grep(s.Log, "ERR", 10)
		return s
	}
	return nil
}

func (g *Gate) web(id, title string, timeout time.Duration, args ...string) *Step {
	if s := g.ensureNodeModules(); s != nil {
		return s
	}
	s, _ := g.cmd(id, title, timeout, g.webDir(), "npx", args...)
	return s
}

func (g *Gate) webTypecheck() *Step {
	s := g.web("web-typecheck", "画面の型チェック（tsc）", 5*time.Minute, "tsc", "-b", "--noEmit")
	s.Details = grep(s.Log, `error TS\d+`, 20)
	s.Summary = summary(s, "エラーなし", fmt.Sprintf("型エラー %d 件", len(s.Details)))
	return s
}

func (g *Gate) webFormat() *Step {
	s := g.web("web-format", "画面の書式（Prettier）", 2*time.Minute, "prettier", "--check", ".")
	s.Details = grep(s.Log, `\[warn\] [^C]`, 20)
	s.Summary = summary(s, "差分なし", fmt.Sprintf("書式がずれたファイル %d 個", len(s.Details)))
	return s
}

// webTest は Vitest を回す。結果は JSON で受け取り、落ちたテスト名と理由を抜き出す。
func (g *Gate) webTest(label string, coverage bool) *Step {
	out := filepath.Join(g.Evidence, "vitest-"+label+".json")
	args := []string{"vitest", "run", "--reporter=default", "--reporter=json", "--outputFile.json=" + out}
	if label == "smoke" {
		args = append(args, "-t", "smoke")
	}
	covDir := filepath.Join(g.Evidence, "web-coverage-"+label)
	if coverage {
		args = append(args, "--coverage", "--coverage.reportsDirectory="+covDir)
	}
	s := g.web("web-test-"+label, "画面のテスト（"+label+"）", 10*time.Minute, args...)
	if s.ID == "web-deps" {
		return s
	}
	if coverage {
		s.Title = "画面のテスト＋カバレッジ（" + label + "）"
	}
	var rep struct {
		NumPassed   int `json:"numPassedTests"`
		NumFailed   int `json:"numFailedTests"`
		TestResults []struct {
			AssertionResults []struct {
				FullName        string   `json:"fullName"`
				Status          string   `json:"status"`
				FailureMessages []string `json:"failureMessages"`
			} `json:"assertionResults"`
		} `json:"testResults"`
	}
	if b, err := os.ReadFile(out); err == nil && json.Unmarshal(b, &rep) == nil {
		s.Summary = fmt.Sprintf("成功 %d / 失敗 %d", rep.NumPassed, rep.NumFailed)
		for _, f := range rep.TestResults {
			for _, a := range f.AssertionResults {
				if a.Status == "failed" {
					msg := strings.Join(a.FailureMessages, " ")
					first := grep(msg, ".", 3)
					s.Details = append(s.Details, fmt.Sprintf("FAILED %s: %s", a.FullName, strings.Join(first, " / ")))
				}
			}
		}
	}
	if coverage {
		// pct は数値のほか "Unknown" という文字列のこともあるので、any で受ける
		var sum struct {
			Total map[string]map[string]any `json:"total"`
		}
		if b, err := os.ReadFile(filepath.Join(covDir, "coverage-summary.json")); err == nil && json.Unmarshal(b, &sum) == nil {
			s.Summary += fmt.Sprintf("、行 %v%%・分岐 %v%%（基準は vite.config.ts）", sum.Total["lines"]["pct"], sum.Total["branches"]["pct"])
		}
		if !s.OK && rep.NumFailed == 0 {
			s.Details = append(s.Details, grep(s.Log, `(?i)coverage.*threshold|does not meet`, 5)...)
		}
	}
	if !s.OK && len(s.Details) == 0 {
		s.Details = grep(s.Log, `(?i)error|fail`, 10)
	}
	return s
}

func (g *Gate) webBuild() *Step {
	s := g.web("web-build", "画面のビルド（Vite）", 5*time.Minute, "vite", "build")
	s.Details = grep(s.Log, `(?i)error`, 10)
	s.Summary = summary(s, "dist に出力", "ビルド失敗")
	return s
}

// e2e は Playwright で本物のサーバー＋画面をブラウザで操作する。
// ブラウザが入っていない環境では「飛ばした」と記録する。CI（環境変数 CI=true）では飛ばさず失敗にする。
func (g *Gate) e2e() *Step {
	if os.Getenv("FACTORY_NO_BROWSER") == "1" {
		// センサー用：ブラウザがない環境のふりをする
		return &Step{ID: "e2e", Title: "E2E（Playwright）", OK: true, Skipped: true, Summary: "ブラウザなしとして飛ばした（FACTORY_NO_BROWSER）"}
	}
	s := g.web("e2e", "E2E（Playwright）", 15*time.Minute, "playwright", "test")
	g.recordings = g.collectRecordings()
	if !s.OK && strings.Contains(s.Log, "Executable doesn't exist") {
		if os.Getenv("CI") == "true" {
			s.Summary = "ブラウザがありません（CIでは必須）"
			s.Details = []string{"CI で `npx playwright install --with-deps chromium` を先に実行してください"}
			return s
		}
		s.OK = true
		s.Skipped = true
		s.Summary = "この環境にブラウザがないので飛ばした（CIでは必須）"
		return s
	}
	s.Details = grep(s.Log, `✘|Error:|expect\(`, 15)
	s.Summary = summary(s, fmt.Sprintf("画面の操作OK（録画 %d 本はエビデンスの recordings/）", len(Videos(g.recordings))), "画面の操作で失敗（動画とトレースはエビデンスの recordings/）")
	return s
}
