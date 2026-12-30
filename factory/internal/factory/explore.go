package factory

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// 自動で歩き回る（Bombadil）：画面をランダムにクリック・入力・再読み込みして、
// app/web/explore/spec.ts に書いた「どの状態でも成り立つはずの性質」が破れないか探す。
// E2E は決まった手順を確かめる。こちらは手順を決めないので、書いた人が思いつかなかった操作の組み合わせが見つかる。
// 破れたら、そこまでの操作の記録（トレース）と最後の画面を証拠に残す。同じ操作は --reproduce でくり返せる。

// ExploreConfig は harness/factory.json の explore。
type ExploreConfig struct {
	// Dir は仕様と Bombadil の package.json を置くフォルダ（画面の package.json とは分ける。Bombadil は 51MB あり、Windows では動かない）
	Dir  string `json:"dir"`
	Spec string `json:"spec"`
	// Server はアプリのサーバーの Go パッケージ。工場がビルドして、使い捨てのポートで立てる
	Server     string   `json:"server"`
	ServerArgs []string `json:"serverArgs"` // {addr} と {static} が置き換わる
	Health     string   `json:"health"`
	Port       int      `json:"port"`
	// TimeLimits は段ごとに歩き回る時間（Bombadil の --time-limit の書き方。例：20s、2m）
	TimeLimits map[string]string `json:"timeLimits"`
	// NoSandbox は Chrome のサンドボックスを切る（root で動く入れ物の中だけ。root なら自動で付ける）
	NoSandbox bool `json:"noSandbox"`
}

func (e ExploreConfig) withDefaults() ExploreConfig {
	if e.Dir == "" {
		e.Dir = "app/web/explore"
	}
	if e.Spec == "" {
		e.Spec = "spec.ts"
	}
	if e.Server == "" {
		e.Server = "./app/api/cmd/server"
	}
	if len(e.ServerArgs) == 0 {
		e.ServerArgs = []string{"-addr", "{addr}", "-static", "{static}"}
	}
	if e.Health == "" {
		e.Health = "/api/health"
	}
	if e.Port == 0 {
		e.Port = 8098
	}
	if e.TimeLimits == nil {
		e.TimeLimits = map[string]string{}
	}
	return e
}

// timeLimit は段の時間。FACTORY_EXPLORE_TIME があればそれを使う（センサーや手元で短くするため）。
func (e ExploreConfig) timeLimit(stage string) (string, error) {
	t := os.Getenv("FACTORY_EXPLORE_TIME")
	if t == "" {
		t = e.TimeLimits[stage]
	}
	if t == "" {
		t = "1m"
	}
	if !regexp.MustCompile(`^\d+[smh]$`).MatchString(t) {
		return "", fmt.Errorf("explore の時間は 20s・2m のように書きます: %q", t)
	}
	return t, nil
}

// exploreSupported は Bombadil の実行ファイルがある OS か（npm の包みに入っているのは Linux と Apple シリコンの Mac だけ）。
func exploreSupported() bool {
	switch runtime.GOOS + "/" + runtime.GOARCH {
	case "linux/amd64", "linux/arm64", "darwin/arm64":
		return true
	}
	return false
}

