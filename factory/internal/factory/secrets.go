package factory

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// 秘密のチェック（secrets）：API キーや秘密鍵がコミットされる前に止める。AI は動かすために
// 鍵を設定ファイルやテストに書き込むことがある。いったん push した鍵は消しても取り戻せない。
// Martin Fowler のサイトの「Maintainability sensors」は GitLeaks をコミット前のフックで回している。
// ここでは追加の道具なしで、よく漏れる形だけを正規表現で探す（GitLeaks ほど広くはない）。

// SecretsConfig は harness/factory.json の secrets。
type SecretsConfig struct {
	// Allow は調べないファイル（glob）。見本の鍵を置く場所など。理由は _説明 に書く
	Allow []string `json:"allow"`
}

var secretPatterns = []struct {
	id string
	re *regexp.Regexp
}{
	{"秘密鍵", regexp.MustCompile(`-----BEGIN (?:RSA |EC |DSA |OPENSSH |PGP )?PRIVATE KEY`)},
	{"GitHub のトークン", regexp.MustCompile(`\b(?:gh[pousr]_[A-Za-z0-9]{36,}|github_pat_[A-Za-z0-9_]{60,})\b`)},
	{"AWS のアクセスキー", regexp.MustCompile(`\b(?:AKIA|ASIA)[0-9A-Z]{16}\b`)},
	{"Slack のトークン", regexp.MustCompile(`\bxox[baprs]-[0-9A-Za-z-]{10,}\b`)},
	{"Anthropic の API キー", regexp.MustCompile(`\bsk-ant-[A-Za-z0-9_-]{20,}`)},
	{"OpenAI の API キー", regexp.MustCompile(`\bsk-(?:proj-)?[A-Za-z0-9]{32,}\b`)},
	{"Atlassian の API トークン", regexp.MustCompile(`\bATATT3[A-Za-z0-9_=-]{40,}`)},
	{"Google の API キー", regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{35}\b`)},
}

func (g *Gate) secrets() *Step {
	start := time.Now()
	s := &Step{ID: "secrets", Title: "秘密の書き込み（API キー・秘密鍵）"}
	defer func() { s.Seconds = time.Since(start).Seconds() }()
	list, _ := Git(g.Root, "ls-files", "--cached", "--others", "--exclude-standard")
	n := 0
	for _, rel := range strings.Split(list, "\n") {
		rel = strings.TrimSpace(rel)
		if rel == "" || MatchAny(g.Config.Secrets.Allow, rel) {
			continue
		}
		b, err := os.ReadFile(filepath.Join(g.Root, rel))
		if err != nil || len(b) > 2<<20 || bytes.IndexByte(b, 0) >= 0 { // 大きいファイルと画像などは見ない
			continue
		}
		n++
		for _, p := range secretPatterns {
			if loc := p.re.FindIndex(b); loc != nil {
				line := bytes.Count(b[:loc[0]], []byte("\n")) + 1
				// 値そのものは出さない（ログやエビデンスに鍵が残らないように）
				s.Details = append(s.Details, fmt.Sprintf("%s:%d に %sらしいものがある。消して、鍵は環境変数か秘密の置き場に移す（もう push したなら鍵を無効にする）", rel, line, p.id))
			}
		}
	}
	s.OK = len(s.Details) == 0
	s.Summary = summary(s, fmt.Sprintf("%d ファイルに見つからない", n), fmt.Sprintf("秘密らしいもの %d 件", len(s.Details)))
	return s
}
