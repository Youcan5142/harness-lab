package factory

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Jira と Bitbucket につなぐコンポーネント。ファクトリーの流れは変えず、外側に3つの口を足す。
//   - 受信エンドポイント：Jira の Webhook を受けて、チケットを取り込む（factory jira-webhook）
//   - 書き戻し：Jira にコメントを書き、ステータスを進める
//   - 出口：人が差分を見たあと、ブランチを push して Bitbucket に PR を作る（factory publish）。マージは人
// 接続先とトークンは環境変数で差し替える。トークンはログ・エビデンス・エラー文に出さない（redact）。

// AtlassianConfig は harness/factory.json の integrations。
type AtlassianConfig struct {
	Jira      JiraConfig      `json:"jira"`
	Bitbucket BitbucketConfig `json:"bitbucket"`
}

// JiraConfig は Jira の書き戻しの設定。BaseURL は JIRA_BASE_URL が優先。
type JiraConfig struct {
	BaseURL string `json:"baseUrl"`
	// Auth は basic（Cloud：メールと API トークン）か bearer（Data Center：個人用アクセストークン）。JIRA_AUTH が優先
	Auth string `json:"auth"`
	// Transitions はファクトリーの出来事ごとに進めるステータスの名前（遷移の名前か、行き先のステータス名）。
	// 出来事は imported・published・gave-up。空なら進めない
	Transitions map[string]string `json:"transitions"`
	// Comment が false ならコメントを書かない
	Comment *bool `json:"comment"`
}

// BitbucketConfig は PR を作る先。BaseURL は BITBUCKET_BASE_URL が優先。
type BitbucketConfig struct {
	// Kind は cloud（bitbucket.org）か datacenter（自社サーバー）
	Kind    string `json:"kind"`
	BaseURL string `json:"baseUrl"`
	// Cloud は Workspace、Data Center は Project（プロジェクトのキー）
	Workspace string `json:"workspace"`
	Project   string `json:"project"`
	Repo      string `json:"repo"`
	// Target は PR の行き先のブランチ（空なら main）
	Target string `json:"target"`
}

// atlassianSecrets は環境変数から読む秘密。ファイルには書かない。
type atlassianSecrets struct {
	jiraEmail, jiraToken, webhookSecret, bbUser, bbToken string
}

func readSecrets() atlassianSecrets {
	return atlassianSecrets{os.Getenv("JIRA_EMAIL"), os.Getenv("JIRA_API_TOKEN"), os.Getenv("JIRA_WEBHOOK_SECRET"),
		os.Getenv("BITBUCKET_USER"), os.Getenv("BITBUCKET_TOKEN")}
}

// redact は文の中のトークンを *** にする。外から返ってきたエラー文にも念のためかける。
func (s atlassianSecrets) redact(text string) string {
	// Basic 認証は「名前:トークン」を base64 にしたものがそのまま鍵になるので、その形も伏せる
	b64 := func(user, token string) string {
		if token == "" {
			return ""
		}
		return base64.StdEncoding.EncodeToString([]byte(user + ":" + token))
	}
	for _, v := range []string{s.jiraToken, s.webhookSecret, s.bbToken, b64(s.jiraEmail, s.jiraToken), b64(s.bbUser, s.bbToken)} {
		if len(v) >= 4 {
			text = strings.ReplaceAll(text, v, "***")
		}
	}
	return text
}

// api は認証の頭書き（Authorization）と、伏せる秘密を持って REST API を呼ぶ。
type api struct {
	auth string
	sec  atlassianSecrets
}

// call は JSON を送って JSON を受け取る。2xx 以外はエラー（本文は短くして、トークンは伏せる）。
func (a api) call(method, u string, body, out any) error {
	authHeader, sec := a.auth, a.sec
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, u, rd)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	client := &http.Client{Timeout: 30 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return errors.New(sec.redact(err.Error()))
	}
	defer func() { _ = res.Body.Close() }()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode/100 != 2 {
		return fmt.Errorf("%s %s → %d: %s", method, redactURL(u), res.StatusCode, sec.redact(tail(string(b), 300)))
	}
	if out != nil && len(b) > 0 {
		return json.Unmarshal(b, out)
	}
	return nil
}

// redactURL は URL に紛れた user:pass を落とす。
func redactURL(u string) string {
	p, err := url.Parse(u)
	if err != nil {
		return "(URL)"
	}
	p.User = nil
	return p.String()
}

// ---- Jira

// JiraClient は Jira の REST API（v2）を呼ぶ。v2 はコメントを普通の文字で受け取り、Cloud と Data Center の両方にある。
type JiraClient struct {
	BaseURL string
	api
}

