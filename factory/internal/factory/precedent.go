package factory

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// 悪い前例を消す：バグを直したら、同じ書き方がほかに残っていないか探して消し、カスタム Lint ルールにする。
// AIはコードに残っている書き方を真似するので、1か所直すだけだと、あとで同じバグが広がる。

// PrecedentHits は pattern に合う行を、files・except の範囲で探す（git が知っているファイルだけ）。
func PrecedentHits(root, pattern string, files, except []string) ([]string, error) {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("pattern が正規表現として読めません: %w", err)
	}
	if len(files) == 0 {
		files = []string{"app/**"}
	}
	list, err := Git(root, "ls-files", "--cached", "--others", "--exclude-standard")
	if err != nil {
		return nil, err
	}
	var hits []string
	for _, rel := range strings.Split(list, "\n") {
		rel = strings.TrimSpace(rel)
		if rel == "" || !MatchAny(files, rel) || MatchAny(except, rel) {
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			continue
		}
		for i, l := range strings.Split(string(b), "\n") {
			if re.MatchString(l) {
				hits = append(hits, fmt.Sprintf("%s:%d: %s", rel, i+1, strings.TrimSpace(l)))
			}
		}
	}
	return hits, nil
}

// AddBannedRule はカスタム Lint ルールを足す。同じ書き方がまだ残っているうちは足さない（先に前例を消す）。
func AddBannedRule(root string, r BannedRule) error {
	if os.Getenv("FACTORY_ROLE") != "" {
		return errors.New("カスタム Lint ルール（ファクトリーのルール）を足すのは人だけです")
	}
	if r.ID == "" || r.Pattern == "" || strings.TrimSpace(r.Message) == "" {
		return errors.New("--add-rule には id・--pattern・--message が要ります（メッセージには修正方法まで書く）")
	}
	if r.Reviewed == "" {
		r.Reviewed = time.Now().Format("2006-01-02") // 足した日を最初の見直しの日にする（watch の rules-age）
	}
	rules, err := LoadBannedRules(root)
	if err != nil {
		return err
	}
	for _, x := range rules {
		if x.ID == r.ID {
			return fmt.Errorf("%s はもうあります", r.ID)
		}
	}
	hits, err := PrecedentHits(root, r.Pattern, r.Files, r.Except)
	if err != nil {
		return err
	}
	if len(hits) > 0 {
		return fmt.Errorf("同じ書き方がまだ %d か所あります。先に消してから足してください（残したままだと、AIがまた真似します）:\n  %s", len(hits), strings.Join(hits, "\n  "))
	}
	rules = append(rules, r)
	b, err := json.MarshalIndent(rules, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(root, "harness", "banned-patterns.json"), append(b, '\n'), 0o644)
}

// copyWindow は、何行同じならコピーとみなすか。
const copyWindow = 6

// CopyNotices は、差分で足した行のうち、ほかのファイルにすでにある6行以上のかたまりを探す。
// 止めはしない（似た書き方が正しいこともある）が、PRの「人が見るところ」に出す。
// 悪い前例がコピーで広がる入り口になるから。
func CopyNotices(dir, diff string, files []string) []Finding {
	added := map[string][]string{} // ファイル → 足した行（順番どおり）
	cur := ""
	for _, l := range strings.Split(diff, "\n") {
		switch {
		case strings.HasPrefix(l, "+++ b/"):
			cur = strings.TrimPrefix(l, "+++ b/")
		case strings.HasPrefix(l, "+++ "):
			cur = ""
		case strings.HasPrefix(l, "+") && cur != "" && !isTestFile(cur) && MatchAny(files, cur):
			added[cur] = append(added[cur], strings.TrimPrefix(l, "+"))
		}
	}
	if len(added) == 0 {
		return nil
	}
	// 足したファイル以外の、同じシード類のファイルの中身を、正規化した行の並びで持つ
	type loc struct {
		path string
		line int
	}
	index := map[string]loc{}
	list, _ := Git(dir, "ls-files")
	for _, rel := range strings.Split(list, "\n") {
		rel = strings.TrimSpace(rel)
		if rel == "" || isTestFile(rel) || !MatchAny(files, rel) {
			continue
		}
		if _, mine := added[rel]; mine {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, rel))
		if err != nil {
			continue
		}
		lines := normLines(strings.Split(string(b), "\n"))
		for i := 0; i+copyWindow <= len(lines); i++ {
			key := strings.Join(texts(lines[i:i+copyWindow]), "\n")
			if _, ok := index[key]; !ok {
				index[key] = loc{rel, lines[i].n}
			}
		}
	}
	var out []Finding
	paths := make([]string, 0, len(added))
	for p := range added {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		lines := normLines(added[p])
		for i := 0; i+copyWindow <= len(lines); i++ {
			key := strings.Join(texts(lines[i:i+copyWindow]), "\n")
			if at, ok := index[key]; ok {
				out = append(out, Finding{Path: p, Kind: "copy", Message: fmt.Sprintf("%s:%d と同じ %d 行以上を写しています。写すより共通の関数にするか、元の書き方が今も正しいか確かめてください（悪い前例がコピーで広がるのを防ぐため）", at.path, at.line, copyWindow)})
				break
			}
		}
	}
	return out
}

type nline struct {
	n    int
	text string
}

// normLines は空白・空行・閉じかっこだけの行・コメントを外して比べやすくする。
func normLines(in []string) []nline {
	var out []nline
	for i, l := range in {
		t := strings.Join(strings.Fields(l), " ")
		if t == "" || t == "}" || t == ")" || t == "{" || strings.HasPrefix(t, "//") {
			continue
		}
		out = append(out, nline{i + 1, t})
	}
	return out
}

func texts(ls []nline) []string {
	out := make([]string, len(ls))
	for i, l := range ls {
		out[i] = l.text
	}
	return out
}
