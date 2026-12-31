package factory

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// 定期スキャン（watch ステージ）：コードを変えなくても状況が変わるものを、決まった時刻に見張る。
// 依存ライブラリの脆弱性は、だれも何もしていない日にも新しく見つかる。使われていないコードは、
// AI が「念のため」に足したまま残りやすい。どちらも PR ごとに見るより、毎晩まとめて見るほうが向いている。

// WatchConfig は harness/factory.json の watch。
type WatchConfig struct {
	// DeadcodeIgnore は「使われていないと言われても残す」関数（deadcode の出力の行に含まれる文字列）
	DeadcodeIgnore []string `json:"deadcodeIgnore"`
	// AuditLevel は npm audit で落とす深刻度（low / moderate / high / critical）。既定は high
	AuditLevel string `json:"auditLevel"`
	// UnusedExportIgnore は使われていなくても残す画面の export（ファイル:名前）
	UnusedExportIgnore []string `json:"unusedExportIgnore"`
	// DupLines は「同じ」とみなす行数（空行・コメント・かっこだけの行を除いて）。既定 8
	DupLines int `json:"dupLines"`
	// RuleReviewDays はカスタム Lint ルールを見直す間隔（日）。既定 90
	RuleReviewDays int `json:"ruleReviewDays"`
}

// offline は「インターネットに出られなかった」ように見えるか。手元では飛ばし、CI では落とす。
var offline = regexp.MustCompile(`(?i)dial tcp|no such host|connection refused|i/o timeout|403 Forbidden|ENOTFOUND|EAI_AGAIN|ECONNREFUSED|ETIMEDOUT|network request|getaddrinfo|proxy`)

func skipOffline(s *Step, what string) *Step {
	if os.Getenv("CI") == "true" {
		s.OK = false
		s.Summary = what + " の情報を取りに行けなかった（CIでは必須）"
		return s
	}
	s.OK, s.Skipped = true, true
	s.Summary = what + " の情報を取りに行けないので飛ばした（CIでは必須）"
	return s
}

// goVuln は govulncheck で、Go の依存と標準ライブラリに「実際に呼んでいる」脆弱性がないか見る。
func (g *Gate) goVuln() *Step {
	name, args, err := goTool(g.Root, "govulncheck")
	if err != nil {
		return &Step{ID: "go-vuln", Title: "Go の脆弱性（govulncheck）", Summary: err.Error()}
	}
	s, r := g.cmd("go-vuln", "Go の脆弱性（govulncheck）", 10*time.Minute, g.Root, name, append(args, "./...")...)
	if r.OK() {
		s.Summary = "呼んでいる脆弱性なし"
		return s
	}
	if !strings.Contains(r.Output, "Vulnerability #") && offline.MatchString(r.Output) {
		return skipOffline(s, "脆弱性データベース")
	}
	s.Details = grep(r.Output, `^Vulnerability #\d+: .*|Fixed in: .*|Found in: .*`, 30)
	s.Summary = summary(s, "", fmt.Sprintf("呼んでいる脆弱性 %d 件", len(grep(r.Output, `^Vulnerability #`, 100))))
	return s
}

