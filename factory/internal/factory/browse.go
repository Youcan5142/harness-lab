package factory

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// agent-browser（vercel-labs/agent-browser）は、AI が短いコマンドで画面を触るための道具。
// ワーカーの AI が「動かして確かめたい」ときに使う（決まった確認は Playwright の E2E、
// 手順を決めない確認はプロパティベーステスト、Playwright で測れない値は CDP。使い分けは .claude/skills/browser-tools）。
// 必須の道具ではないので package.json には入れず、版を決めて npx で呼ぶ。このチェックは「この版がこのリポジトリで
// 動くか」を確かめる（browse ステージ。CI の夜間と Windows のジョブで回す）。

// BrowseConfig は harness/factory.json の browse。
type BrowseConfig struct {
	// Package は npx で呼ぶ agent-browser（版つき）。既定は agent-browser@0.45.1
	Package string `json:"package"`
	// Server はアプリを立てるコマンド（{addr} がアドレスに置き換わる）。既定は Go のサーバー
	Server []string `json:"server"`
	// Fill・Expect は確かめる操作：最初の入力欄に Fill を入れてボタンを押し、Expect が画面に出るのを待つ
	Fill   string `json:"fill"`
	Expect string `json:"expect"`
}

func orDefault(v *string, d string) {
	if *v == "" {
		*v = d
	}
}

func (c BrowseConfig) withDefaults() BrowseConfig {
	orDefault(&c.Package, "agent-browser@0.45.1")
	if len(c.Server) == 0 {
		c.Server = []string{"go", "run", "./app/api/cmd/server", "-addr", "{addr}", "-static", "app/web/dist"}
	}
	orDefault(&c.Fill, "10.0.0.0/30")
	orDefault(&c.Expect, "10.0.0.1")
	return c
}

// browserPath は agent-browser に使わせるブラウザ。FACTORY_CHROMIUM か、Playwright が入れた Chromium。
func (g *Gate) browserPath() string {
	if p := os.Getenv("AGENT_BROWSER_EXECUTABLE_PATH"); p != "" {
		return p
	}
	if p := os.Getenv("FACTORY_CHROMIUM"); p != "" {
		return p
	}
	r := Run(g.webDir(), time.Minute, nil, "node", "-e", "console.log(require('@playwright/test').chromium.executablePath())")
	if p := strings.TrimSpace(r.Output); r.OK() && exists(p) {
		return p
	}
	return ""
}

