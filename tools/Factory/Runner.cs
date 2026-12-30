using System.Globalization;
using System.Text;

namespace Factory;

/// <summary>
/// 1チケットを「隔離 → 受け入れテスト固定 → AI作業 → 見張り → 検証 → 記録」と流す本体。
/// 流れはこのC#コードで決め打ちにして、AIには実装だけをやらせる（流れまでAI任せにすると毎回動きが変わるため）。
/// </summary>
internal sealed class Runner(string root, FactoryConfig config)
{
    private const string GitName = "factory-bot";
    private const string GitMail = "factory-bot@localhost";

    public int Run(string ticketId, string? agentOverride)
    {
        var ticketDir = Path.Combine(root, "tickets", ticketId);
        var ticketFile = Path.Combine(ticketDir, "ticket.md");
        if (!File.Exists(ticketFile))
        {
            Console.Error.WriteLine($"チケットがありません: {ticketFile}");
            return 1;
        }

        var ticketText = File.ReadAllText(ticketFile);
        var title = FrontMatter(ticketText, "title") ?? ticketId;
        var runId = DateTime.Now.ToString("yyyyMMdd-HHmmss", CultureInfo.InvariantCulture);
        var evidence = Path.GetFullPath(Path.Combine(root, config.EvidenceRoot, ticketId, runId));
        Directory.CreateDirectory(evidence);
        Console.WriteLine($"▶ {ticketId}「{title}」 証拠フォルダ: {Path.GetRelativePath(root, evidence)}");

        // ③実行：チケットごとに git worktree で作業場所とブランチを分ける
        var branch = $"ai/{ticketId}";
        var wt = Path.GetFullPath(Path.Combine(root, config.WorkRoot, ticketId));
        PrepareWorktree(wt, branch);

        // ①入口：チケットに付いた受け入れテストを工場が入れて、コミットで固定する
        var baseCommit = PinAcceptanceTests(ticketDir, wt, ticketId);

        var attempts = new List<object>();
        string? feedback = null;
        var success = false;
        var agentCommand = agentOverride ?? config.AgentCommand;
        for (var n = 1; n <= config.MaxAttempts; n++)
        {
            Console.WriteLine($"── 試行 {n}/{config.MaxAttempts}");
            var dir = Path.Combine(evidence, $"attempt-{n}");
            Directory.CreateDirectory(dir);
            var promptFile = Path.Combine(dir, "prompt.md");
            File.WriteAllText(promptFile, BuildPrompt(ticketText, feedback, n));

            var agent = RunAgent(agentCommand, wt, promptFile, ticketId, n);
            File.WriteAllText(Path.Combine(dir, "agent.log"), agent.Output);
            Console.WriteLine($"  作業AI 終了コード {agent.ExitCode}（{agent.Duration.TotalSeconds:0.0}s）");

            var guard = Guard.Check(wt, baseCommit, config);
            Json.Write(Path.Combine(dir, "guard.json"), guard);
            if (!guard.Ok)
            {
                Console.WriteLine($"  NG  見張り（guard）: 違反 {guard.Findings.Count} 件");
                feedback = "見張り（guard）で止まりました:\n" + string.Join('\n', guard.Findings.Select(f => $"- {f.Path}: {f.Message}"));
                attempts.Add(new { attempt = n, ok = false, failedAt = "guard", guard.Findings });
                continue;
            }

            var gate = new Gate(wt, config, dir).Run("pr");
            if (gate.Ok)
            {
                Proc.GitOut(wt, "-c", $"user.name={GitName}", "-c", $"user.email={GitMail}", "commit", "-q", "-m",
                    $"{ticketId}: {title}\n\nFactory-Run: {runId}\nFactory-Attempt: {n}");
                attempts.Add(new { attempt = n, ok = true });
                success = true;
                break;
            }

            var failed = gate.FirstFailure!;
            feedback = $"検証（{failed.Title}）で落ちました: {failed.Summary}\n\n```\n{Tail(failed.Log, 60)}\n```";
            attempts.Add(new { attempt = n, ok = false, failedAt = failed.Id, failed.Summary });
        }

        var head = Proc.GitOut(wt, "rev-parse", "HEAD");
        var run = new
        {
            ticket = ticketId,
            title,
            runId,
            result = success ? "passed" : "gave-up",
            branch,
            baseCommit,
            head,
            attempts,
        };
        Json.Write(Path.Combine(evidence, "run.json"), run);
        File.AppendAllText(Path.Combine(root, ".factory", "history.jsonl"),
            System.Text.Json.JsonSerializer.Serialize(run) + "\n");

        if (success)
        {
            Console.WriteLine($"✔ {ticketId} 完了。ブランチ {branch} にコミットしました。");
            Console.WriteLine($"  次は人の番：差分を見て、よければ push して PR を作る（git push -u origin {branch}）");
            return 0;
        }

        Console.WriteLine($"✖ {ticketId} は {config.MaxAttempts} 回で通りませんでした。人に差し戻します。証拠: {Path.GetRelativePath(root, evidence)}");
        return 2;
    }