// explore は検証の手。stage は時間を選ぶのに使う。dist（画面のビルド）が先にある前提。
func (g *Gate) explore(stage string) *Step {
	start := time.Now()
	ex := g.Config.Explore.withDefaults()
	s := &Step{ID: "explore", Title: "自動で歩き回る（Bombadil）", OK: true}
	defer func() { s.Seconds = time.Since(start).Seconds() }()
	skip := func(why string) *Step {
		if os.Getenv("CI") == "true" {
			s.OK, s.Summary = false, why+"（CIでは必須）"
			return s
		}
		s.Skipped, s.Summary = true, why+"ので飛ばした（CIでは必須）"
		return s
	}
	if os.Getenv("FACTORY_NO_BROWSER") == "1" {
		s.Skipped, s.Summary = true, "ブラウザなしとして飛ばした（FACTORY_NO_BROWSER）"
		return s
	}
	if !exploreSupported() {
		// Windows と Intel の Mac には Bombadil の実行ファイルがない。CI（Linux）か WSL で回す
		return skip(fmt.Sprintf("Bombadil は %s/%s で動かない", runtime.GOOS, runtime.GOARCH))
	}
	limit, err := ex.timeLimit(stage)
	if err != nil {
		s.OK, s.Summary = false, err.Error()
		return s
	}
	dir := filepath.Join(g.Root, ex.Dir)
	if !exists(filepath.Join(dir, ex.Spec)) {
		s.OK, s.Summary = false, "仕様がありません: "+filepath.ToSlash(filepath.Join(ex.Dir, ex.Spec))
		return s
	}
	if !exists(filepath.Join(dir, "node_modules")) {
		d, r := g.cmd("explore", "Bombadil の準備（npm ci）", 5*time.Minute, dir, "npm", "ci", "--no-audit", "--no-fund")
		if !r.OK() {
			d.Summary, d.Details = "Bombadil を入れられない（npm ci）", grep(d.Log, "ERR", 10)
			return d
		}
	}
	// 仕様の型を先に確かめる（書き間違いの性質は「何も確かめない性質」になりやすい）
	if tc := filepath.Join(dir, "tsconfig.json"); exists(tc) {
		d, r := g.cmd("explore", "仕様の型チェック（tsc）", 3*time.Minute, g.webDir(), "npx", "tsc", "-p", tc)
		if !r.OK() {
			d.Summary, d.Details = "仕様（"+ex.Spec+"）に型エラー", grep(d.Log, `error TS\d+`, 20)
			return d
		}
	}
	out := filepath.Join(g.Evidence, "explore")
	if err := os.MkdirAll(out, 0o755); err != nil {
		s.OK, s.Summary = false, err.Error()
		return s
	}

	// アプリのサーバーを立てる（画面はビルド済みの dist を同じポートで出す）。実行ファイルは証拠に残さない
	tmp, err := os.MkdirTemp("", "factory-explore-")
	if err != nil {
		s.OK, s.Summary = false, err.Error()
		return s
	}
	defer os.RemoveAll(tmp)
	bin := filepath.Join(tmp, "server")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	if r := Run(g.Root, 5*time.Minute, nil, "go", "build", "-o", bin, ex.Server); !r.OK() {
		s.OK, s.Summary, s.Log = false, "サーバーをビルドできない", r.Output
		return s
	}
	addr := "127.0.0.1:" + strconv.Itoa(ex.Port)
	var args []string
	for _, a := range ex.ServerArgs {
		a = strings.ReplaceAll(a, "{addr}", addr)
		args = append(args, strings.ReplaceAll(a, "{static}", filepath.Join(g.webDir(), "dist")))
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	srv := exec.CommandContext(ctx, bin, args...)
	srv.Dir = g.Root
	srvLog, _ := os.Create(filepath.Join(out, "server.log"))
	if srvLog != nil {
		defer srvLog.Close()
		srv.Stdout, srv.Stderr = srvLog, srvLog
	}
	if err := srv.Start(); err != nil {
		s.OK, s.Summary = false, "サーバーを起動できない: "+err.Error()
		return s
	}
	defer func() { cancel(); _ = srv.Wait() }()
	origin := "http://" + addr
	if !waitHealthy(origin+ex.Health, 30*time.Second) {
		s.OK, s.Summary = false, "サーバーが起動しない（ポート "+strconv.Itoa(ex.Port)+" が使用中かも。証拠の explore/server.log）"
		return s
	}

	trace := filepath.Join(out, "trace.bin")
	bargs := []string{"bombadil", "browser", "test", "--headless", "--exit-on-violation", "--time-limit", limit,
		"--output-path", trace, "--output-path-overwrite"}
	if ex.NoSandbox || os.Geteuid() == 0 {
		bargs = append(bargs, "--no-sandbox")
	}
	if v := os.Getenv("BOMBADIL_CHROME_VARIANT"); v != "" {
		bargs = append(bargs, "--chrome-variant", v) // headless-shell なら速い（CHROME にその実行ファイルを指す）
	}
	bargs = append(bargs, origin, ex.Spec)
	d, r := g.cmd("explore", s.Title, 30*time.Minute, dir, "npx", bargs...)
	s.Log = d.Log
	_ = os.WriteFile(filepath.Join(out, "bombadil.log"), []byte(d.Log), 0o644)
	acts := len(grep(d.Log, `^\d+:\d\d\.\d{3} `, 1<<30))
	switch {
	case r.Code == 0 && !r.TimedOut:
		// 何も破れなかった記録は大きい（画面写真つきで1分約20MB）ので消し、操作の一覧（bombadil.log）だけ残す
		_ = os.Remove(trace)
		s.Summary = fmt.Sprintf("%s 歩き回って %d 回操作、性質はすべて成り立った（操作の一覧は証拠の explore/bombadil.log）", limit, acts)
	case r.Code == 2:
		s.OK = false
		v := violations(d.Log)
		names := make([]string, 0, len(v))
		for _, x := range v {
			names = append(names, x.name)
		}
		s.Summary = fmt.Sprintf("性質が破れた：%s（%d 回目までの操作で）", strings.Join(names, "・"), acts)
		for _, x := range v {
			s.Details = append(s.Details, x.lines...)
		}
		if shot := g.lastScreenshot(dir, trace, filepath.Join(out, "screenshots")); shot != "" {
			s.Details = append(s.Details, "最後の画面: "+shot)
		}
		s.Details = append(s.Details,
			"同じ操作をくり返す: cd "+filepath.ToSlash(ex.Dir)+" && npx bombadil browser test "+origin+" "+ex.Spec+" --headless --reproduce <証拠の explore/trace.bin>",
			"操作を1つずつ見る: npx bombadil browser inspect <証拠の explore/trace.bin>")
	case strings.Contains(d.Log, "failed to locate chromium/chrome"):
		return skip("この環境に Chrome がない")
	default:
		s.OK = false
		s.Summary = "Bombadil が動かなかった（性質の違反ではない）"
		if r.TimedOut {
			s.Summary = "時間切れ"
		}
		s.Details = grep(d.Log, `(?i)error`, 10)
	}
	return s
}

func waitHealthy(url string, limit time.Duration) bool {
	c := &http.Client{Timeout: 2 * time.Second}
	for end := time.Now().Add(limit); time.Now().Before(end); time.Sleep(200 * time.Millisecond) {
		if res, err := c.Get(url); err == nil {
			_ = res.Body.Close()
			if res.StatusCode == http.StatusOK {
				return true
			}
		}
	}
	return false
}

type violation struct {
	name  string
	lines []string
}

var violatedLine = regexp.MustCompile(`^(\S+) was violated:`)

// violations は Bombadil の出力から「どの性質が・どんな値で」破れたかを抜き出す（AIと人に返す落ちた理由）。
func violations(log string) []violation {
	var out []violation
	var cur *violation
	for _, ln := range strings.Split(log, "\n") {
		if m := violatedLine.FindStringSubmatch(ln); m != nil {
			out = append(out, violation{name: m[1]})
			cur = &out[len(out)-1]
		}
		if cur == nil {
			continue
		}
		if strings.HasPrefix(ln, "Test finished") || strings.HasPrefix(ln, "Inspect the test") {
			cur = nil
			continue
		}
		if t := strings.TrimRight(ln, " "); t != "" && len(cur.lines) < 20 {
			cur.lines = append(cur.lines, t)
		}
	}
	return out
}

// lastScreenshot はトレースの最後の状態の画面写真を書き出す（人が最初に見るもの）。
func (g *Gate) lastScreenshot(dir, trace, to string) string {
	r := Run(dir, time.Minute, nil, "npx", "bombadil", "trace", trace, "--json")
	n := len(grep(r.Output, `^\{"index"`, 1<<30))
	if !r.OK() || n == 0 {
		return ""
	}
	if r := Run(dir, time.Minute, nil, "npx", "bombadil", "trace", trace, "--state", strconv.Itoa(n-1), "--screenshots", to); !r.OK() {
		return ""
	}
	matches, _ := filepath.Glob(filepath.Join(to, strconv.Itoa(n-1)+".*"))
	if len(matches) == 0 {
		return ""
	}
	rel, _ := filepath.Rel(g.Evidence, matches[0])
	return filepath.ToSlash(rel)
}