// NewJiraClient は設定と環境変数から作る。接続先がなければ nil（書き戻しをしない）。
func NewJiraClient(cfg JiraConfig) (*JiraClient, error) {
	sec := readSecrets()
	base := strings.TrimRight(firstNonEmpty(os.Getenv("JIRA_BASE_URL"), cfg.BaseURL), "/")
	if base == "" {
		return nil, nil
	}
	if sec.jiraToken == "" {
		return nil, fmt.Errorf("JIRA_API_TOKEN がありません（Jira に書き戻すには要る）")
	}
	c := &JiraClient{BaseURL: base, api: api{sec: sec}}
	switch firstNonEmpty(os.Getenv("JIRA_AUTH"), cfg.Auth, "basic") {
	case "basic":
		if sec.jiraEmail == "" {
			return nil, fmt.Errorf("JIRA_EMAIL がありません（Cloud はメールと API トークンで入る）")
		}
		c.auth = "Basic " + base64.StdEncoding.EncodeToString([]byte(sec.jiraEmail+":"+sec.jiraToken))
	case "bearer":
		c.auth = "Bearer " + sec.jiraToken
	default:
		return nil, fmt.Errorf("JIRA_AUTH は basic か bearer です")
	}
	return c, nil
}

// Comment は課題にコメントを書く。
func (c *JiraClient) Comment(key, text string) error {
	return c.call("POST", c.BaseURL+"/rest/api/2/issue/"+url.PathEscape(key)+"/comment", map[string]string{"body": text}, nil)
}

// Transition は課題のステータスを進める。name は遷移の名前か、行き先のステータス名（大文字小文字は見ない）。
func (c *JiraClient) Transition(key, name string) error {
	var list struct {
		Transitions []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
			To   struct {
				Name string `json:"name"`
			} `json:"to"`
		} `json:"transitions"`
	}
	u := c.BaseURL + "/rest/api/2/issue/" + url.PathEscape(key) + "/transitions"
	if err := c.call("GET", u, nil, &list); err != nil {
		return err
	}
	var names []string
	for _, t := range list.Transitions {
		if strings.EqualFold(t.Name, name) || strings.EqualFold(t.To.Name, name) {
			return c.call("POST", u, map[string]any{"transition": map[string]string{"id": t.ID}}, nil)
		}
		names = append(names, t.Name)
	}
	return fmt.Errorf("%s から「%s」へは進められません（今できる遷移：%s）", key, name, strings.Join(names, "、"))
}

// event はファクトリーの出来事を Jira に書き戻す（コメントとステータス）。失敗してもファクトリーの流れは止めず、知らせるだけ。
func (jc *JiraClient) event(out io.Writer, cfg JiraConfig, key, event, comment string) {
	if jc == nil {
		return
	}
	if cfg.Comment == nil || *cfg.Comment {
		if err := jc.Comment(key, comment); err != nil {
			fmt.Fprintf(out, "  ⚠ Jira にコメントを書けませんでした: %v\n", err)
		} else {
			fmt.Fprintf(out, "  Jira %s にコメントを書きました\n", key)
		}
	}
	if to := cfg.Transitions[event]; to != "" {
		if err := jc.Transition(key, to); err != nil {
			fmt.Fprintf(out, "  ⚠ Jira のステータスを進められませんでした: %v\n", err)
		} else {
			fmt.Fprintf(out, "  Jira %s を「%s」に進めました\n", key, to)
		}
	}
}

// ---- 受信エンドポイント（Webhook）

// JiraWebhook は Jira の Webhook を受けてチケットを取り込む http.Handler。
// 取り込むだけで、コーディングエージェントは動かさない（受け入れテストは人が書いてから流す）。
type JiraWebhook struct {
	Root   string
	Config *Config
	Out    io.Writer
}

func (h *JiraWebhook) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST だけ受け付けます", http.StatusMethodNotAllowed)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		http.Error(w, "本文を読めません", http.StatusBadRequest)
		return
	}
	sec := readSecrets()
	if !validSignature(sec.webhookSecret, body, r.Header.Get("X-Hub-Signature")) {
		fmt.Fprintln(h.Out, "✖ Webhook の署名が合いません（JIRA_WEBHOOK_SECRET と Jira 側の秘密を確かめる）")
		http.Error(w, "署名が合いません", http.StatusUnauthorized)
		return
	}
	code, msg := h.handle(body)
	fmt.Fprintln(h.Out, msg)
	w.WriteHeader(code)
	_, _ = io.WriteString(w, msg+"\n")
}

// validSignature は X-Hub-Signature（sha256=<HMAC>）を確かめる。秘密を決めていなければ確かめない。
func validSignature(secret string, body []byte, header string) bool {
	if secret == "" {
		return true
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	want := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(want), []byte(strings.TrimSpace(header)))
}

