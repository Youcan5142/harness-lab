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
        var ticketRisk = FrontMatter(ticketText, "risk");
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

        // Red確認：作業前に受け入れテストが落ちることを確かめる。最初から通るテストは何も証明しない
        var red = ConfirmRed(wt, ticketId);
        Json.Write(Path.Combine(evidence, "red.json"), red);
        Console.WriteLine($"  Red確認: {red.Message}");
        if (!red.IsRed)
        {
            Console.WriteLine("✖ 受け入れテストが作業前から通っています。チケットかテストを人が見直してください。");
            return 4;
        }

        var attempts = new List<object>();
        var tags = new List<string>();
        GuardResult? lastGuard = null;
        GateResult? lastGate = null;
        string? feedback = null;
        string? lastDiff = null;
        string? lastFailure = null;
        string? stopReason = null;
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

            var guard = Guard.Check(wt, baseCommit, config, "ai", ticketRisk);
            lastGuard = guard;
            Json.Write(Path.Combine(dir, "guard.json"), guard);

            // 回路ブレーカー①：前回と差分がまったく同じ＝進んでいない。回しても同じ結果なので止める
            var diff = Proc.GitOut(wt, "diff", "--cached", baseCommit);
            if (diff == lastDiff)
            {
                stopReason = "no-progress";
                Console.WriteLine("  ■ 回路ブレーカー: 前回から何も変わっていません。打ち切って人に返します。");
                attempts.Add(new { attempt = n, ok = false, failedAt = "circuit-breaker", reason = "前回と同じ差分（進捗なし）" });
                tags.Add("breaker:no-progress");
                break;
            }

            lastDiff = diff;
            string failure;
            if (!guard.Ok)
            {
                Console.WriteLine($"  NG  見張り（guard）: 違反 {guard.Findings.Count} 件");
                feedback = "見張り（guard）で止まりました:\n" + string.Join('\n', guard.Findings.Select(f => $"- {f.Path}: {f.Message}"));
                failure = "guard:" + string.Join('|', guard.Findings.Select(f => f.Kind + f.Path));
                attempts.Add(new { attempt = n, ok = false, failedAt = "guard", guard.Findings });
                tags.AddRange(guard.Findings.Select(f => $"guard:{f.Kind}").Distinct());
            }
            else
            {
                var gate = new Gate(wt, config, dir).Run("pr");
                lastGate = gate;
                if (gate.Ok)
                {
                    Proc.GitOut(wt, "-c", $"user.name={GitName}", "-c", $"user.email={GitMail}", "commit", "-q", "-m",
                        $"{ticketId}: {title}\n\nFactory-Run: {runId}\nFactory-Attempt: {n}");
                    attempts.Add(new { attempt = n, ok = true });
                    success = true;
                    break;
                }

                var failed = gate.FirstFailure!;
                feedback = failed.Feedback();
                failure = failed.Signature();
                attempts.Add(new { attempt = n, ok = false, failedAt = failed.Id, failed.Summary });
                tags.AddRange(TagsOf(failed));
            }

            File.WriteAllText(Path.Combine(dir, "feedback.md"), feedback);

            // 回路ブレーカー②：同じ失敗が2回続いた＝同じところで詰まっている
            if (failure == lastFailure)
            {
                stopReason = "same-failure";
                tags.Add("breaker:same-failure");
                Console.WriteLine("  ■ 回路ブレーカー: 同じ失敗が2回続きました。打ち切って人に返します。");
                break;
            }

            lastFailure = failure;
        }

        var head = Proc.GitOut(wt, "rev-parse", "HEAD");
        var run = new
        {
            ticket = ticketId,
            title,
            runId,
            result = success ? "passed" : "gave-up",
            stopReason,
            red = red.Message,
            risk = lastGuard?.Risk,
            tags,
            branch,
            baseCommit,
            head,
            attempts,
        };
        Json.Write(Path.Combine(evidence, "run.json"), run);
        // ⑥記録：実行ごとに1行。evidenceRoot を共有フォルダに向ければ、記録はリポジトリの外に残る
        File.AppendAllText(Path.Combine(root, config.EvidenceRoot, "history.jsonl"),
            System.Text.Json.JsonSerializer.Serialize(run, Json.Line) + "\n");

        if (success && lastGuard is not null && lastGate is not null)
        {
            var body = PrBody.Build(ticketId, title, ticketText, runId, attempts.Count, lastGuard, lastGate, Path.GetRelativePath(root, evidence));
            File.WriteAllText(Path.Combine(evidence, "pr-body.md"), body);
            Console.WriteLine($"  PRの説明文（証拠つき）: {Path.GetRelativePath(root, evidence)}/pr-body.md");
            Console.WriteLine($"  リスク {lastGuard.Risk.Level}：人の承認 {lastGuard.Risk.RequiredApprovals} 人が必要");
            Console.WriteLine($"✔ {ticketId} 完了。ブランチ {branch} にコミットしました。");
            Console.WriteLine($"  次は人の番：差分を見て、よければ push して PR を作る（git push -u origin {branch}）");
            return 0;
        }

        var why = stopReason switch
        {
            "no-progress" => "進捗がなくなった",
            "same-failure" => "同じ失敗をくり返した",
            _ => $"{config.MaxAttempts} 回で通らなかった",
        };
        Console.WriteLine($"✖ {ticketId} は {why}ので、人に差し戻します。証拠: {Path.GetRelativePath(root, evidence)}");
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

    private static IEnumerable<string> TagsOf(StepResult failed)
    {
        yield return $"gate:{failed.Id}";
        foreach (System.Text.RegularExpressions.Match m in System.Text.RegularExpressions.Regex.Matches(failed.Log, @"\[([a-z0-9-]+)\] "))
        {
            yield return $"rule:{m.Groups[1].Value}";
        }

        foreach (System.Text.RegularExpressions.Match m in System.Text.RegularExpressions.Regex.Matches(failed.Log, @"^FAILED [^:]*\.([^.:]+):", System.Text.RegularExpressions.RegexOptions.Multiline))
        {
            yield return $"test:{m.Groups[1].Value}";
        }
    }

    private sealed record RedCheck(bool IsRed, string Message);

    private RedCheck ConfirmRed(string wt, string ticketId)
    {
        var build = Proc.Run("dotnet", ["build", config.Solution, "-nologo", "-v", "q"], wt);
        if (!build.Ok)
        {
            return new RedCheck(true, "受け入れテストがコンパイルできない（APIがまだない）＝Red");
        }

        var test = Proc.Run("dotnet", ["test", config.TestProject, "--no-build", "-nologo", "-v", "q", "--filter", $"Ticket={ticketId}"], wt);
        return test.Ok
            ? new RedCheck(false, "受け入れテストが作業前から全部通る＝何も確かめていない")
            : new RedCheck(true, "受け入れテストが落ちる＝Red");
    }

    private static readonly System.Text.RegularExpressions.Regex SecretName =
        new("TOKEN|SECRET|PASSW|API_?KEY|CREDENTIAL|PRIVATE|SESSION|COOKIE", System.Text.RegularExpressions.RegexOptions.IgnoreCase);

    /// <summary>作業AIに渡す環境変数。秘密っぽいものは消す（許可リストにあるものだけ通す）。</summary>
    private Dictionary<string, string?> AgentEnvironment(out List<string> stripped)
    {
        var env = new Dictionary<string, string?>();
        stripped = [];
        foreach (System.Collections.DictionaryEntry e in Environment.GetEnvironmentVariables())
        {
            var key = (string)e.Key;
            if (SecretName.IsMatch(key) && !config.AgentEnvAllow.Contains(key))
            {
                stripped.Add(key);
                continue;
            }

            env[key] = (string?)e.Value;
        }

        return env;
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
        var env = AgentEnvironment(out var stripped);
        env["FACTORY_REPO_ROOT"] = root;
        env["FACTORY_TICKET"] = ticketId;
        env["FACTORY_ATTEMPT"] = attempt.ToString(CultureInfo.InvariantCulture);
        env["FACTORY_PROMPT_FILE"] = promptFile;
        if (stripped.Count > 0)
        {
            Console.WriteLine($"  秘密っぽい環境変数 {stripped.Count} 個を外して作業AIを起動（名前は agent-env.json）");
            Json.Write(Path.Combine(Path.GetDirectoryName(promptFile)!, "agent-env.json"), new { stripped });
        }

        return Proc.Shell(command, wt, TimeSpan.FromMinutes(config.AgentTimeoutMinutes), env, clearEnv: true);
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

}
