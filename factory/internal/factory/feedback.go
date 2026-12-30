package factory

import (
	"fmt"
	"regexp"
	"strings"
)

// FixHint は段ごとの「直し方」。エラー文に直し方まで書くと、Markdownの指示よりよく守られる（Böckeler、OpenAI）。
func FixHint(id string) string {
	switch {
	case id == "go-build" || id == "go-vet":
		return "表示されたファイルと行のエラーを直す。"
	case id == "gofmt":
		return "`gofmt -w` を作業場所で実行すると直る。"
	case id == "banned":
		return "各行の [ルール名] のあとに直し方が書いてある。そのとおり直す。"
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
		return "破れた性質の名前と、そのときの画面の値（table = …・alertText = …）を見て実装を直す。性質（app/web/explore/spec.ts）は変更禁止。" +
			"同じ操作は表示された --reproduce の手順でくり返せる。最後の画面の写真は証拠の explore/screenshots/。"
	case id == "go-mutation":
		return "生き残ったミュータント＝テストが確かめていない振る舞い。人にテストの追加を頼む（AIはテストを変えない）。"
	default:
		return "ログを見て直す。"
	}
}

// Feedback はAIに返す文。ログ全部ではなく「何が落ちたか」と「どう直すか」だけ（成功は静かに、失敗は具体的に）。
func Feedback(s *Step) string {
	return fmt.Sprintf("%s で落ちました: %s\n直し方: %s\n```\n%s\n```", s.Title, s.Summary, FixHint(s.ID), strings.Join(s.Details, "\n"))
}

// 歩き回り（Bombadil）の「00:00.508」のような経過時間も消す（同じ性質が同じ値で破れたら同じ失敗）
var noise = regexp.MustCompile(`\d+:\d\d\.\d{3}|\d+(\.\d+)?s\b|/[^\s:]+/|\(\d+\.\d+s\)`)

// Signature は回路ブレーカー用の「失敗の指紋」。時刻やパスを消して、同じ失敗かどうかを比べる。
func Signature(s *Step) string {
	return s.ID + ":" + noise.ReplaceAllString(strings.Join(s.Details, "|"), "")
}
