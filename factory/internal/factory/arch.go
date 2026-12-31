package factory

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// アーキテクチャチェック（フィットネス関数）：層とモジュールの境目の決まりを、毎回の検証で機械に確かめさせる。
// 「計算の層は HTTP を知らない」「画面のコンポーネントは E2E のコードを読まない」のような決まりは、レビューの指摘では
// すぐ崩れる（AIは近くのコードを真似るので、1か所崩れると広がる）。決まりは harness/architecture.json に書く。

// ArchRules は harness/architecture.json の中身。
type ArchRules struct {
	// Go は「このパッケージ（glob）はこれを import してはいけない」。import はパッケージのパス（モジュール名つき）で書く
	Go []ArchRule `json:"go"`
	// Web は「このファイル（glob）はこれを import してはいけない」。import は解決したファイルのパス（リポジトリから）か、パッケージ名
	Web []ArchRule `json:"web"`
}

// ArchRule は1つの決まり。
type ArchRule struct {
	ID     string   `json:"id"`
	From   []string `json:"from"`
	Except []string `json:"except"`
	Deny   []string `json:"deny"`
	// DenyCode は「このファイルに書いてはいけない書き方」（正規表現。画面だけ）。例：fetch( を api.ts の外で呼ばない
	DenyCode []string `json:"denyCode"`
	Why      string   `json:"why"`
}

// LoadArchRules は harness/architecture.json を読む。ないときは決まりなし。
func LoadArchRules(root string) (*ArchRules, error) {
	b, err := os.ReadFile(filepath.Join(root, "harness", "architecture.json"))
	if os.IsNotExist(err) {
		return &ArchRules{}, nil
	}
	if err != nil {
		return nil, err
	}
	var r ArchRules
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, fmt.Errorf("harness/architecture.json の書き方が違います: %w", err)
	}
	return &r, nil
}

func (g *Gate) arch() *Step {
	start := time.Now()
	s := &Step{ID: "arch", Title: "アーキテクチャチェック（アーキテクチャルール）"}
	defer func() { s.Seconds = time.Since(start).Seconds() }()
	rules, err := LoadArchRules(g.Root)
	if err != nil {
		s.Summary = err.Error()
		return s
	}
	if len(rules.Go) > 0 && exists(filepath.Join(g.Root, "go.mod")) { // Go のコードがなければ Go の決まりは見ない
		v, err := goArchViolations(g.Root, rules.Go)
		if err != nil {
			s.Summary = err.Error()
			return s
		}
		s.Details = append(s.Details, v...)
	}
	if len(rules.Web) > 0 {
		s.Details = append(s.Details, webArchViolations(g.Root, rules.Web)...)
	}
	s.OK = len(s.Details) == 0
	s.Summary = summary(s, fmt.Sprintf("%d 個の決まりすべてOK", len(rules.Go)+len(rules.Web)), fmt.Sprintf("決まりを破った箇所 %d 件", len(s.Details)))
	return s
}

// goArchViolations は go list で各パッケージの import（テストの import も含む）を読み、決まりと照らす。
func goArchViolations(root string, rules []ArchRule) ([]string, error) {
	r := Run(root, 3*time.Minute, nil, "go", "list", "-json", "./...")
	if !r.OK() {
		return nil, fmt.Errorf("go list に失敗: %s", tail(r.Output, 500))
	}
	mod := strings.TrimSpace(Run(root, time.Minute, nil, "go", "list", "-m").Output)
	var out []string
	dec := json.NewDecoder(strings.NewReader(r.Output))
	for dec.More() {
		var p struct {
			ImportPath   string
			Imports      []string
			TestImports  []string
			XTestImports []string
		}
		if err := dec.Decode(&p); err != nil {
			return nil, fmt.Errorf("go list の出力を読めません: %w", err)
		}
		dir := strings.TrimPrefix(strings.TrimPrefix(p.ImportPath, mod), "/")
		imports := append(append(append([]string{}, p.Imports...), p.TestImports...), p.XTestImports...)
		for _, rule := range rules {
			if !MatchAny(rule.From, dir) || MatchAny(rule.Except, dir) {
				continue
			}
			for _, imp := range imports {
				local := strings.TrimPrefix(strings.TrimPrefix(imp, mod), "/")
				if MatchAny(rule.Deny, imp) || (strings.HasPrefix(imp, mod+"/") && MatchAny(rule.Deny, local)) {
					out = append(out, fmt.Sprintf("%s が %s を import している [%s] %s", dir, imp, rule.ID, rule.Why))
				}
			}
		}
	}
	return out, nil
}

var tsImport = regexp.MustCompile(`(?m)(?:^|\s)(?:import|export)\s[^'"]*?from\s+['"]([^'"]+)['"]|(?:^|\s)import\s+['"]([^'"]+)['"]|\bimport\(\s*['"]([^'"]+)['"]\s*\)`)

// webArchViolations は画面のファイルの import を読み、決まりと照らす（相対パスはリポジトリからのパスに直す）。
func webArchViolations(root string, rules []ArchRule) []string {
	files, _ := Git(root, "ls-files", "--cached", "--others", "--exclude-standard")
	var out []string
	for _, rel := range strings.Split(files, "\n") {
		rel = strings.TrimSpace(rel)
		ext := path.Ext(rel)
		if rel == "" || (ext != ".ts" && ext != ".tsx" && ext != ".js" && ext != ".jsx") {
			continue
		}
		var applied []ArchRule
		for _, rule := range rules {
			if MatchAny(rule.From, rel) && !MatchAny(rule.Except, rel) {
				applied = append(applied, rule)
			}
		}
		if len(applied) == 0 {
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			continue
		}
		for _, rule := range applied {
			for _, pat := range rule.DenyCode {
				re, err := regexp.Compile(pat)
				if err != nil {
					out = append(out, fmt.Sprintf("[%s] denyCode の正規表現が読めません: %s", rule.ID, pat))
					continue
				}
				if loc := re.FindIndex(b); loc != nil {
					line := strings.Count(string(b[:loc[0]]), "\n") + 1
					out = append(out, fmt.Sprintf("%s:%d に %s がある [%s] %s", rel, line, re.String(), rule.ID, rule.Why))
				}
			}
		}
		for _, m := range tsImport.FindAllStringSubmatch(string(b), -1) {
			spec := m[1] + m[2] + m[3]
			target := spec
			if strings.HasPrefix(spec, ".") {
				target = path.Clean(path.Join(path.Dir(rel), spec))
			}
			for _, rule := range applied {
				if MatchAny(rule.Deny, target) || MatchAny(rule.Deny, spec) {
					out = append(out, fmt.Sprintf("%s が %s を import している [%s] %s", rel, spec, rule.ID, rule.Why))
				}
			}
		}
	}
	return out
}