func (h *JiraWebhook) handle(body []byte) (int, string) {
	var ev struct {
		Event string          `json:"webhookEvent"`
		Issue json.RawMessage `json:"issue"`
	}
	if err := json.Unmarshal(body, &ev); err != nil || len(ev.Issue) == 0 {
		return http.StatusBadRequest, "✖ Jira の Webhook の形ではありません（webhookEvent と issue が要る）"
	}
	if ev.Event != "jira:issue_created" && ev.Event != "jira:issue_updated" {
		return http.StatusOK, "  飛ばした：" + ev.Event + "（取り込むのは課題の作成・更新だけ）"
	}
	path, err := ImportTicketWith(h.Root, ev.Issue, false, h.Config.Team)
	if errors.Is(err, ErrTicketExists) {
		return http.StatusOK, "  取り込み済み：" + err.Error()
	}
	if err != nil {
		return http.StatusUnprocessableEntity, "✖ 取り込めません: " + err.Error()
	}
	id := filepath.Base(filepath.Dir(path))
	jc, jerr := NewJiraClient(h.Config.Integrations.Jira)
	if jerr != nil {
		fmt.Fprintln(h.Out, "  ⚠", jerr)
	}
	jc.event(h.Out, h.Config.Integrations.Jira, id, "imported",
		"ファクトリーに取り込みました（tickets/"+id+"）。受け入れテストを人が書いてから、コーディングエージェントに流します。")
	return http.StatusCreated, "✔ " + id + " を取り込みました：" + relPath(h.Root, path)
}

// ---- 出口（Bitbucket の PR）

// BitbucketClient は Bitbucket の REST API で PR を作る。
type BitbucketClient struct {
	cfg  BitbucketConfig
	base string
	api
}

// NewBitbucketClient は設定と環境変数から作る。
func NewBitbucketClient(cfg BitbucketConfig) (*BitbucketClient, error) {
	sec := readSecrets()
	kind := firstNonEmpty(cfg.Kind, "cloud")
	def := map[string]string{"cloud": "https://api.bitbucket.org"}[kind]
	base := strings.TrimRight(firstNonEmpty(os.Getenv("BITBUCKET_BASE_URL"), cfg.BaseURL, def), "/")
	switch {
	case kind != "cloud" && kind != "datacenter":
		return nil, fmt.Errorf("integrations.bitbucket.kind は cloud か datacenter です（%q）", kind)
	case base == "":
		return nil, fmt.Errorf("BITBUCKET_BASE_URL がありません（Data Center は自社サーバーの URL）")
	case cfg.Repo == "" || (kind == "cloud" && cfg.Workspace == "") || (kind == "datacenter" && cfg.Project == ""):
		return nil, fmt.Errorf("integrations.bitbucket の repo と、workspace（Cloud）か project（Data Center）を書いてください")
	case sec.bbToken == "":
		return nil, fmt.Errorf("BITBUCKET_TOKEN がありません")
	}
	cfg.Kind = kind
	c := &BitbucketClient{cfg: cfg, base: base, api: api{sec: sec, auth: "Bearer " + sec.bbToken}}
	if sec.bbUser != "" { // ユーザー名とトークン（Cloud の API トークンなど）で入るとき
		c.auth = "Basic " + base64.StdEncoding.EncodeToString([]byte(sec.bbUser+":"+sec.bbToken))
	}
	return c, nil
}

// CreatePR は PR を作り、PR のページの URL を返す。
func (c *BitbucketClient) CreatePR(branch, title, description string) (string, error) {
	target := firstNonEmpty(c.cfg.Target, "main")
	if c.cfg.Kind == "cloud" {
		var res struct {
			Links struct {
				HTML struct {
					Href string `json:"href"`
				} `json:"html"`
			} `json:"links"`
		}
		u := fmt.Sprintf("%s/2.0/repositories/%s/%s/pullrequests", c.base, url.PathEscape(c.cfg.Workspace), url.PathEscape(c.cfg.Repo))
		body := map[string]any{"title": title, "description": description, "close_source_branch": false,
			"source": map[string]any{"branch": map[string]string{"name": branch}}, "destination": map[string]any{"branch": map[string]string{"name": target}}}
		err := c.call("POST", u, body, &res)
		return res.Links.HTML.Href, err
	}
	var res struct {
		Links struct {
			Self []struct {
				Href string `json:"href"`
			} `json:"self"`
		} `json:"links"`
	}
	u := fmt.Sprintf("%s/rest/api/1.0/projects/%s/repos/%s/pull-requests", c.base, url.PathEscape(c.cfg.Project), url.PathEscape(c.cfg.Repo))
	body := map[string]any{"title": title, "description": description,
		"fromRef": map[string]string{"id": "refs/heads/" + branch}, "toRef": map[string]string{"id": "refs/heads/" + target}}
	if err := c.call("POST", u, body, &res); err != nil {
		return "", err
	}
	if len(res.Links.Self) == 0 {
		return "", nil
	}
	return res.Links.Self[0].Href, nil
}

