package factory

import (
	"fmt"
	"strings"
)

// BuildPRBody はPRの説明文をエビデンスから作る。「AIが動きました」ではなく「何で確かめたか」を人に渡す（openai/symphony の proof of work）。
func BuildPRBody(t *Ticket, rec *RunRecord, guard *GuardResult, gate *GateResult, evidence string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## %s: %s\n\n### 完了条件\n", t.ID, t.Title)
	for _, ac := range t.AcceptanceCriteria() {
		fmt.Fprintf(&b, "- [x] %s\n", ac)
	}
	b.WriteString("\n### エビデンス（ファクトリーが自動で確かめたこと）\n| チェック | 結果 | 内容 |\n|---|---|---|\n")
	fmt.Fprintf(&b, "| Red確認 | OK | %s |\n", rec.Red)
	fmt.Fprintf(&b, "| ガード（guard） | OK | 保護ファイルの変更なし・テストを弱める変更なし（変更 %d 行） |\n", guard.ChangedLines)
	if gate != nil {
		for _, s := range gate.Steps {
			state := "OK"
			if s.Skipped {
				state = "飛ばした"
			}
			fmt.Fprintf(&b, "| %s | %s | %s |\n", s.Title, state, s.Summary)
		}
	}
	fmt.Fprintf(&b, "\n試行 %d 回で合格（実行ID `%s`、エビデンスフォルダ `%s`）。ファクトリーが下した判断とエビデンスの場所は `decisions.tsv` に1行ずつある。\n", len(rec.Attempts), rec.RunID, evidence)
	if rec.Member != "" {
		fmt.Fprintf(&b, "\n### 担当\n- 担当: %s\n- AIのアカウント: %s\n", rec.Member, firstNonEmpty(rec.AIAccount, "未設定"))
		if rec.TicketAfter != nil {
			fmt.Fprintf(&b, "- チケットの状態: %s／%s\n", rec.TicketAfter.Status, strings.Join(rec.TicketAfter.Labels, "、"))
		}
	}
	b.WriteString("\n### AIの使用量（見積もり）\n")
	fmt.Fprintf(&b, "- コーディングエージェント: %s\n- 合計: %s\n", rec.Agent, rec.Usage.String())
	for i, u := range rec.UsageByAttempt {
		fmt.Fprintf(&b, "- 試行 %d: %s\n", i+1, u.String())
	}
	fmt.Fprintf(&b, "\n### リスクと承認\n- リスク: **%s**（%s）\n- 必要な人の承認: **%d 人**\n", guard.Risk.Level,
		strings.Join(guard.Risk.Reasons, "、"), guard.Risk.RequiredApprovals)
	b.WriteString("\n### 変更したファイル\n")
	fmt.Fprintf(&b, "- 受け入れテスト（チケット %s からファクトリーが固定。人が書いたもの）: `%s/`\n", t.ID, t.AcceptanceDir)
	for _, c := range guard.Changed {
		fmt.Fprintf(&b, "- AIの変更: `%s`\n", c)
	}
	if m := rec.Merge; m != nil {
		if m.Ready {
			fmt.Fprintf(&b, "\n### マージしてよいか：OK\n")
		} else {
			fmt.Fprintf(&b, "\n### マージしてよいか：まだ（理由が消えるまでマージしない）\n")
			for _, x := range m.Reasons {
				fmt.Fprintf(&b, "- ✖ %s\n", x)
			}
		}
		for _, x := range m.Checked {
			fmt.Fprintf(&b, "- ✔ %s\n", x)
		}
		if len(t.References) > 0 {
			b.WriteString("\n### 見た目の見本（スマホの幅の画面写真と見比べて、よければラベルで OK を出す）\n")
			for _, r := range t.References {
				fmt.Fprintf(&b, "- `%s`\n", r)
			}
		}
		if len(m.Recordings) > 0 {
			b.WriteString("\n### 録画（これを見て、画面が本当に動くか判断する）\n")
			for _, v := range m.Recordings {
				fmt.Fprintf(&b, "- `%s/%s`\n", evidence, v)
			}
		}
	}
	b.WriteString("\n### 人が見るところ（機械では確かめられないこと）\n" +
		"- [ ] チケットの「やらないこと」に手を出していない\n" +
		"- [ ] 名前・設計がこのリポジトリの流儀に合っている\n" +
		"- [ ] 受け入れテストが本当に欲しい振る舞いを表している（テスト自体の妥当性）\n" +
		"- [ ] 夜間ステージ（ファズ・ミューテーション・E2E）の結果を次の朝に確認する\n")
	if rec.Merge != nil {
		for _, n := range rec.Merge.Notices {
			fmt.Fprintf(&b, "- [ ] %s\n", n)
		}
	}
	return b.String()
}
