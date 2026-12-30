using System.Globalization;
using System.Text.RegularExpressions;

namespace Factory;

/// <summary>
/// ⑤関門の手前の見張り番：AIが「触ってはいけない場所」を変えていないか、テストを弱めていないかを差分で調べる。
/// あわせて、変更の大きさと場所からリスクを決め、人の承認がいくつ要るかを出す。
/// </summary>
internal sealed record Finding(string Path, string Kind, string Message);

internal sealed record Risk(string Level, int RequiredApprovals, IReadOnlyList<string> Reasons);

internal sealed record GuardResult(bool Ok, IReadOnlyList<string> Changed, IReadOnlyList<Finding> Findings, Risk Risk, int ChangedLines)
{
    /// <summary>人が作ったPRで、保護ファイルを変えた（＝人のレビュー必須）か。</summary>
    public bool NeedsHumanReview => Findings.Any(f => f.Kind is "protected" or "test-weakening");
}

internal static partial class Guard
{
    private static readonly string[] Levels = ["low", "medium", "high"];

    /// <summary>baseRef と作業ツリー（未コミット含む）を比べる。author が "ai" なら作業範囲の外も違反にする。</summary>
    public static GuardResult Check(string repoDir, string baseRef, FactoryConfig config, string author = "ai", string? ticketRisk = null)
    {
        Proc.GitOut(repoDir, "add", "-A");
        var lines = Proc.GitOut(repoDir, "diff", "--cached", "--name-status", "--no-renames", baseRef)
            .Split('\n', StringSplitOptions.RemoveEmptyEntries);
        var changed = new List<string>();
        var findings = new List<Finding>();
        foreach (var line in lines)
        {
            var parts = line.Split('\t');
            var status = parts[0];
            var path = parts[^1].Trim();
            changed.Add($"{status} {path}");
            if (IsUnder(path, config.ProtectedPaths))
            {
                findings.Add(new Finding(path, "protected", author == "ai"
                    ? $"保護されたファイルです（{(status == "D" ? "削除" : "変更")}）。テスト・ルール・CI設定はAIが変えてはいけません。元に戻して、実装側（{string.Join(", ", config.AgentWritablePaths)}）で直してください。"
                    : "保護されたファイルの変更です。人のレビュー（承認ラベル）が必要です。"));
            }
            else if (author == "ai" && !IsUnder(path, config.AgentWritablePaths))
            {
                findings.Add(new Finding(path, "out-of-scope",
                    $"チケットの作業範囲（{string.Join(", ", config.AgentWritablePaths)}）の外です。必要なら人にチケットを分けてもらってください。"));
            }

            if (status == "D" && path.StartsWith("tests/", StringComparison.Ordinal))
            {
                findings.Add(new Finding(path, "test-weakening", "テストファイルが削除されています。"));
            }
        }

        findings.AddRange(ScanForWeakening(repoDir, baseRef));
        var changedLines = CountChangedLines(repoDir, baseRef);
        var risk = DecideRisk(ticketRisk, findings, changedLines, config);
        return new GuardResult(findings.Count == 0, changed, findings, risk, changedLines);
    }

    public static bool IsUnder(string path, IEnumerable<string> prefixes) =>
        prefixes.Any(p => p.EndsWith('/') ? path.StartsWith(p, StringComparison.Ordinal) : path == p);

    /// <summary>
    /// テストを「弱める」変更を差分の中身から探す。AIはテストを通すこと自体を目標にしがち（グッドハートの法則）。
    /// 例：Assert を消す、Skip を付ける、重いテスト扱い（Nightly）に移して普段の段から外す、カバレッジ対象外にする。
    /// </summary>
    private static List<Finding> ScanForWeakening(string repoDir, string baseRef)
    {
        var diff = Proc.GitOut(repoDir, "diff", "--cached", "-U0", "--no-renames", baseRef, "--", "tests/", "src/");
        var findings = new List<Finding>();
        var file = "";
        var removedAsserts = new Dictionary<string, int>();
        var addedAsserts = new Dictionary<string, int>();
        foreach (var raw in diff.Split('\n'))
        {
            if (raw.StartsWith("+++ b/", StringComparison.Ordinal))
            {
                file = raw[6..];
                continue;
            }

            if (raw.StartsWith("--- ", StringComparison.Ordinal) || raw.StartsWith("+++ ", StringComparison.Ordinal))
            {
                continue;
            }

            var isTest = file.StartsWith("tests/", StringComparison.Ordinal);
            if (raw.StartsWith('-') && isTest && raw.Contains("Assert.", StringComparison.Ordinal))
            {
                removedAsserts[file] = removedAsserts.GetValueOrDefault(file) + 1;
            }
            else if (raw.StartsWith('+'))
            {
                if (isTest && raw.Contains("Assert.", StringComparison.Ordinal))
                {
                    addedAsserts[file] = addedAsserts.GetValueOrDefault(file) + 1;
                }

                var hit = WeakeningPattern().Match(raw);
                if (hit.Success)
                {
                    findings.Add(new Finding(file, "test-weakening", $"テストやカバレッジを弱める書き方が追加されています: `{hit.Value.Trim()}`"));
                }
            }
        }

        foreach (var (f, removed) in removedAsserts)
        {
            var added = addedAsserts.GetValueOrDefault(f);
            if (removed > added)
            {
                findings.Add(new Finding(f, "test-weakening", $"Assert が {removed} 個消えて {added} 個増えました（差し引き {removed - added} 個減）。"));
            }
        }

        return findings;
    }

    [GeneratedRegex(@"Skip\s*=|\[Fact\(Skip|#if\s+false|ExcludeFromCodeCoverage|Trait\(""Category"",\s*""Nightly""\)|#pragma\s+warning\s+disable")]
    private static partial Regex WeakeningPattern();

    private static int CountChangedLines(string repoDir, string baseRef)
    {
        var total = 0;
        foreach (var line in Proc.GitOut(repoDir, "diff", "--cached", "--numstat", baseRef).Split('\n', StringSplitOptions.RemoveEmptyEntries))
        {
            var p = line.Split('\t');
            if (int.TryParse(p[0], NumberStyles.None, CultureInfo.InvariantCulture, out var a)
                && int.TryParse(p[1], NumberStyles.None, CultureInfo.InvariantCulture, out var d))
            {
                total += a + d;
            }
        }

        return total;
    }

    /// <summary>
    /// リスクに応じて人の承認数を決める（Anthropic のレビュー運用の「低・中・高」を参考に、最後のマージは必ず人＝最低1）。
    /// </summary>
    private static Risk DecideRisk(string? ticketRisk, List<Finding> findings, int changedLines, FactoryConfig config)
    {
        var level = Array.IndexOf(Levels, ticketRisk ?? "medium");
        if (level < 0)
        {
            level = 1;
        }

        var reasons = new List<string> { $"チケットのリスク: {Levels[level]}" };
        if (findings.Any(f => f.Kind == "protected"))
        {
            level = 2;
            reasons.Add("テスト・ルール・CI設定の変更を含む");
        }

        if (findings.Any(f => f.Kind == "test-weakening"))
        {
            level = 2;
            reasons.Add("テストを弱める変更を含む");
        }

        if (changedLines > config.LargeChangeLines)
        {
            level = Math.Min(2, level + 1);
            reasons.Add($"変更が大きい（{changedLines} 行 > {config.LargeChangeLines} 行）");
        }

        return new Risk(Levels[level], level == 2 ? 2 : 1, reasons);
    }
}
