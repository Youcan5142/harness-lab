package factory

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
)

// FakeAtlassian は手元で立てる偽の Jira と Bitbucket（Cloud と Data Center）。本物がない場所で、
// Webhook → ファクトリー → PR → 書き戻し を通しで試すためのもの。受けた呼び出しを覚え、/_fake/calls で見せる。
// 認証は「Authorization が付いているか」だけを見る。トークンの値は覚えない。
type FakeAtlassian struct {
	mu    sync.Mutex
	Calls []FakeCall
	// Status は課題ごとの今のステータス（遷移すると変わる）
	Status map[string]string
	prs    int
}

// FakeCall は受けた呼び出し1件。
type FakeCall struct {
	Kind   string         `json:"kind"` // jira-comment / jira-transition / bitbucket-pr
	Key    string         `json:"key,omitempty"`
	Auth   string         `json:"auth"` // basic / bearer（値は残さない）
	Fields map[string]any `json:"fields,omitempty"`
}

// fakeTransitions は偽の Jira の遷移（ふつうのかんばん：To Do → In Progress → In Review → Done）。
var fakeTransitions = []struct{ ID, Name, To string }{
	{"11", "Start", "In Progress"}, {"21", "Review", "In Review"}, {"31", "Done", "Done"}, {"41", "Back", "To Do"},
}

var (
	fakeJiraIssue = regexp.MustCompile(`^/rest/api/2/issue/([A-Z][A-Z0-9]*-\d+)/(comment|transitions)$`)
	fakeBBCloud   = regexp.MustCompile(`^/2\.0/repositories/([^/]+)/([^/]+)/pullrequests$`)
	fakeBBDC      = regexp.MustCompile(`^/rest/api/1\.0/projects/([^/]+)/repos/([^/]+)/pull-requests$`)
)

func (f *FakeAtlassian) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Status == nil {
		f.Status = map[string]string{}
	}
	if r.URL.Path == "/_fake/calls" {
		_ = json.NewEncoder(w).Encode(f.Calls)
		return
	}
	auth := strings.ToLower(strings.SplitN(r.Header.Get("Authorization"), " ", 2)[0])
	if auth != "basic" && auth != "bearer" {
		http.Error(w, `{"errorMessages":["認証がありません"]}`, http.StatusUnauthorized)
		return
	}
	var body map[string]any
	if r.Method == http.MethodPost {
		b, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if json.Unmarshal(b, &body) != nil {
			http.Error(w, `{"errorMessages":["JSON ではありません"]}`, http.StatusBadRequest)
			return
		}
	}
	f.route(w, r.Method, r.URL.Path, auth, body)
}

// route は道筋ごとに、偽の Jira か Bitbucket の受信エンドポイントに振り分ける。
func (f *FakeAtlassian) route(w http.ResponseWriter, method, path, auth string, body map[string]any) {
	switch m := fakeJiraIssue.FindStringSubmatch(path); {
	case m != nil && m[2] == "comment" && method == http.MethodPost:
		f.jiraComment(w, m[1], auth, body)
	case m != nil && m[2] == "transitions":
		f.jiraTransitions(w, method, m[1], auth, body)
	case fakeBBCloud.MatchString(path) && method == http.MethodPost:
		f.bitbucketPR(w, "cloud", fakeBBCloud.FindStringSubmatch(path), auth, body)
	case fakeBBDC.MatchString(path) && method == http.MethodPost:
		f.bitbucketPR(w, "datacenter", fakeBBDC.FindStringSubmatch(path), auth, body)
	default:
		http.Error(w, `{"errorMessages":["偽のサーバーが知らない呼び出し"]}`, http.StatusNotFound)
	}
}

func (f *FakeAtlassian) jiraComment(w http.ResponseWriter, key, auth string, body map[string]any) {
	text, _ := body["body"].(string)
	if text == "" {
		http.Error(w, `{"errors":{"body":"コメントが空"}}`, http.StatusBadRequest)
		return
	}
	f.Calls = append(f.Calls, FakeCall{Kind: "jira-comment", Key: key, Auth: auth, Fields: map[string]any{"body": text}})
	w.WriteHeader(http.StatusCreated)
	_, _ = io.WriteString(w, `{"id":"10000"}`)
}

func (f *FakeAtlassian) jiraTransitions(w http.ResponseWriter, method, key, auth string, body map[string]any) {
	if method == http.MethodGet {
		var list []map[string]any
		for _, t := range fakeTransitions {
			list = append(list, map[string]any{"id": t.ID, "name": t.Name, "to": map[string]string{"name": t.To}})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"transitions": list})
		return
	}
	tr, _ := body["transition"].(map[string]any)
	id, _ := tr["id"].(string)
	for _, t := range fakeTransitions {
		if t.ID == id {
			f.Status[key] = t.To
			f.Calls = append(f.Calls, FakeCall{Kind: "jira-transition", Key: key, Auth: auth, Fields: map[string]any{"to": t.To}})
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	http.Error(w, `{"errorMessages":["その遷移はない"]}`, http.StatusBadRequest)
}

func (f *FakeAtlassian) bitbucketPR(w http.ResponseWriter, kind string, m []string, auth string, body map[string]any) {
	title, _ := body["title"].(string)
	var src, dst string
	if kind == "cloud" {
		src = dig(body, "source", "branch", "name")
		dst = dig(body, "destination", "branch", "name")
	} else {
		src = strings.TrimPrefix(dig(body, "fromRef", "id"), "refs/heads/")
		dst = strings.TrimPrefix(dig(body, "toRef", "id"), "refs/heads/")
	}
	if title == "" || src == "" || dst == "" {
		http.Error(w, `{"error":{"message":"title と元・先のブランチが要る"}}`, http.StatusBadRequest)
		return
	}
	f.prs++
	desc, _ := body["description"].(string)
	f.Calls = append(f.Calls, FakeCall{Kind: "bitbucket-pr", Auth: auth, Fields: map[string]any{"kind": kind, "owner": m[1], "repo": m[2], "title": title, "source": src, "target": dst, "description": desc}})
	href := fmt.Sprintf("https://bitbucket.example/%s/%s/pull-requests/%d", m[1], m[2], f.prs)
	w.WriteHeader(http.StatusCreated)
	if kind == "cloud" {
		_ = json.NewEncoder(w).Encode(map[string]any{"id": f.prs, "links": map[string]any{"html": map[string]string{"href": href}}})
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"id": f.prs, "links": map[string]any{"self": []map[string]string{{"href": href}}}})
}

// dig は入れ子の map から文字を取り出す。
func dig(m map[string]any, keys ...string) string {
	var cur any = m
	for _, k := range keys {
		mm, ok := cur.(map[string]any)
		if !ok {
			return ""
		}
		cur = mm[k]
	}
	s, _ := cur.(string)
	return s
}