// webAudit は npm audit で、画面の依存に深刻度 auditLevel 以上の脆弱性がないか見る。
func (g *Gate) webAudit() *Step {
	if s := g.ensureNodeModules(); s != nil {
		return s
	}
	level := g.Config.Watch.AuditLevel
	if level == "" {
		level = "high"
	}
	s, r := g.cmd("web-audit", "画面の依存の脆弱性（npm audit）", 5*time.Minute, g.webDir(), "npm", "audit", "--json", "--audit-level="+level)
	var rep struct {
		Vulnerabilities map[string]struct {
			Severity string `json:"severity"`
			Via      []any  `json:"via"`
		} `json:"vulnerabilities"`
		Metadata struct {
			Vulnerabilities map[string]int `json:"vulnerabilities"`
		} `json:"metadata"`
	}
	if err := json.Unmarshal([]byte(r.Output[strings.Index(r.Output+"{", "{"):]), &rep); err != nil || rep.Metadata.Vulnerabilities == nil {
		if offline.MatchString(r.Output) {
			return skipOffline(s, "npm の脆弱性")
		}
		s.OK = false
		s.Summary = "npm audit の結果を読めませんでした"
		s.Details = []string{tail(r.Output, 400)}
		return s
	}
	rank := map[string]int{"info": 0, "low": 1, "moderate": 2, "high": 3, "critical": 4}
	for name, v := range rep.Vulnerabilities {
		if rank[v.Severity] >= rank[level] {
			s.Details = append(s.Details, fmt.Sprintf("%s（%s）", name, v.Severity))
		}
	}
	sort.Strings(s.Details)
	s.OK = len(s.Details) == 0
	total := 0
	for _, n := range rep.Metadata.Vulnerabilities {
		total += n
	}
	s.Summary = summary(s, fmt.Sprintf("%s 以上なし（全体で %d 件）", level, total), fmt.Sprintf("%s 以上の脆弱性 %d 件", level, len(s.Details)))
	return s
}

// goDeadcode は deadcode で、main からもテストからも呼ばれない Go の関数を探す。
func (g *Gate) goDeadcode() *Step {
	name, args, err := goTool(g.Root, "deadcode")
	if err != nil {
		return &Step{ID: "go-deadcode", Title: "使われていない Go の関数（deadcode）", Summary: err.Error()}
	}
	s, r := g.cmd("go-deadcode", "使われていない Go の関数（deadcode）", 5*time.Minute, g.Root, name, append(args, "-test", "./...")...)
	if !r.OK() {
		s.Summary = "deadcode が動きませんでした"
		s.Details = []string{tail(r.Output, 400)}
		return s
	}
	for _, line := range strings.Split(r.Output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || containsAny(line, g.Config.Watch.DeadcodeIgnore) {
			continue
		}
		s.Details = append(s.Details, filepath.ToSlash(line))
	}
	s.OK = len(s.Details) == 0
	s.Summary = summary(s, "見つからない", fmt.Sprintf("使われていない関数 %d 個（消すか watch.deadcodeIgnore に理由つきで書く）", len(s.Details)))
	return s
}

var tsExport = regexp.MustCompile(`(?m)^export\s+(?:default\s+)?(?:async\s+)?(?:function\*?|const|let|var|class|type|interface|enum)\s+([A-Za-z_$][\w$]*)`)

// webUnusedExports は、画面のコードの export のうち、ほかのどのファイルからも名前が出てこないものを探す。
// 型をたどる本格的な道具（knip など）より粗いが、追加の依存なしでどの OS でも動く。
func (g *Gate) webUnusedExports() *Step {
	start := time.Now()
	s := &Step{ID: "web-unused", Title: "使われていない画面の export"}
	defer func() { s.Seconds = time.Since(start).Seconds() }()
	web := filepath.ToSlash(g.Config.WebDir)
	files, _ := Git(g.Root, "ls-files", "--cached", "--others", "--exclude-standard", "--", web)
	type src struct{ rel, body string }
	var all []src
	for _, rel := range strings.Split(files, "\n") {
		rel = strings.TrimSpace(rel)
		if ext := path.Ext(rel); rel == "" || (ext != ".ts" && ext != ".tsx") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(g.Root, rel))
		if err == nil {
			all = append(all, src{rel, string(b)})
		}
	}
	for _, f := range all {
		if !strings.HasPrefix(f.rel, web+"/src/") || strings.Contains(f.rel, ".test.") {
			continue
		}
		for _, m := range tsExport.FindAllStringSubmatch(f.body, -1) {
			name := m[1]
			if containsAny(f.rel+":"+name, g.Config.Watch.UnusedExportIgnore) {
				continue
			}
			word := regexp.MustCompile(`\b` + regexp.QuoteMeta(name) + `\b`)
			used := false
			for _, o := range all {
				if o.rel != f.rel && word.MatchString(o.body) {
					used = true
					break
				}
			}
			if !used {
				s.Details = append(s.Details, fmt.Sprintf("%s の %s はどこからも使われていない", f.rel, name))
			}
		}
	}
	s.OK = len(s.Details) == 0
	s.Summary = summary(s, "見つからない", fmt.Sprintf("使われていない export %d 個", len(s.Details)))
	return s
}

