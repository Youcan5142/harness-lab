package factory

import (
	"fmt"
	"regexp"
	"strings"
)

// FixHint はステージごとの「修正方法」。エラー文に修正方法まで書くと、Markdownの指示よりよく守られる（Böckeler、OpenAI）。
func FixHint(id string) string {
	switch {
	case id == "go-build" || id == "go-vet":
		return "表示されたファイルと行のエラーを直す。"
	case id == "gofmt":
		return "`gofmt -w` を worktree で実行すると直る。"
	case id == "go-lint" || id == "web-lint":
		return "各行の終わりのかっこ（errcheck・no-debugger など）が指摘の名前。その名前で調べて書き方を直す。設定（.golangci.yml・.oxlintrc.json）は変えない。"
	case id == "arch":
		return "各行の [決まりの名前] のあとに理由が書いてある。import をやめて、決まりが許す層を通す（例：通信は api.ts に足して、それを呼ぶ）。"
	case id == "secrets":
		return "鍵や秘密の値をファイルから消し、環境変数から読むようにする。値そのものはどこにも書かない。"
	case id == "go-size":
		return "長い関数は意味のまとまりごとに小さな関数に分ける。分岐が多いなら、表（map）や早めの return で減らす。引数が多いなら構造体にまとめる。"
	case id == "banned":
		return "各行の [ルール名] のあとに修正方法が書いてある。そのとおり直す。"
	case id == "docs":
		return "AGENTS.md は目次なので、長くなった中身は docs/ や harness/ に移してリンクだけ残す。役割の定義は .claude/agents と .github/agents の両方を同じ本文にする。禁止コマンドは harness/factory.json と .claude/settings.json の両方に書く。"
	case strings.HasPrefix(id, "go-test") || strings.HasPrefix(id, "web-test"):
		return "落ちたテスト名と、期待値（want / expected）・実際の値（got / received）を見て実装を直す。テストは変更禁止。" +
			"カバレッジ不足なら、チケットにない機能や通らない分岐を足していないか見直して、不要なコードを消す。"
	case id == "web-typecheck":
		return "型エラーを直す。any や as で黙らせない。"
	case id == "web-format":
		return "`npx prettier --write .` を app/web で実行すると直る。"
	case id == "explore":
		return "破れたプロパティの名前・画面の値・直前の操作を見て実装を直す。プロパティ（app/web/explore/）は変更禁止。" +
			"同じ操作は表示された EXPLORE_SEED と EXPLORE_STEPS でくり返せる。最後の画面はエビデンスの explore/last.png。"
	case id == "go-mutation":
		return "生き残ったミュータント＝テストが確かめていない振る舞い。人にテストの追加を頼む（AIはテストを変えない）。"
	default:
		return "ログを見て直す。"
	}
}

// Feedback はAIに返す文。ログ全部ではなく「何が落ちたか」と「どう直すか」だけ（成功は静かに、失敗は具体的に）。
func Feedback(s *Step) string {
	return fmt.Sprintf("%s で落ちました: %s\n修正方法: %s\n```\n%s\n```", s.Title, s.Summary, FixHint(s.ID), strings.Join(s.Details, "\n"))
}

// 「00:00.508」のような経過時間も消す（同じプロパティが同じ値で破れたら同じ失敗）
var noise = regexp.MustCompile(`\d+:\d\d\.\d{3}|\d+(\.\d+)?s\b|/[^\s:]+/|\(\d+\.\d+s\)`)

// Signature はサーキットブレーカー用の「失敗の指紋」。時刻やパスを消して、同じ失敗かどうかを比べる。
func Signature(s *Step) string {
	return s.ID + ":" + noise.ReplaceAllString(strings.Join(s.Details, "|"), "")
}
