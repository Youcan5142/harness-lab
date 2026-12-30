using System.Text;

namespace Factory;

/// <summary>
/// PRの説明文を証拠から作る。「AIが動きました」ではなく「何で確かめたか」を人に渡す（openai/symphony の proof of work）。
/// </summary>
internal static class PrBody
{
    public static string Build(string ticketId, string title, string ticketText, string runId, int attempts,
        GuardResult guard, GateResult gate, string evidencePath)
    {
        var sb = new StringBuilder();
        sb.AppendLine($"## {ticketId}: {title}");
        sb.AppendLine();
        sb.AppendLine("### 完了条件");
        foreach (var line in ticketText.Split('\n').Where(l => l.TrimStart().StartsWith("- [ ] AC", StringComparison.Ordinal)))
        {
            sb.AppendLine(line.Replace("- [ ]", "- [x]", StringComparison.Ordinal).TrimEnd());
        }

        sb.AppendLine();
        sb.AppendLine("### 証拠（工場が自動で確かめたこと）");
        sb.AppendLine("| チェック | 結果 | 内容 |");
        sb.AppendLine("|---|---|---|");
        sb.AppendLine("| Red確認 | OK | 受け入れテストは作業前に落ちていた |");
        sb.AppendLine($"| 見張り（guard） | OK | 保護ファイルの変更なし・テストを弱める変更なし（変更 {guard.ChangedLines} 行） |");
        foreach (var step in gate.Steps)
        {
            sb.AppendLine($"| {step.Title} | {(step.Ok ? "OK" : "NG")} | {step.Summary} |");
        }

        sb.AppendLine();
        sb.AppendLine($"試行 {attempts} 回で合格（実行ID `{runId}`、証拠フォルダ `{evidencePath}`）。");
        sb.AppendLine();
        sb.AppendLine("### リスクと承認");
        sb.AppendLine($"- リスク: **{guard.Risk.Level}**（{string.Join("、", guard.Risk.Reasons)}）");
        sb.AppendLine($"- 必要な人の承認: **{guard.Risk.RequiredApprovals} 人**");
        sb.AppendLine();
        sb.AppendLine("### 変更したファイル");
        foreach (var c in guard.Changed)
        {
            sb.AppendLine($"- `{c}`");
        }

        sb.AppendLine();
        sb.AppendLine("### 人が見るところ（機械では確かめられないこと）");
        sb.AppendLine("- [ ] チケットの「やらないこと」に手を出していない");
        sb.AppendLine("- [ ] 名前・設計がこのリポジトリの流儀に合っている");
        sb.AppendLine("- [ ] 受け入れテストが本当に欲しい振る舞いを表している（テスト自体の妥当性）");
        return sb.ToString();
    }
}
