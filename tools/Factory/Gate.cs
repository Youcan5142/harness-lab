using System.Diagnostics;
using System.Globalization;
using System.Text;
using System.Text.RegularExpressions;
using System.Xml.Linq;

namespace Factory;

/// <summary>④検証：段（smoke / pr / nightly）ごとに決定論のチェックを順に回す。</summary>
internal sealed record StepResult(string Id, string Title, bool Ok, double Seconds, string Summary, string Log);

internal sealed record GateResult(string Stage, bool Ok, IReadOnlyList<StepResult> Steps)
{
    public StepResult? FirstFailure => Steps.FirstOrDefault(s => !s.Ok);
}

internal sealed class Gate(string root, FactoryConfig config, string evidenceDir)
{
    public static readonly string[] Stages = ["smoke", "pr", "nightly"];

    public GateResult Run(string stage)
    {
        var steps = stage switch
        {
            "smoke" => new List<Func<StepResult>> { Build, BannedPatterns, () => Tests("smoke", "Category=Smoke", coverage: false) },
            "pr" => new List<Func<StepResult>> { Build, Format, BannedPatterns, () => Tests("pr", "Category!=Nightly", coverage: true) },
            "nightly" => new List<Func<StepResult>> { Build, Format, BannedPatterns, () => Tests("all", "", coverage: true) },
            _ => throw new ArgumentException($"段は {string.Join(" / ", Stages)} のどれかです: {stage}"),
        };

        var results = new List<StepResult>();
        foreach (var step in steps)
        {
            var r = step();
            results.Add(r);
            Console.WriteLine($"  {(r.Ok ? "OK " : "NG ")} {r.Title,-28} {r.Seconds,6:0.0}s  {r.Summary}");
            if (!r.Ok)
            {
                break; // 早く落とす：前の段が落ちたら後ろは回さない
            }
        }

        var gate = new GateResult(stage, results.All(r => r.Ok) && results.Count == steps.Count, results);
        WriteEvidence(gate);
        return gate;
    }

    private StepResult Build()
    {
        // --no-incremental：前回のビルド結果を信じない。ファイルの更新時刻が古いまま書き換わると、
        // 差分ビルドは古いDLLのままテストしてしまう（v1で実際に起きた）
        var r = Proc.Run("dotnet", ["build", config.Solution, "-nologo", "-v", "q", "-warnaserror", "--no-incremental"], root);
        var errors = Lines(r.Output, @"error [A-Z]+\d+");
        return new StepResult("build", "ビルド（警告もエラー扱い）", r.Ok, r.Duration.TotalSeconds,
            r.Ok ? "警告0" : $"エラー {errors.Count} 件", r.Output);
    }

    private StepResult Format()
    {
        var r = Proc.Run("dotnet", ["format", config.Solution, "--verify-no-changes", "--no-restore", "-v", "q"], root);
        return new StepResult("format", "書式チェック（dotnet format）", r.Ok, r.Duration.TotalSeconds,
            r.Ok ? "差分なし" : "書式の差分あり", r.Output);
    }

    private StepResult BannedPatterns()
    {
        var sw = Stopwatch.StartNew();
        var rules = BannedPatternRules.Load(root);
        var hits = new List<string>();
        foreach (var rule in rules)
        {
            foreach (var dir in rule.Paths)
            {
                var full = Path.Combine(root, dir);
                if (!Directory.Exists(full))
                {
                    continue;
                }

                foreach (var file in Directory.EnumerateFiles(full, "*.cs", SearchOption.AllDirectories))
                {
                    if (file.Contains($"{Path.DirectorySeparatorChar}obj{Path.DirectorySeparatorChar}", StringComparison.Ordinal)
                        || file.Contains($"{Path.DirectorySeparatorChar}bin{Path.DirectorySeparatorChar}", StringComparison.Ordinal))
                    {
                        continue;
                    }

                    var lines = File.ReadAllLines(file);
                    for (var i = 0; i < lines.Length; i++)
                    {
                        if (Regex.IsMatch(lines[i], rule.Pattern))
                        {
                            var rel = Path.GetRelativePath(root, file).Replace('\\', '/');
                            hits.Add($"{rel}:{i + 1}: [{rule.Id}] {rule.Message}");
                        }
                    }
                }
            }
        }

        sw.Stop();
        return new StepResult("banned", "禁止パターン（独自Lint）", hits.Count == 0, sw.Elapsed.TotalSeconds,
            hits.Count == 0 ? $"{rules.Count} ルールすべてOK" : $"違反 {hits.Count} 件", string.Join('\n', hits));
    }

