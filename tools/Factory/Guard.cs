namespace Factory;

/// <summary>
/// ⑤関門の手前の見張り番：AIが「触ってはいけない場所」を変えていないかを差分で調べる。
/// テストを書き換えて通す、ルールを緩めて通す、を止めるのが目的。
/// </summary>
internal sealed record Finding(string Path, string Kind, string Message);

internal sealed record GuardResult(bool Ok, IReadOnlyList<string> Changed, IReadOnlyList<Finding> Findings);

internal static class Guard
{
    /// <summary>baseRef と作業ツリー（未コミット含む）を比べる。</summary>
    public static GuardResult Check(string repoDir, string baseRef, FactoryConfig config)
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
                findings.Add(new Finding(path, "protected",
                    $"保護されたファイルです（{(status == "D" ? "削除" : "変更")}）。テスト・ルール・CI設定はAIが変えてはいけません。元に戻して、実装側（{string.Join(", ", config.AgentWritablePaths)}）で直してください。"));
            }
            else if (!IsUnder(path, config.AgentWritablePaths))
            {
                findings.Add(new Finding(path, "out-of-scope",
                    $"チケットの作業範囲（{string.Join(", ", config.AgentWritablePaths)}）の外です。必要なら人にチケットを分けてもらってください。"));
            }
        }

        return new GuardResult(findings.Count == 0, changed, findings);
    }

    public static bool IsUnder(string path, IEnumerable<string> prefixes) =>
        prefixes.Any(p => p.EndsWith('/') ? path.StartsWith(p, StringComparison.Ordinal) : path == p);
}