    private void PrepareWorktree(string wt, string branch)
    {
        if (Directory.Exists(wt))
        {
            Proc.Git(root, "worktree", "remove", "--force", wt);
        }

        Proc.Git(root, "branch", "-D", branch);
        Proc.GitOut(root, "worktree", "add", "-q", "-b", branch, wt, "HEAD");
    }

    private string PinAcceptanceTests(string ticketDir, string wt, string ticketId)
    {
        var src = Path.Combine(ticketDir, "acceptance");
        var dest = Path.Combine(wt, config.AcceptanceTestDir, ticketId);
        Directory.CreateDirectory(dest);
        foreach (var file in Directory.EnumerateFiles(src, "*.cs"))
        {
            File.Copy(file, Path.Combine(dest, Path.GetFileName(file)), overwrite: true);
        }

        Proc.GitOut(wt, "add", "-A");
        Proc.GitOut(wt, "-c", $"user.name={GitName}", "-c", $"user.email={GitMail}", "commit", "-q", "-m",
            $"{ticketId}: 受け入れテストを固定（工場が追加）");
        return Proc.GitOut(wt, "rev-parse", "HEAD");
    }

    private static string BuildPrompt(string ticketText, string? feedback, int attempt)
    {
        var sb = new StringBuilder();
        sb.AppendLine("# 作業指示（工場が自動で作成）");
        sb.AppendLine();
        sb.AppendLine("まず AGENTS.md を読んでください。以下のチケットを実装します。");
        sb.AppendLine("受け入れテストは固定済みです。テストやハーネスの設定は変更せず、実装で通してください。");
        sb.AppendLine();
        sb.AppendLine(ticketText);
        if (feedback is not null)
        {
            sb.AppendLine();
            sb.AppendLine($"## 前回（試行 {attempt - 1}）の結果");
            sb.AppendLine(feedback);
        }

        return sb.ToString();
    }

    private ProcResult RunAgent(string commandTemplate, string wt, string promptFile, string ticketId, int attempt)
    {
        var self = $"dotnet \"{typeof(Runner).Assembly.Location}\"";
        var command = commandTemplate.Replace("{factory}", self, StringComparison.Ordinal)
            .Replace("{prompt}", $"\"{promptFile}\"", StringComparison.Ordinal);
        var env = new Dictionary<string, string?>
        {
            ["FACTORY_REPO_ROOT"] = root,
            ["FACTORY_TICKET"] = ticketId,
            ["FACTORY_ATTEMPT"] = attempt.ToString(CultureInfo.InvariantCulture),
            ["FACTORY_PROMPT_FILE"] = promptFile,
        };
        return Proc.Shell(command, wt, TimeSpan.FromMinutes(config.AgentTimeoutMinutes), env, clearEnv: false);
    }

    private static string? FrontMatter(string text, string key)
    {
        foreach (var line in text.Split('\n'))
        {
            if (line.StartsWith(key + ":", StringComparison.Ordinal))
            {
                var v = line[(key.Length + 1)..];
                var hash = v.IndexOf(" #", StringComparison.Ordinal);
                return (hash >= 0 ? v[..hash] : v).Trim();
            }
        }

        return null;
    }

    private static string Tail(string text, int lines)
    {
        var all = text.Split('\n');
        return string.Join('\n', all.Skip(Math.Max(0, all.Length - lines)));
    }
}
