package factory

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// factory install / uninstall：ハーネス（ガイドとセンサーの設定）を、ほかのリポジトリにインストール・アンインストール。
// ファクトリーの本体（factory/）は harness-lab に置いたまま、インストール先には設定とルールとラッパースクリプトだけを置く。
// 入れたファイルは harness/installed.json に指紋（SHA-256）つきで残し、uninstall はその中で
// 「入れたときのまま」のファイルだけを消す。人が書き換えたファイルは消さずに知らせる。

// Part は入れるコンポーネント。base は必ず入る。
type Part struct {
	ID    string
	Title string
	// Steps はこのコンポーネントを入れないときに gate.skip に足すチェック
	Steps []string
	// Files は harness-lab からそのまま写すファイル・フォルダ
	Files []string
}

// Parts は選べるコンポーネントの一覧（base は必須）。
var Parts = []Part{
	{ID: "base", Title: "基本セット（AGENTS.md・原則・チェックのルール・検証ステージの設定）", Files: []string{
		"CLAUDE.md", ".golangci.yml", ".claude/settings.json", ".claude/agents",
		".claude/skills/design-principles", ".claude/skills/empirical-research", ".claude/skills/project-goals", ".claude/skills/debugging",
		".claude/skills/browser-tools", // 道具の使い分けの案内。AGENTS.md と debugging から読まれるので基本セットに入れる
		".github/agents", ".github/copilot-instructions.md", ".github/hooks/factory.json", ".github/PULL_REQUEST_TEMPLATE.md",
		"harness/principles.md", "harness/review-prompt.md", "harness/hooks/pre-commit", "tickets/TEMPLATE.md",
	}},
	{ID: "e2e", Title: "ブラウザの E2E と録画（Playwright。テストは自分のリポジトリで書く）", Steps: []string{"e2e", "recording"}},
	{ID: "explore", Title: "プロパティベーステスト（画面を手順を決めずに歩き回り、プロパティが破れないか探す）", Steps: []string{"explore"}},
	{ID: "browse", Title: "AIが画面を触る道具（agent-browser）", Steps: []string{"agent-browser"}},
	{ID: "watch", Title: "定期スキャン（脆弱性・使われていないコード・重複・ルールの見直し時期を毎晩）"},
	{ID: "atlassian", Title: "Jira・Bitbucket（Webhook の受信エンドポイント・PR の出口の設定と見本、Bitbucket Pipelines）", Files: []string{
		"harness/examples/integrations.json", "harness/examples/jira-webhook.json", "harness/examples/bitbucket-pipelines.yml"}},
	{ID: "night", Title: "夜間モードの安全線（予算・1チケット1PR・人の承認が要る場所）"},
}

// InstallOptions は install の指定。
type InstallOptions struct {
	Target string
	With   []string // base 以外に入れるコンポーネント
	DryRun bool
	Out    io.Writer
}

// Manifest はインストール先の harness/installed.json。
type Manifest struct {
	HarnessLab struct {
		Repo   string `json:"repo"`
		Commit string `json:"commit"`
	} `json:"harnessLab"`
	InstalledAt string         `json:"installedAt"`
	Parts       []string       `json:"parts"`
	Files       []ManifestFile `json:"files"`
}

// ManifestFile は入れた1ファイル。
type ManifestFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Part   string `json:"part"`
}

const manifestPath = "harness/installed.json"

