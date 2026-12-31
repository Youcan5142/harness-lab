// ファクトリーツールの入口。使い方は README.md と docs/walkthrough.html を参照。
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"harness-lab/factory/internal/factory"
)

const usage = `使い方:
  factory visual [--base origin/main] [--approved]
                                                 画面を変えたPRは、人が見た目を見て OK（ラベル）を出すまで落とす
  factory run --ticket T-001 [--agent copilot] [--member alice] [--mode night] [--base ai/alice/T-001] [--max-cost 1.5] [--max-tokens 800000]
                                                 1チケットをファクトリーに流す（隔離→Red確認→AI→チェック→検証→記録）。予算に届いたら止める
                                                 --agent は harness/factory.json の agents の名前（mock・copilot・claude）か、空白を含むシェルのコマンド
  factory tickets [check|reset --ticket T-001]     チケットの担当・ステータス・タグを見る／規約どおりか確かめる／最初の状態に戻す
  factory import-ticket --json t.json [--force]  外から受け取ったチケット（JSON）を tickets/<ID>/ticket.md にする（- なら標準入力）
  factory gate --stage smoke|pr|nightly|record|explore|watch|browse [--base origin/main]
                                                 決定論のチェックをステージごとに回す。record は画面の変更を録画で確かめる
                                                 explore はプロパティベーステスト：画面を手順を決めずに操作し、プロパティ（app/web/explore/properties.ts）が破れないか探す
                                                 watch は定期スキャン（脆弱性・使われていないコード）、browse は agent-browser の動作確認
  factory guard [--base origin/main] [--author ai|human] [--risk low|medium|high] [--approved]
                                                  保護ファイル・テストの弱体化・リスクを調べる（CI用）
  factory skill-eval [--base HEAD] [--tickets T-001,T-002,T-004] [--ablate <スキル名>]
                                                 スキルの旧版と新版を見分けのつかない形で比べる。悪くなったら採らない（終了コード 3）
  factory queue [add --branch B --approved-by M [--ticket ID] | run]
                                                 マージキュー：人が承認したブランチを最大3本まとめて検証し、落ちたら半分ずつ調べて原因だけ差し戻す
  factory precedent --pattern RE [--add-rule ID --message …]
                                                 悪い前例を探す。残っていなければカスタム Lint ルールに足す（バグを直したら、同じ書き方も消す）
  factory manager report|decide|apply             マネージャー：案と日報を出す／人が承認する（--id P01 --by alice [--reject]）／承認した案だけ反映する
  factory lessons [--threshold 3]                 記録から、くり返している失敗とルール化の候補を出す
  factory sensors                                 センサーのテスト：わざと壊して、各チェックが本当に発火するか確かめる（最後にハーネスのカバレッジ）
  factory serve [--addr 127.0.0.1:8080]           アプリを立てる（harness/factory.json の browse.server）。ワーカーが agent-browser で触るときに使う
  factory jira-webhook [--addr 127.0.0.1:8765]   Jira の Webhook を受けてチケットを取り込む（JIRA_WEBHOOK_SECRET で署名を確かめる）
  factory publish --ticket T-001 [--member alice] [--remote origin] [--dry-run]
                                                 合格したブランチを push し、Bitbucket に PR を作り、Jira に書き戻す（人が差分を見てから）
  factory fake-atlassian [--addr 127.0.0.1:8790] 偽の Jira・Bitbucket を立てる（本物がない場所で通しで試す）
  factory install --target DIR [--with e2e,explore,browse,watch,night,atlassian] [--base-only] [--dry-run]
                                                 ハーネスをほかのリポジトリに入れる（ファクトリーの本体は入れない）。--with を省くと1つずつ聞く
                                                 もうあって中身が違うファイルがあれば、何も書かずに違いを見せて止まる
  factory uninstall [--target DIR] [--dry-run]    install で入れたものだけを外す（書き換えたファイルは残して知らせる）
  factory install-hooks                           git のコミット前フック（smokeステージ）を有効にする
  factory hook-protect / hook-stop                Claude Code のフック用（.claude/settings.json から呼ぶ）
  factory hook-copilot                            GitHub Copilot の preToolUse フック用（.github/hooks/factory.json から呼ぶ）
`

func main() { os.Exit(run(os.Args[1:])) }

func opt(args []string, name, def string) string {
	for i, a := range args {
		if a == name && i+1 < len(args) {
			return args[i+1]
		}
	}
	return def
}

func first(args []string) string {
	if len(args) > 0 {
		return args[0]
	}
	return ""
}

// isTerminal は、入力が人の端末か（パイプや CI ではないか）。
func isTerminal(f *os.File) bool {
	st, err := f.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}

func flag(args []string, name string) bool {
	for _, a := range args {
		if a == name {
			return true
		}
	}
	return false
}

// commands はファクトリーのサブコマンドの一覧。中身は commands.go（1コマンド1関数）。
var commands map[string]func(root string, cfg *factory.Config, rest []string) int

func init() {
	commands = map[string]func(root string, cfg *factory.Config, rest []string) int{
		"gate":           cmdGate,
		"visual":         cmdVisual,
		"guard":          cmdGuard,
		"run":            cmdRun,
		"import-ticket":  cmdImportTicket,
		"tickets":        cmdTickets,
		"skill-eval":     cmdSkillEval,
		"queue":          cmdQueue,
		"precedent":      cmdPrecedent,
		"manager":        cmdManager,
		"lessons":        cmdLessons,
		"install":        cmdInstall,
		"uninstall":      cmdUninstall,
		"serve":          cmdServe,
		"jira-webhook":   cmdJiraWebhook,
		"publish":        cmdPublish,
		"fake-atlassian": cmdFakeAtlassian,
		"sensors":        cmdSensors,
		"install-hooks":  cmdInstallHooks,
		"hook-protect":   cmdHookProtect,
		"hook-copilot":   cmdHookCopilot,
		"hook-stop":      cmdHookStop,
	}
}