// PublishOptions は publish の指定。
type PublishOptions struct {
	Ticket, Member string
	// Remote は push する先（空なら origin）。試すときは手元の bare リポジトリを指せる
	Remote string
	DryRun bool
	Out    io.Writer
}

// Publish は合格したチケットのブランチを push し、Bitbucket に PR を作り、Jira に書き戻す。
// 人が差分を見たあとに人が叩く（ファクトリーが勝手に外へ出さない）。マージは PR の上で人が承認してから。
func Publish(root string, cfg *Config, opt PublishOptions) error {
	rec, evidence, err := latestRun(root, cfg, opt.Ticket, opt.Member)
	if err != nil {
		return err
	}
	if rec.Result != "passed" {
		return fmt.Errorf("%s の最後の実行は合格していません（%s）。合格したものだけ PR にします", opt.Ticket, rec.Result)
	}
	body, err := os.ReadFile(filepath.Join(evidence, "pr-body.md"))
	if err != nil {
		return fmt.Errorf("PR の説明文（pr-body.md）がありません: %w", err)
	}
	title := rec.Ticket + ": " + rec.Title
	remote := firstNonEmpty(opt.Remote, "origin")
	fmt.Fprintf(opt.Out, "▶ %s を PR にする（ブランチ %s → %s）\n", rec.Ticket, rec.Branch, firstNonEmpty(cfg.Integrations.Bitbucket.Target, "main"))
	if opt.DryRun {
		fmt.Fprintf(opt.Out, "  お試し：git push %s %s、Bitbucket に PR「%s」、Jira に書き戻し（何もしていません）\n", remote, rec.Branch, title)
		return nil
	}
	bb, err := NewBitbucketClient(cfg.Integrations.Bitbucket)
	if err != nil {
		return err
	}
	jc, jerr := NewJiraClient(cfg.Integrations.Jira)
	if jerr != nil {
		fmt.Fprintln(opt.Out, "  ⚠", jerr)
	}
	if out, err := Git(root, "push", remote, rec.Branch+":refs/heads/"+rec.Branch); err != nil {
		return fmt.Errorf("push できません: %s", readSecrets().redact(tail(out+err.Error(), 300)))
	}
	fmt.Fprintf(opt.Out, "  push しました：%s\n", rec.Branch)
	prURL, err := bb.CreatePR(rec.Branch, title, string(body))
	if err != nil {
		return err
	}
	fmt.Fprintf(opt.Out, "  PR を作りました：%s\n", firstNonEmpty(prURL, "（URL は返ってこなかった）"))
	jc.event(opt.Out, cfg.Integrations.Jira, rec.Ticket, "published",
		fmt.Sprintf("ファクトリーの検証に合格し、PR を作りました：%s\nマージは人のレビューと承認のあとです。", firstNonEmpty(prURL, rec.Branch)))
	_ = writeJSON(filepath.Join(evidence, "publish.json"), map[string]string{"pr": prURL, "branch": rec.Branch, "remote": redactURL(remote), "at": time.Now().UTC().Format(time.RFC3339)})
	fmt.Fprintln(opt.Out, "✔ 次は人の番：PR をレビューして、承認してからマージする")
	return nil
}

// latestRun はチケットの一番新しい実行の記録（run.json）と、そのエビデンスフォルダ。
func latestRun(root string, cfg *Config, ticket, member string) (*RunRecord, string, error) {
	if !ticketID.MatchString(ticket) {
		return nil, "", fmt.Errorf("--ticket T-001 のように指定してください")
	}
	base := Abs(root, cfg.EvidenceRoot)
	if cfg.Team.Enabled() {
		base = filepath.Join(base, cfg.Team.ResolveMember(member))
	}
	runs, _ := filepath.Glob(filepath.Join(base, ticket, "*", "run.json"))
	if len(runs) == 0 {
		return nil, "", fmt.Errorf("%s の実行の記録がありません（%s）。先に run で流してください", ticket, relPath(root, filepath.Join(base, ticket)))
	}
	sort.Strings(runs) // フォルダ名が時刻なので、最後が一番新しい
	last := runs[len(runs)-1]
	b, err := os.ReadFile(last)
	if err != nil {
		return nil, "", err
	}
	var rec RunRecord
	if err := json.Unmarshal(b, &rec); err != nil {
		return nil, "", err
	}
	return &rec, filepath.Dir(last), nil
}