func (g *Gate) agentBrowser() *Step {
	start := time.Now()
	s := &Step{ID: "agent-browser", Title: "AIが画面を触る道具（agent-browser）"}
	defer func() { s.Seconds = time.Since(start).Seconds() }()
	cfg := g.Config.Browse.withDefaults()
	skip := func(why string) *Step {
		if os.Getenv("CI") == "true" {
			s.Summary = why + "（CIでは必須）"
			return s
		}
		s.OK, s.Skipped, s.Summary = true, true, why+"ので飛ばした（CIでは必須）"
		return s
	}
	if os.Getenv("FACTORY_NO_BROWSER") != "" {
		return skip("ブラウザなしの指定（FACTORY_NO_BROWSER）")
	}
	browser := g.browserPath()
	if browser == "" {
		return skip("この環境にブラウザがない")
	}
	if s := g.ensureNodeModules(); s != nil {
		return s
	}

	// アプリを空いている番号で立てる
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		s.Summary = err.Error()
		return s
	}
	addr := l.Addr().String()
	_ = l.Close()
	stop, err := Serve(g.Root, g.Config, addr)
	if err != nil {
		s.Summary = "アプリを立てられませんでした: " + err.Error()
		return s
	}
	defer stop()

	session := fmt.Sprintf("factory%d", os.Getpid())
	env := append(plainEnv(), "AGENT_BROWSER_EXECUTABLE_PATH="+browser, "AGENT_BROWSER_NO_VERSION_CHECK=1",
		"NO_PROXY=127.0.0.1,localhost", "no_proxy=127.0.0.1,localhost")
	ab := func(cmd ...string) (map[string]any, string, error) {
		full := append([]string{"--yes", cfg.Package, "--session", session, "--allowed-domains", "127.0.0.1", "--json"}, cmd...)
		r := Run(g.Root, 2*time.Minute, env, "npx", full...)
		s.Log += "$ agent-browser " + strings.Join(cmd, " ") + "\n" + r.Output + "\n"
		out := r.Output[strings.Index(r.Output+"{", "{"):]
		var res struct {
			Success bool           `json:"success"`
			Data    map[string]any `json:"data"`
			Error   string         `json:"error"`
		}
		if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &res); err != nil || !res.Success {
			msg := res.Error
			if msg == "" {
				msg = tail(r.Output, 300)
			}
			return nil, "", fmt.Errorf("agent-browser %s: %s", cmd[0], msg)
		}
		snap, _ := res.Data["snapshot"].(string)
		return res.Data, snap, nil
	}
	defer func() { _, _, _ = ab("close") }()

	fail := func(err error) *Step {
		s.Summary = err.Error()
		s.Details = []string{err.Error()}
		return s
	}
	if _, _, err := ab("open", "http://"+addr+"/"); err != nil {
		return fail(err)
	}
	data, _, err := ab("snapshot", "-i")
	if err != nil {
		return fail(err)
	}
	refs, _ := data["refs"].(map[string]any)
	field, button := refByRole(refs, "textbox"), refByRole(refs, "button")
	if field == "" || button == "" {
		return fail(fmt.Errorf("入力欄かボタンが見つからない（refs: %v）", refs))
	}
	if _, _, err := ab("fill", "@"+field, cfg.Fill); err != nil {
		return fail(err)
	}
	if _, _, err := ab("click", "@"+button); err != nil {
		return fail(err)
	}
	for i := 0; i < 20; i++ {
		_, snap, err := ab("snapshot")
		if err != nil {
			return fail(err)
		}
		if strings.Contains(snap, cfg.Expect) {
			s.OK = true
			s.Summary = fmt.Sprintf("%s で「%s」を入れて押すと「%s」が出た", cfg.Package, cfg.Fill, cfg.Expect)
			return s
		}
		time.Sleep(250 * time.Millisecond)
	}
	return fail(fmt.Errorf("「%s」を入れて押しても「%s」が画面に出なかった", cfg.Fill, cfg.Expect))
}

// Serve はアプリを addr で立てる（browse.server のコマンド）。返す関数で止める。
func Serve(root string, cfg *Config, addr string) (func(), error) {
	c := cfg.Browse.withDefaults()
	args := make([]string, len(c.Server))
	for i, a := range c.Server {
		args[i] = strings.ReplaceAll(a, "{addr}", addr)
	}
	return startServer(root, args, "http://"+addr+"/")
}

// refByRole は agent-browser の snapshot -i が返す refs（e1 → {role,name}）から、役割が合う最初のものを返す。
func refByRole(refs map[string]any, role string) string {
	best := ""
	for id, v := range refs {
		m, _ := v.(map[string]any)
		if m["role"] == role && (best == "" || refNum(id) < refNum(best)) {
			best = id
		}
	}
	return best
}

func refNum(id string) int {
	n := 0
	_, _ = fmt.Sscanf(strings.TrimPrefix(id, "e"), "%d", &n)
	return n
}

// startServer はアプリを立て、url が答えるまで待つ。go run は子のプロセスを作るので、先にビルドしてから動かす。
func startServer(root string, args []string, url string) (func(), error) {
	if len(args) >= 3 && args[0] == "go" && args[1] == "run" {
		bin := filepath.Join(os.TempDir(), fmt.Sprintf("factory-app-%d", os.Getpid()))
		if runtime.GOOS == "windows" {
			bin += ".exe"
		}
		if r := Run(root, 5*time.Minute, nil, "go", "build", "-o", bin, args[2]); !r.OK() {
			return nil, fmt.Errorf("go build: %s", tail(r.Output, 300))
		}
		args = append([]string{bin}, args[3:]...)
	}
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = root
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	stop := func() {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
		if strings.HasPrefix(filepath.Base(args[0]), "factory-app-") {
			_ = os.Remove(args[0])
		}
	}
	client := &http.Client{Timeout: time.Second, Transport: &http.Transport{Proxy: nil}}
	for i := 0; i < 100; i++ {
		if res, err := client.Get(url); err == nil {
			_ = res.Body.Close()
			return stop, nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	stop()
	return nil, fmt.Errorf("%s が答えない", url)
}