func run(args []string) int {
	if len(args) == 0 {
		fmt.Print(usage)
		return 0
	}
	if args[0] == "mock-agent" {
		return factory.MockAgent()
	}
	if args[0] == "mock-manager" {
		return factory.MockManager()
	}
	if args[0] == "handoff-agent" || args[0] == "handoff-manager" {
		return factory.HandoffAgent(2 * time.Second)
	}
	root, err := factory.Git(".", "rev-parse", "--show-toplevel")
	if err != nil {
		fmt.Fprintln(os.Stderr, "git のリポジトリの中で実行してください")
		return 1
	}
	// ファクトリーが作るもの（エビデンス・ worktree ・ビルドした道具）は .factory/ に置き、git には入れない。ハーネスをインストール先の
	// .gitignore を書き換えずに済むよう、.factory/ の中に「全部無視」の印を置く
	if err := os.MkdirAll(filepath.Join(root, ".factory"), 0o755); err == nil {
		ig := filepath.Join(root, ".factory", ".gitignore")
		if _, err := os.Stat(ig); err != nil {
			_ = os.WriteFile(ig, []byte("*\n"), 0o644)
		}
	}
	cfg, err := factory.LoadConfig(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	rest := args[1:]
	if cmd, ok := commands[args[0]]; ok {
		return cmd(root, cfg, rest)
	}
	fmt.Print(usage)
	return 1
}

// manager はマネージャー：案を出す（report）・人が承認する（decide）・承認した案だけ反映する（apply）。
func manager(root string, cfg *factory.Config, rest []string) int {
	sub := first(rest)
	tr := factory.TrackerFor(root, cfg)
	file := opt(rest, "--file", "")
	if file == "" && sub != "report" {
		f, err := factory.LatestProposals(root, cfg)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		file = f
	}
	switch sub {
	case "report":
		set, path, err := factory.ManagerReport(root, cfg, tr, tr.Dir, opt(rest, "--agent", ""))
		if err != nil {
			fmt.Fprintln(os.Stderr, "✖", err)
			if errors.Is(err, factory.ErrManagerTouched) {
				return 7
			}
			return 1
		}
		fmt.Print(set.Markdown(cfg))
		fmt.Printf("\n✔ 案 %d 件と日報を %s に書きました。反映するには、人が承認してから apply\n", len(set.Proposals), path)
		return 0
	case "decide":
		d := "approve"
		if hasFlag(rest, "--reject") {
			d = "reject"
		}
		if err := factory.ManagerDecide(root, cfg, file, opt(rest, "--id", ""), opt(rest, "--by", ""), d, opt(rest, "--note", "")); err != nil {
			fmt.Fprintln(os.Stderr, "✖", err)
			return 1
		}
		fmt.Printf("✔ %s を %s が %s（記録：%s）\n", opt(rest, "--id", ""), opt(rest, "--by", ""), map[string]string{"approve": "承認", "reject": "却下"}[d], cfg.Manager.Dir+"/decisions.jsonl")
		return 0
	case "apply":
		n, skipped, err := factory.ManagerApply(root, cfg, tr, file)
		if err != nil {
			fmt.Fprintln(os.Stderr, "✖", err)
			return 1
		}
		fmt.Printf("✔ 承認された案のうち %d 件を反映、%d 件を飛ばしました（承認のない案は何もしていません）\n", n, skipped)
		return 0
	}
	fmt.Println("使い方: manager report [--agent CMD] | manager decide --id P01 --by <メンバー> [--reject] [--note …] [--file F] | manager apply [--file F]")
	return 1
}

func hasFlag(args []string, name string) bool {
	for _, a := range args {
		if a == name {
			return true
		}
	}
	return false
}

// precedent は悪い前例を探す。--add-rule を付けると、同じ書き方がもう残っていないときだけカスタム Lint ルールに足す。
func precedent(root string, rest []string) int {
	pattern := opt(rest, "--pattern", "")
	if pattern == "" {
		fmt.Println("使い方: precedent --pattern '正規表現' [--files 'app/**/*.go'] [--except '**/*_test.go'] [--add-rule ID --message '修正方法まで書く']")
		return 1
	}
	split := func(v string) []string {
		if v == "" {
			return nil
		}
		return strings.Split(v, ",")
	}
	files, except := split(opt(rest, "--files", "app/**")), split(opt(rest, "--except", "**/*_test.go,**/*.test.ts,**/*.test.tsx"))
	if id := opt(rest, "--add-rule", ""); id != "" {
		err := factory.AddBannedRule(root, factory.BannedRule{ID: id, Pattern: pattern, Files: files, Except: except,
			Message: opt(rest, "--message", ""), Origin: opt(rest, "--origin", "precedent で前例を消してから足した")})
		if err != nil {
			fmt.Fprintln(os.Stderr, "✖", err)
			return 3
		}
		fmt.Printf("✔ カスタム Lint ルール %s を harness/banned-patterns.json に足しました。人がレビューしてコミットしてください\n", id)
		return 0
	}
	hits, err := factory.PrecedentHits(root, pattern, files, except)
	if err != nil {
		fmt.Fprintln(os.Stderr, "✖", err)
		return 1
	}
	if len(hits) == 0 {
		fmt.Println("✔ 同じ書き方はもう残っていません。--add-rule でカスタム Lint ルールにできます")
		return 0
	}
	fmt.Printf("同じ書き方が %d か所あります。直してから --add-rule でカスタム Lint ルールにします:\n", len(hits))
	for _, h := range hits {
		fmt.Println("  " + h)
	}
	return 3
}

func orDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}