    private StepResult Tests(string label, string filter, bool coverage)
    {
        var results = Path.Combine(evidenceDir, "test-results", label);
        if (Directory.Exists(results))
        {
            Directory.Delete(results, recursive: true);
        }

        var args = new List<string> { "test", config.TestProject, "-nologo", "-v", "q", "--no-build", "--results-directory", results, "--logger", "trx;LogFileName=tests.trx" };
        if (filter.Length > 0)
        {
            args.AddRange(["--filter", filter]);
        }

        if (coverage)
        {
            args.AddRange(["--collect", "XPlat Code Coverage"]);
        }

        var r = Proc.Run("dotnet", args, root);
        var summary = Regex.Match(r.Output, @"(Passed|Failed)!\s+-\s+Failed:\s+(\d+), Passed:\s+(\d+)");
        var text = summary.Success ? $"成功 {summary.Groups[3].Value} / 失敗 {summary.Groups[2].Value}" : "結果を読めません";
        if (!r.Ok || !coverage)
        {
            return new StepResult($"test-{label}", $"テスト（{label}）", r.Ok, r.Duration.TotalSeconds, text, r.Output);
        }

        var cov = ReadCoverage(results);
        var covOk = cov is not null && cov.Value.Line >= config.Coverage.MinLine && cov.Value.Branch >= config.Coverage.MinBranch;
        var covText = cov is null ? "カバレッジを読めません"
            : string.Create(CultureInfo.InvariantCulture, $"行 {cov.Value.Line:0.0}%（基準 {config.Coverage.MinLine}%）・分岐 {cov.Value.Branch:0.0}%（基準 {config.Coverage.MinBranch}%）");
        return new StepResult($"test-{label}", $"テスト＋カバレッジ（{label}）", covOk, r.Duration.TotalSeconds, $"{text}、{covText}", r.Output);
    }

    private static (double Line, double Branch)? ReadCoverage(string resultsDir)
    {
        var file = Directory.Exists(resultsDir)
            ? Directory.EnumerateFiles(resultsDir, "coverage.cobertura.xml", SearchOption.AllDirectories).FirstOrDefault()
            : null;
        if (file is null)
        {
            return null;
        }

        var cov = XDocument.Load(file).Root!;
        double Rate(string name) => double.Parse(cov.Attribute(name)!.Value, CultureInfo.InvariantCulture) * 100;
        return (Rate("line-rate"), Rate("branch-rate"));
    }

    private static List<string> Lines(string text, string pattern) =>
        text.Split('\n').Where(l => Regex.IsMatch(l, pattern)).Select(l => l.Trim()).Distinct().ToList();

    private void WriteEvidence(GateResult gate)
    {
        Json.Write(Path.Combine(evidenceDir, $"gate-{gate.Stage}.json"), new
        {
            stage = gate.Stage,
            ok = gate.Ok,
            at = DateTimeOffset.Now,
            steps = gate.Steps.Select(s => new { s.Id, s.Title, s.Ok, seconds = Math.Round(s.Seconds, 2), s.Summary }),
        });
        var log = new StringBuilder();
        foreach (var s in gate.Steps)
        {
            log.AppendLine($"===== {s.Id} ({(s.Ok ? "OK" : "NG")}) =====").AppendLine(s.Log);
        }

        File.WriteAllText(Path.Combine(evidenceDir, $"gate-{gate.Stage}.log"), log.ToString());
    }
}

internal sealed record BannedPatternRule(string Id, string Pattern, List<string> Paths, string Message);

internal static class BannedPatternRules
{
    public static List<BannedPatternRule> Load(string root)
    {
        var path = Path.Combine(root, "harness", "banned-patterns.json");
        return System.Text.Json.JsonSerializer.Deserialize<List<BannedPatternRule>>(File.ReadAllText(path), Json.Options) ?? [];
    }
}
