package factory

import (
	"regexp"
	"strings"
	"sync"
)

var globCache sync.Map

// Match は "app/**/*_test.go" のような glob にパス（/区切り）が当てはまるか。
// ** は「0個以上のフォルダ」、* は「/を含まない0文字以上」、? は「/以外の1文字」。
func Match(pattern, path string) bool {
	re, ok := globCache.Load(pattern)
	if !ok {
		re = regexp.MustCompile("^" + globToRegexp(pattern) + "$")
		globCache.Store(pattern, re)
	}
	return re.(*regexp.Regexp).MatchString(path)
}

// MatchAny はどれか1つの glob に当てはまるか。
func MatchAny(patterns []string, path string) bool {
	for _, p := range patterns {
		if Match(p, path) {
			return true
		}
	}
	return false
}

func globToRegexp(p string) string {
	var b strings.Builder
	for i := 0; i < len(p); i++ {
		c := p[i]
		switch {
		case strings.HasPrefix(p[i:], "**/"):
			b.WriteString("(?:.*/)?")
			i += 2
		case strings.HasPrefix(p[i:], "**"):
			b.WriteString(".*")
			i++
		case c == '*':
			b.WriteString("[^/]*")
		case c == '?':
			b.WriteString("[^/]")
		default:
			b.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	return b.String()
}
