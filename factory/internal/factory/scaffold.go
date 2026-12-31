package factory

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Scaffold は、このリポジトリのハーネス（ガイドとセンサーの一式）を、新しいリポジトリに写す。
// サンプルのアプリ（app/）・チケットの実物・説明ページは写さない。アプリに固有の設定は、harness/templates/
// のひな形に差し替える。写したあとの手順は、写した先の HARNESS.md に書いてある。

// scaffoldCopy はそのまま写すもの（ディレクトリは中身ごと）。
var scaffoldCopy = []string{
	"CLAUDE.md", ".gitattributes", ".gitignore", "factory.sh", "factory.ps1", "go.sum",
	"factory",
	".claude/settings.json", ".claude/agents",
	".claude/skills/design-principles", ".claude/skills/empirical-research", ".claude/skills/project-goals", ".claude/skills/browser-tools", ".claude/skills/debugging",
	".github/agents", ".github/copilot-instructions.md", ".github/hooks", ".github/PULL_REQUEST_TEMPLATE.md",
	"harness/principles.md", "harness/review-prompt.md", "harness/hooks",
	"tickets/TEMPLATE.md",
}

// scaffoldTemplates は harness/templates/ から写すもの（ひな形 → 写した先の場所）。
var scaffoldTemplates = map[string]string{
	"README.md":            "HARNESS.md",
	"AGENTS.md":            "AGENTS.md",
	"goals.md":             "harness/goals.md",
	"lessons.md":           "harness/lessons.md",
	"architecture.json":    "harness/architecture.json",
	"banned-patterns.json": "harness/banned-patterns.json",
	"factory.yml":          ".github/workflows/factory.yml",
	"review-log.md":        "harness/review-log.md",
}

// scaffoldKeepConfig は harness/factory.json からそのまま持っていく設定（アプリに固有でないもの）。
var scaffoldKeepConfig = []string{
	"maxAttempts", "budget", "agentTimeoutMinutes", "agentCommand", "agents", "agentEnvAllow", "agentDenyCommands",
	"evidenceRoot", "workRoot", "largeChangeLines", "agentsMdMaxLines", "manager", "night", "watch", "browse", "team",
}

// scaffoldSkip は、写した先にアプリ（画面・ファズ・ミューテーションの対象）がまだないので外しておく手。
var scaffoldSkip = []string{"go-test-*", "web-*", "e2e", "recording", "explore", "agent-browser", "go-fuzz", "go-mutation"}

// Scaffold は root のハーネスを dest に写す。module は写した先の Go のモジュール名。
func Scaffold(root, dest, module string, force bool) ([]string, error) {
	if module == "" || strings.ContainsAny(module, " \t\"'") {
		return nil, fmt.Errorf("--module に Go のモジュール名を書いてください（例：example.com/team/app）")
	}
	dest, err := filepath.Abs(dest)
	if err != nil {
		return nil, err
	}
	if entries, err := os.ReadDir(dest); err == nil && len(entries) > 0 && !force {
		for _, e := range entries {
			if e.Name() != ".git" {
				return nil, fmt.Errorf("%s は空ではありません（上書きしてよければ --force）", dest)
			}
		}
	}
	srcMod := strings.TrimSpace(Run(root, time.Minute, nil, "go", "list", "-m").Output)
	if srcMod == "" {
		return nil, fmt.Errorf("写し元の go.mod が読めません")
	}
	var wrote []string
	write := func(rel string, b []byte) error {
		p := filepath.Join(dest, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		mode := os.FileMode(0o644)
		if strings.HasSuffix(rel, ".sh") || strings.HasPrefix(rel, "harness/hooks/") {
			mode = 0o755
		}
		wrote = append(wrote, rel)
		return os.WriteFile(p, b, mode)
	}
	importPath := regexp.MustCompile(`"` + regexp.QuoteMeta(srcMod) + `/`)
	for _, item := range scaffoldCopy {
		src := filepath.Join(root, filepath.FromSlash(item))
		err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			rel, _ := filepath.Rel(root, p)
			rel = filepath.ToSlash(rel)
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			switch {
			case strings.HasSuffix(rel, ".go"):
				b = importPath.ReplaceAll(b, []byte(`"`+module+`/`))
			case rel == ".claude/settings.json":
				b = dropLines(b, "app/") // サンプルのアプリの場所は写さない
			}
			return write(rel, b)
		})
		if err != nil {
			return nil, fmt.Errorf("%s を写せません: %w", item, err)
		}
	}
	for from, to := range scaffoldTemplates {
		b, err := os.ReadFile(filepath.Join(root, "harness", "templates", from))
		if err != nil {
			return nil, err
		}
		if err := write(to, b); err != nil {
			return nil, err
		}
	}
	cfg, err := scaffoldConfig(root)
	if err != nil {
		return nil, err
	}
	if err := write("harness/factory.json", cfg); err != nil {
		return nil, err
	}
	gomod, err := scaffoldGoMod(root, module)
	if err != nil {
		return nil, err
	}
	if err := write("go.mod", gomod); err != nil {
		return nil, err
	}
	if err := write("tickets/README.md", []byte("# チケット\n\n`tickets/<ID>/ticket.md` に1枚ずつ置く。書き方は [TEMPLATE.md](TEMPLATE.md)。\n")); err != nil {
		return nil, err
	}
	sort.Strings(wrote)
	return wrote, nil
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

// scaffoldConfig は写した先の harness/factory.json を作る。アプリに固有の設定は外し、守る場所は一般的なものにする。
func scaffoldConfig(root string) ([]byte, error) {
	b, err := os.ReadFile(filepath.Join(root, "harness", "factory.json"))
	if err != nil {
		return nil, err
	}
	var src map[string]json.RawMessage
	if err := json.Unmarshal(b, &src); err != nil {
		return nil, err
	}
	out := map[string]any{
		"_説明": "ひな形から作った設定。agentWritable と protected を自分のコードに合わせる。画面があるなら webDir を書き、gate.skip から web-* などを外す（HARNESS.md）",
		"protected": []string{"**/*_test.go", "tickets/**", "harness/**", "factory/**", ".github/**", ".claude/**",
			"AGENTS.md", "CLAUDE.md", "HARNESS.md", "factory.sh", "factory.ps1", "go.mod", "go.sum", ".gitignore", ".gitattributes"},
		"agentWritable": []string{"internal/**", "cmd/**"},
		"agentNewTests": []string{"**/*_test.go"},
		"webDir":        "",
		"coverage":      map[string]any{"goMinPercent": 0, "goPackages": "./internal/..."},
		"gate":          map[string]any{"_skip": "アプリのコードとテストができたら go-test-* を外す。画面ができたら web-* などを外す", "skip": scaffoldSkip},
	}
	for _, k := range scaffoldKeepConfig {
		if v, ok := src[k]; ok {
			out[k] = v
		}
	}
	return json.MarshalIndent(out, "", "  ")
}

// scaffoldGoMod は写した先の go.mod。Go の版と、工場が使う道具（tool の行）と依存は写し元と同じにする。
func scaffoldGoMod(root, module string) ([]byte, error) {
	b, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(b), "\n")
	for i, l := range lines {
		if strings.HasPrefix(l, "module ") {
			lines[i] = "module " + module
			break
		}
	}
	return []byte(strings.Join(lines, "\n")), nil
}