// dupCode は、AI が触ってよい場所（agentWritable）のコードで、同じかたまりが2か所以上にあるものを探す。
// PR ごとの「写した」知らせ（precedent.go）は差分しか見ないので、少しずつたまった重複は毎晩まとめて見る。
func (g *Gate) dupCode() *Step {
	start := time.Now()
	s := &Step{ID: "dup", Title: "コードの重複"}
	defer func() { s.Seconds = time.Since(start).Seconds() }()
	window := g.Config.Watch.DupLines
	if window <= 0 {
		window = 8
	}
	type loc struct {
		path string
		line int
	}
	seen := map[string]loc{}
	reported := map[string]bool{}
	list, _ := Git(g.Root, "ls-files", "--cached", "--others", "--exclude-standard")
	files := 0
	for _, rel := range strings.Split(list, "\n") {
		rel = strings.TrimSpace(rel)
		ext := path.Ext(rel)
		if rel == "" || isTestFile(rel) || !MatchAny(g.Config.AgentWritable, rel) || (ext != ".go" && ext != ".ts" && ext != ".tsx") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(g.Root, rel))
		if err != nil {
			continue
		}
		files++
		lines := normLines(strings.Split(string(b), "\n"))
		for i := 0; i+window <= len(lines); i++ {
			key := strings.Join(texts(lines[i:i+window]), "\n")
			at, ok := seen[key]
			if !ok {
				seen[key] = loc{rel, lines[i].n}
				continue
			}
			pair := at.path + "|" + rel
			if (at.path != rel || lines[i].n-at.line >= window) && !reported[pair] {
				reported[pair] = true
				s.Details = append(s.Details, fmt.Sprintf("%s:%d と %s:%d に同じ %d 行以上がある（共通の関数にまとめる）", at.path, at.line, rel, lines[i].n, window))
			}
		}
	}
	s.OK = len(s.Details) == 0
	s.Summary = summary(s, fmt.Sprintf("%d ファイルに見つからない", files), fmt.Sprintf("重複 %d か所", len(s.Details)))
	return s
}

var dateInText = regexp.MustCompile(`\b(20\d\d-\d\d-\d\d)\b`)

// staleRules は、見直してから長くたったカスタム Lint ルールを知らせる。ルールは増えるほど AI の文脈を食い、
// もう起きない失敗のルールは重荷になる（harness/lessons.md の「90日ごとに見直す」を機械で思い出させる）。
func (g *Gate) staleRules() *Step {
	start := time.Now()
	s := &Step{ID: "rules-age", Title: "見直しの時期が来たルール"}
	defer func() { s.Seconds = time.Since(start).Seconds() }()
	days := g.Config.Watch.RuleReviewDays
	if days <= 0 {
		days = 90
	}
	rules, err := LoadBannedRules(g.Root)
	if err != nil {
		s.Summary = err.Error()
		return s
	}
	now := time.Now()
	for _, r := range rules {
		when := r.Reviewed
		if when == "" {
			when = dateInText.FindString(r.Origin)
		}
		t, err := time.Parse("2006-01-02", when)
		if err != nil {
			s.Details = append(s.Details, fmt.Sprintf("%s：見直した日（reviewed）がない", r.ID))
			continue
		}
		if age := int(now.Sub(t).Hours() / 24); age > days {
			s.Details = append(s.Details, fmt.Sprintf("%s：見直してから %d 日（%d 日ごとに、まだ要るかを人が見て reviewed を更新するか消す）", r.ID, age, days))
		}
	}
	s.OK = len(s.Details) == 0
	s.Summary = summary(s, fmt.Sprintf("%d 個すべて見直しの期間内", len(rules)), fmt.Sprintf("見直しが要るルール %d 個", len(s.Details)))
	return s
}

func containsAny(s string, subs []string) bool {
	for _, x := range subs {
		if x != "" && strings.Contains(s, x) {
			return true
		}
	}
	return false
}
