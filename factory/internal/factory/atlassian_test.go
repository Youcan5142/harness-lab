package factory

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fakeToken = "tok-NEVER-PRINT-123456"

// jiraIssueEvent は Jira の Webhook の本文（課題の作成）。受け入れテストの置き場所はカスタム項目に入れる。
func jiraIssueEvent(key string) []byte {
	b, _ := json.Marshal(map[string]any{"webhookEvent": "jira:issue_created", "issue": map[string]any{
		"key": key, "fields": map[string]any{
			"summary": "サブネットの一覧を CSV で出す", "description": "- [ ] AC1: CSV で出せる",
			"status": map[string]string{"name": "To Do"}, "labels": []string{}, "customfield_10050": "app/api/internal/calc",
		}}})
	return b
}

func sign(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

// atlassianRepo は、合格した実行の記録（run.json・pr-body.md）とブランチがあるリポジトリと、push 先の bare リポジトリ。
func atlassianRepo(t *testing.T, kind string) (root, remote string, cfg *Config) {
	t.Helper()
	root = emptyGitRepo(t)
	must := func(_ string, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	must(Git(root, "add", "-A"))
	must(Git(root, "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-qm", "init"))
	must(Git(root, "branch", "ai/DEMO-7"))
	remote = filepath.Join(t.TempDir(), "remote.git")
	must(Git(filepath.Dir(remote), "init", "-q", "--bare", remote))
	ev := filepath.Join(root, ".factory", "evidence", "DEMO-7", "20261231-120000")
	if err := os.MkdirAll(ev, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := writeJSON(filepath.Join(ev, "run.json"), RunRecord{Ticket: "DEMO-7", Title: "CSV で出す", Result: "passed", Branch: "ai/DEMO-7"}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ev, "pr-body.md"), []byte("## 何で確かめたか\n- 検証ステージ pr に合格\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg = &Config{EvidenceRoot: ".factory/evidence"}
	cfg.Team.JiraFields = map[string]string{"acceptanceDir": "customfield_10050"}
	cfg.Integrations.Jira.Transitions = map[string]string{"imported": "In Progress", "published": "In Review"}
	cfg.Integrations.Bitbucket = BitbucketConfig{Kind: kind, Workspace: "acme", Project: "ACME", Repo: "web", Target: "main"}
	return root, remote, cfg
}

func fakeCalls(f *FakeAtlassian, kind string) []FakeCall {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []FakeCall
	for _, c := range f.Calls {
		if c.Kind == kind {
			out = append(out, c)
		}
	}
	return out
}

// Webhook で取り込み → 合格した実行を publish → Bitbucket に PR、Jira にコメントとステータス。
// 偽の Jira・Bitbucket を相手に、Cloud と Data Center の両方で通しで確かめる。トークンはどこにも出ない。
func TestJiraWebhookToBitbucketPR(t *testing.T) {
	for _, kind := range []string{"cloud", "datacenter"} {
		t.Run(kind, func(t *testing.T) {
			fake := &FakeAtlassian{}
			srv := httptest.NewServer(fake)
			defer srv.Close()
			t.Setenv("JIRA_BASE_URL", srv.URL)
			t.Setenv("BITBUCKET_BASE_URL", srv.URL)
			t.Setenv("JIRA_API_TOKEN", fakeToken)
			t.Setenv("BITBUCKET_TOKEN", fakeToken)
			t.Setenv("JIRA_WEBHOOK_SECRET", "hook-secret-abc")
			t.Setenv("BITBUCKET_USER", "")
			if kind == "cloud" {
				t.Setenv("JIRA_AUTH", "basic")
				t.Setenv("JIRA_EMAIL", "bot@example.com")
			} else {
				t.Setenv("JIRA_AUTH", "bearer")
			}
			root, remote, cfg := atlassianRepo(t, kind)
			var out bytes.Buffer
			hook := httptest.NewServer(&JiraWebhook{Root: root, Config: cfg, Out: &out})
			defer hook.Close()

			post := func(body []byte, sig string) (int, string) {
				req, _ := http.NewRequest("POST", hook.URL, bytes.NewReader(body))
				req.Header.Set("X-Hub-Signature", sig)
				res, err := http.DefaultClient.Do(req)
				if err != nil {
					t.Fatal(err)
				}
				defer func() { _ = res.Body.Close() }()
				b, _ := io.ReadAll(res.Body)
				return res.StatusCode, string(b)
			}
			body := jiraIssueEvent("DEMO-8")
			if code, _ := post(body, "sha256=00"); code != http.StatusUnauthorized {
				t.Fatalf("署名が違うのに通った: %d", code)
			}
			if code, msg := post(body, sign("hook-secret-abc", body)); code != http.StatusCreated {
				t.Fatalf("取り込めない: %d %s", code, msg)
			}
			if !exists(filepath.Join(root, "tickets", "DEMO-8", "ticket.md")) {
				t.Fatal("tickets/DEMO-8/ticket.md ができていない")
			}
			if code, msg := post(body, sign("hook-secret-abc", body)); code != http.StatusOK || !strings.Contains(msg, "取り込み済み") {
				t.Fatalf("2回目は「取り込み済み」のはず: %d %s", code, msg)
			}
			if c := fakeCalls(fake, "jira-transition"); len(c) != 1 || c[0].Key != "DEMO-8" || c[0].Fields["to"] != "In Progress" {
				t.Fatalf("取り込んだら In Progress に進めるはず: %+v", c)
			}

			if err := Publish(root, cfg, PublishOptions{Ticket: "DEMO-7", Remote: remote, Out: &out}); err != nil {
				t.Fatalf("%v\n%s", err, out.String())
			}
			if _, err := Git(remote, "rev-parse", "--verify", "refs/heads/ai/DEMO-7"); err != nil {
				t.Fatal("push されていない")
			}
			prs := fakeCalls(fake, "bitbucket-pr")
			if len(prs) != 1 || prs[0].Fields["kind"] != kind || prs[0].Fields["source"] != "ai/DEMO-7" || prs[0].Fields["target"] != "main" ||
				prs[0].Fields["title"] != "DEMO-7: CSV で出す" || !strings.Contains(prs[0].Fields["description"].(string), "検証ステージ pr に合格") {
				t.Fatalf("PR の中身が違う: %+v", prs)
			}
			comments := fakeCalls(fake, "jira-comment")
			if len(comments) != 2 || !strings.Contains(comments[1].Fields["body"].(string), "pull-requests/1") {
				t.Fatalf("PR の URL を Jira に書き戻すはず: %+v", comments)
			}
			wantAuth := map[string]string{"cloud": "basic", "datacenter": "bearer"}[kind]
			if comments[0].Auth != wantAuth || prs[0].Auth != "bearer" {
				t.Fatalf("認証のしかたが違う: jira=%s bitbucket=%s", comments[0].Auth, prs[0].Auth)
			}
			if fake.Status["DEMO-7"] != "In Review" {
				t.Fatalf("PR を作ったら In Review に進めるはず: %v", fake.Status)
			}
			pub, _ := os.ReadFile(filepath.Join(root, ".factory", "evidence", "DEMO-7", "20261231-120000", "publish.json"))
			for name, text := range map[string]string{"出力": out.String(), "エビデンス": string(pub)} {
				if strings.Contains(text, fakeToken) || strings.Contains(text, "hook-secret-abc") {
					t.Fatalf("%s にトークンが出ている:\n%s", name, text)
				}
			}
		})
	}
}

// 相手がエラー文にトークンを入れて返してきても、こちらのエラー文には出さない。合格していない実行は PR にしない。
func TestPublishRedactsAndRefuses(t *testing.T) {
	echo := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "bad token: "+r.Header.Get("Authorization"), http.StatusForbidden)
	}))
	defer echo.Close()
	t.Setenv("BITBUCKET_BASE_URL", echo.URL)
	t.Setenv("BITBUCKET_TOKEN", fakeToken)
	t.Setenv("BITBUCKET_USER", "bot") // Basic 認証：base64 にした鍵も伏せる
	t.Setenv("JIRA_BASE_URL", "")
	root, remote, cfg := atlassianRepo(t, "cloud")
	var out bytes.Buffer
	err := Publish(root, cfg, PublishOptions{Ticket: "DEMO-7", Remote: remote, Out: &out})
	basic := base64.StdEncoding.EncodeToString([]byte("bot:" + fakeToken))
	if err == nil || strings.Contains(err.Error(), fakeToken) || strings.Contains(err.Error(), basic) || !strings.Contains(err.Error(), "***") {
		t.Fatalf("トークンを伏せたエラーになるはず: %v", err)
	}
	run := filepath.Join(root, ".factory", "evidence", "DEMO-7", "20261231-120000", "run.json")
	if err := writeJSON(run, RunRecord{Ticket: "DEMO-7", Result: "gave-up", Branch: "ai/DEMO-7"}); err != nil {
		t.Fatal(err)
	}
	if err := Publish(root, cfg, PublishOptions{Ticket: "DEMO-7", Remote: remote, Out: &out}); err == nil || !strings.Contains(err.Error(), "合格していません") {
		t.Fatalf("合格していない実行は PR にしないはず: %v", err)
	}
}