func sha(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

func partByID(id string) (Part, bool) {
	for _, p := range Parts {
		if p.ID == id {
			return p, true
		}
	}
	return Part{}, false
}

// AskParts は、端末から動かしているときにコンポーネントを1つずつ聞く（y で入れる）。
func AskParts(in io.Reader, out io.Writer) []string {
	var with []string
	r := bufio.NewReader(in)
	for _, p := range Parts[1:] {
		fmt.Fprintf(out, "  %s を入れますか？ [y/N] ", p.Title)
		line, _ := r.ReadString('\n')
		if a := strings.ToLower(strings.TrimSpace(line)); a == "y" || a == "yes" {
			with = append(with, p.ID)
		}
	}
	return with
}

// Install は root（harness-lab）のハーネスを opt.Target に入れる。ぶつかるファイルが1つでもあれば、何も書かずに止める。
func Install(root string, opt InstallOptions) error {
	out := opt.Out
	if out == nil {
		out = os.Stdout
	}
	target, err := filepath.Abs(opt.Target)
	if err != nil {
		return err
	}
	if !exists(filepath.Join(target, ".git")) {
		return fmt.Errorf("%s は git のリポジトリではありません（インストール先で git init してから）", target)
	}
	if same, _ := filepath.Abs(root); same == target {
		return fmt.Errorf("ファクトリーの本体（harness-lab）そのものには入れられません")
	}
	if exists(filepath.Join(target, manifestPath)) {
		return fmt.Errorf("もう入っています（%s）。入れ直すなら先に factory uninstall", manifestPath)
	}
	parts := []string{"base"}
	for _, w := range opt.With {
		w = strings.TrimSpace(w)
		if w == "" || w == "base" {
			continue
		}
		if _, ok := partByID(w); !ok {
			return fmt.Errorf("知らないコンポーネントです: %s（選べるのは %s）", w, partIDs())
		}
		parts = append(parts, w)
	}
	files, err := plannedFiles(root, target, parts)
	if err != nil {
		return err
	}
	// 入れる前に、全部のファイルについて「新しく足す・同じ中身がある・ぶつかる」を決める
	var add, same, clash []string
	for _, rel := range sortedKeys(files) {
		cur, err := os.ReadFile(filepath.Join(target, filepath.FromSlash(rel)))
		switch {
		case err != nil:
			add = append(add, rel)
		case sha(cur) == sha(files[rel].body):
			same = append(same, rel)
		default:
			clash = append(clash, rel)
		}
	}
	fmt.Fprintf(out, "コンポーネント：%s\n", strings.Join(parts, "、"))
	for _, rel := range add {
		fmt.Fprintf(out, "  足す       %s\n", rel)
	}
	for _, rel := range same {
		fmt.Fprintf(out, "  そのまま   %s（同じ中身がもうある。消すときも残す）\n", rel)
	}
	for _, rel := range clash {
		fmt.Fprintf(out, "  ぶつかる   %s\n", rel)
		cur, _ := os.ReadFile(filepath.Join(target, filepath.FromSlash(rel)))
		fmt.Fprint(out, shortDiff(string(cur), string(files[rel].body), 12))
	}
	if len(clash) > 0 {
		return fmt.Errorf("%d 個のファイルがもうあって中身が違うので、何も入れずに止めました。違いを見て、自分のファイルを移すか消してから入れ直してください", len(clash))
	}
	if opt.DryRun {
		fmt.Fprintf(out, "（お試し：%d 個を足すところでした。何も書いていません）\n", len(add))
		return nil
	}
	m := Manifest{InstalledAt: time.Now().Format(time.RFC3339), Parts: parts}
	m.HarnessLab.Repo, m.HarnessLab.Commit = harnessLabSource(root)
	for _, rel := range add {
		f := files[rel]
		p := filepath.Join(target, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p, f.body, f.mode); err != nil {
			return err
		}
		m.Files = append(m.Files, ManifestFile{Path: rel, SHA256: sha(f.body), Part: f.part})
	}
	b, _ := json.MarshalIndent(m, "", "  ")
	if err := os.WriteFile(filepath.Join(target, manifestPath), append(b, '\n'), 0o644); err != nil {
		return err
	}
	fmt.Fprintf(out, "✔ %d 個を入れました。入れたものの一覧は %s、次にやることは HARNESS.md\n", len(add), manifestPath)
	return nil
}

// Uninstall は harness/installed.json にあるファイルのうち、入れたときのままのものだけを消す。
func Uninstall(target string, dryRun bool, out io.Writer) error {
	if out == nil {
		out = os.Stdout
	}
	b, err := os.ReadFile(filepath.Join(target, manifestPath))
	if err != nil {
		return fmt.Errorf("%s がありません（factory install で入れたものではない）", manifestPath)
	}
	var m Manifest
	if err := json.Unmarshal(b, &m); err != nil {
		return fmt.Errorf("%s が読めません: %w", manifestPath, err)
	}
	var kept []string
	removed := 0
	for _, f := range m.Files {
		p := filepath.Join(target, filepath.FromSlash(f.Path))
		cur, err := os.ReadFile(p)
		switch {
		case err != nil:
			fmt.Fprintf(out, "  もうない     %s\n", f.Path)
		case sha(cur) != f.SHA256:
			kept = append(kept, f.Path)
			fmt.Fprintf(out, "  残す         %s（入れたあとに書き換えられている）\n", f.Path)
		default:
			removed++
			fmt.Fprintf(out, "  消す         %s\n", f.Path)
			if !dryRun {
				if err := os.Remove(p); err != nil {
					return err
				}
				removeEmptyDirs(target, filepath.Dir(p))
			}
		}
	}
	if dryRun {
		fmt.Fprintf(out, "（お試し：%d 個を消すところでした。何も消していません）\n", removed)
		return nil
	}
	if err := os.Remove(filepath.Join(target, manifestPath)); err != nil {
		return err
	}
	removeEmptyDirs(target, filepath.Join(target, "harness"))
	fmt.Fprintf(out, "✔ %d 個を消しました", removed)
	if len(kept) > 0 {
		fmt.Fprintf(out, "。書き換えられていた %d 個は残しました（いらなければ自分で消す）：%s", len(kept), strings.Join(kept, "、"))
	}
	fmt.Fprintln(out)
	return nil
}

func removeEmptyDirs(stop, dir string) {
	for dir != stop && strings.HasPrefix(dir, stop) {
		if err := os.Remove(dir); err != nil { // 空でなければ消えない
			return
		}
		dir = filepath.Dir(dir)
	}
}

type plannedFile struct {
	body []byte
	mode os.FileMode
	part string
}

// plannedFiles は入れるファイルの中身を全部作る（まだ書かない）。
func plannedFiles(root, target string, parts []string) (map[string]plannedFile, error) {
	files := map[string]plannedFile{}
	put := func(rel string, body []byte, part string) {
		mode := os.FileMode(0o644)
		if strings.HasSuffix(rel, ".sh") || strings.HasPrefix(rel, "harness/hooks/") {
			mode = 0o755
		}
		files[rel] = plannedFile{body, mode, part}
	}
	for _, id := range parts {
		p, _ := partByID(id)
		for _, item := range p.Files {
			err := filepath.WalkDir(filepath.Join(root, filepath.FromSlash(item)), func(path string, d fs.DirEntry, err error) error {
				if err != nil || d.IsDir() {
					return err
				}
				rel, _ := filepath.Rel(root, path)
				rel = filepath.ToSlash(rel)
				b, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				put(rel, adaptForTarget(rel, b), id)
				return nil
			})
			if err != nil {
				return nil, fmt.Errorf("%s を読めません: %w", item, err)
			}
		}
	}
	tmpl := func(name string) ([]byte, error) {
		return os.ReadFile(filepath.Join(root, "harness", "templates", name))
	}
	for name, to := range map[string]string{
		"README.md": "HARNESS.md", "goals.md": "harness/goals.md", "lessons.md": "harness/lessons.md",
		"review-log.md": "harness/review-log.md", "architecture.json": "harness/architecture.json",
		"banned-patterns.json": "harness/banned-patterns.json", "factory.sh": "factory.sh", "factory.ps1": "factory.ps1",
	} {
		b, err := tmpl(name)
		if err != nil {
			return nil, err
		}
		put(to, b, "base")
	}
	agents, err := tmpl("AGENTS.md")
	if err != nil {
		return nil, err
	}
	put("AGENTS.md", []byte(strings.Replace(string(agents), "<!-- parts -->", partsList(parts), 1)), "base")
	web := detectWebDir(target)
	cfg, err := installConfig(root, parts, web, exists(filepath.Join(target, "go.mod")))
	if err != nil {
		return nil, err
	}
	put("harness/factory.json", cfg, "base")
	repo, commit := harnessLabSource(root)
	put(".github/workflows/factory.yml", []byte(installWorkflow(repo, commit, web, parts)), "base")
	return files, nil
}

// adaptForTarget は、サンプルのアプリの場所を書いた行を、インストール先でも通じる書き方に直す。
func adaptForTarget(rel string, b []byte) []byte {
	s := string(b)
	switch {
	case rel == ".claude/settings.json":
		return dropLines(b, "app/")
	case strings.HasSuffix(rel, "worker.md") || strings.HasSuffix(rel, "worker.agent.md"):
		s = strings.ReplaceAll(s, "`app/api/internal/**` か `app/web/src/**`（テストファイルを除く）", "`harness/factory.json` の `agentWritable` の場所（テストファイルを除く）")
	case strings.HasSuffix(rel, "manager.md") || strings.HasSuffix(rel, "manager.agent.md"):
		s = strings.ReplaceAll(s, `"touches":["app/…"]`, `"touches":["…"]`)
	}
	return []byte(s)
}

func dropLines(b []byte, sub string) []byte {
	var keep []string
	for _, l := range strings.Split(string(b), "\n") {
		if !strings.Contains(l, sub) {
			keep = append(keep, l)
		}
	}
	return []byte(strings.Join(keep, "\n"))
}

func partsList(parts []string) string {
	var b strings.Builder
	for _, p := range Parts {
		mark := "入っていない"
		for _, id := range parts {
			if id == p.ID {
				mark = "入っている"
			}
		}
		fmt.Fprintf(&b, "- %s：%s（`%s`）\n", p.Title, mark, p.ID)
	}
	return strings.TrimSuffix(b.String(), "\n")
}

func partIDs() string {
	var ids []string
	for _, p := range Parts[1:] {
		ids = append(ids, p.ID)
	}
	return strings.Join(ids, "・")
}

// detectWebDir は、インストール先で画面（package.json）がありそうなフォルダを探す（なければ空）。
func detectWebDir(target string) string {
	for _, c := range []string{".", "web", "app/web", "frontend", "client", "ui"} {
		if exists(filepath.Join(target, c, "package.json")) {
			if c == "." {
				return "."
			}
			return c
		}
	}
	return ""
}

// installConfig はインストール先の harness/factory.json を作る。アプリに固有の設定は持っていかず、選ばなかったコンポーネントのチェックは外す。
func installConfig(root string, parts []string, web string, hasGo bool) ([]byte, error) {
	b, err := os.ReadFile(filepath.Join(root, "harness", "factory.json"))
	if err != nil {
		return nil, err
	}
	var src map[string]json.RawMessage
	if err := json.Unmarshal(b, &src); err != nil {
		return nil, err
	}
	has := map[string]bool{}
	for _, p := range parts {
		has[p] = true
	}
	skip := []string{"go-fuzz", "go-mutation"} // 対象のパッケージを決めてから外す（mutation.goPackages）
	for _, p := range Parts {
		if !has[p.ID] {
			skip = append(skip, p.Steps...)
		}
	}
	if web == "" {
		skip = append(skip, "web-*", "e2e", "recording", "explore", "agent-browser")
	}
	if !hasGo {
		skip = append(skip, "go-*") // go.mod がない（Go のコードがない）なら Go のチェックは外す
	}
	out := map[string]any{
		"_説明": "factory install で作った設定。agentWritable（AIが触ってよい場所）と protected を自分のリポジトリに合わせる。どのコンポーネントが入っているかは harness/installed.json（HARNESS.md）",
		"protected": []string{"**/*_test.go", "tickets/**", "harness/**", ".github/**", ".claude/**",
			"AGENTS.md", "CLAUDE.md", "HARNESS.md", "factory.sh", "factory.ps1", "go.mod", "go.sum", ".gitignore", ".gitattributes"},
		"agentWritable": []string{},
		"agentNewTests": []string{"**/*_test.go"},
		"webDir":        web,
		"coverage":      map[string]any{"goMinPercent": 0, "goPackages": "./..."},
		"gate":          map[string]any{"_skip": "使わないチェック。ファズとミューテーションは対象のパッケージ（mutation.goPackages）を決めてから外す", "skip": dedupe(skip)},
	}
	keep := []string{"maxAttempts", "budget", "agentTimeoutMinutes", "agentCommand", "agents", "agentEnvAllow", "agentDenyCommands",
		"evidenceRoot", "workRoot", "largeChangeLines", "agentsMdMaxLines", "manager", "team", "secrets"} // size は写さない（harness-lab の見逃しの一覧はファクトリーのコードのもの）
	if has["watch"] {
		keep = append(keep, "watch")
	}
	if has["night"] {
		keep = append(keep, "night")
	}
	if has["browse"] {
		keep = append(keep, "browse")
	}
	if has["atlassian"] {
		if ex, err := os.ReadFile(filepath.Join(root, "harness", "examples", "integrations.json")); err == nil {
			var v struct {
				Integrations json.RawMessage `json:"integrations"`
			}
			if json.Unmarshal(ex, &v) == nil && len(v.Integrations) > 0 {
				out["integrations"] = v.Integrations // 見本のまま。workspace と repo を自分のものに書き換える
			}
		}
	}
	for _, k := range keep {
		if v, ok := src[k]; ok {
			out[k] = v
		}
	}
	return json.MarshalIndent(out, "", "  ")
}

func dedupe(xs []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, x := range xs {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}

var remoteRepo = regexp.MustCompile(`github\.com[:/]([^/]+/[^/.]+?)(?:\.git)?$`)

// harnessLabSource は、CI が取り出す harness-lab の場所（owner/name）と版（コミット）。
func harnessLabSource(root string) (string, string) {
	repo := "Youcan5142/harness-lab"
	if u, err := Git(root, "remote", "get-url", "origin"); err == nil {
		if m := remoteRepo.FindStringSubmatch(strings.TrimSpace(u)); m != nil {
			repo = m[1]
		}
	}
	commit, _ := Git(root, "rev-parse", "HEAD")
	return repo, strings.TrimSpace(commit)
}

// installWorkflow はインストール先の CI。harness-lab を決まった版で .harness-lab に取り出してから、同じステージを回す。
func installWorkflow(repo, commit, web string, parts []string) string {
	has := map[string]bool{}
	for _, p := range parts {
		has[p] = true
	}
	setup := fmt.Sprintf(`      - uses: actions/checkout@v4
      - uses: actions/checkout@v4 # ファクトリーの本体（版は harness/installed.json と同じ）
        with: { repository: %s, ref: %s, path: .harness-lab }
      - uses: actions/setup-go@v5
        with: { go-version: "1.27.x", check-latest: true }
`, repo, commit)
	if web != "" {
		setup += fmt.Sprintf(`      - uses: actions/setup-node@v4
        with: { node-version: 22 }
      - run: npm ci --no-audit --no-fund
        working-directory: %s
`, web)
	}
	var b strings.Builder
	b.WriteString(`# ファクトリーの CI（factory install で入れたもの）。手元の ./factory.sh と同じステージを回す。
name: factory

on:
  push:
    branches: [main]
  pull_request:
  schedule:
    - cron: "0 18 * * *" # 毎日 03:00（日本時間）
  workflow_dispatch:

permissions:
  contents: read

concurrency:
  group: factory-${{ github.ref }}
  cancel-in-progress: true

jobs:
  pr:
    if: github.event_name != 'schedule'
    runs-on: ubuntu-latest
    timeout-minutes: 20
    steps:
`)
	b.WriteString(setup)
	b.WriteString(`      - run: ./factory.sh gate --stage smoke
      - run: ./factory.sh gate --stage pr
`)
	if has["e2e"] || has["explore"] || has["watch"] || has["browse"] {
		b.WriteString(`
  nightly:
    if: github.event_name == 'schedule' || github.event_name == 'workflow_dispatch'
    runs-on: ubuntu-latest
    timeout-minutes: 60
    env:
      CI: "true"
    steps:
`)
		b.WriteString(setup)
		if web != "" && (has["e2e"] || has["explore"] || has["browse"]) {
			fmt.Fprintf(&b, "      - run: npx playwright install --with-deps chromium\n        working-directory: %s\n", web)
		}
		b.WriteString("      - run: ./factory.sh gate --stage nightly\n")
		if has["watch"] {
			b.WriteString("      - run: ./factory.sh gate --stage watch\n")
		}
		if has["browse"] && web != "" {
			b.WriteString("      - run: ./factory.sh gate --stage browse\n")
		}
	}
	b.WriteString(`
  windows:
    if: github.event_name != 'schedule'
    runs-on: windows-latest
    timeout-minutes: 30
    defaults:
      run:
        shell: pwsh
    steps:
`)
	b.WriteString(setup)
	b.WriteString("      - run: ./factory.ps1 gate --stage pr\n")
	return b.String()
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// shortDiff は2つの中身の違いを、頭から max 行まで見せる（- が今のファイル、+ が入れようとした中身）。
func shortDiff(cur, want string, max int) string {
	a, b := strings.Split(cur, "\n"), strings.Split(want, "\n")
	var out strings.Builder
	shown := 0
	for i := 0; i < len(a) || i < len(b); i++ {
		var x, y string
		if i < len(a) {
			x = a[i]
		}
		if i < len(b) {
			y = b[i]
		}
		if x == y {
			continue
		}
		if shown >= max {
			out.WriteString("      …\n")
			break
		}
		if i < len(a) {
			fmt.Fprintf(&out, "      - %d: %s\n", i+1, x)
		}
		if i < len(b) {
			fmt.Fprintf(&out, "      + %d: %s\n", i+1, y)
		}
		shown++
	}
	return out.String()
}
