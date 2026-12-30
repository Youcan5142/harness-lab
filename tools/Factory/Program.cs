using Factory;

// 工場ツールの入口。使い方は README.md と docs/walkthrough.html を参照。
var cmd = args.Length > 0 ? args[0] : "help";
string? Opt(string name) => args.SkipWhile(a => a != name).Skip(1).FirstOrDefault();

try
{
    switch (cmd)
    {
        case "mock-agent":
            return MockAgent.Run();
        case "gate":
            {
                var root = RepoRoot();
                var config = FactoryConfig.Load(root);
                var stage = Opt("--stage") ?? "pr";
                var evidence = Path.GetFullPath(Opt("--evidence") ?? Path.Combine(root, config.EvidenceRoot, "_gate"));
                Console.WriteLine($"▶ gate {stage}");
                var result = new Gate(root, config, evidence).Run(stage);
                Console.WriteLine(result.Ok ? $"✔ gate {stage} 合格" : $"✖ gate {stage} 不合格（詳細: {Path.GetRelativePath(root, evidence)}/gate-{stage}.log）");
                return result.Ok ? 0 : 1;
            }

        case "guard":
            {
                var root = RepoRoot();
                var config = FactoryConfig.Load(root);
                var baseRef = Opt("--base") ?? "origin/main";
                var result = Guard.Check(root, baseRef, config);
                foreach (var f in result.Findings)
                {
                    Console.WriteLine($"  [{f.Kind}] {f.Path}: {f.Message}");
                }

                Console.WriteLine(result.Ok ? "✔ guard: 保護ファイルの変更なし" : $"✖ guard: {result.Findings.Count} 件");
                return result.Ok ? 0 : 3;
            }

        case "run":
            {
                var root = RepoRoot();
                var ticket = Opt("--ticket") ?? throw new ArgumentException("--ticket T-001 のように指定してください");
                return new Runner(root, FactoryConfig.Load(root)).Run(ticket, Opt("--agent"));
            }

        default:
            Console.WriteLine("""
                使い方:
                  factory gate --stage smoke|pr|nightly   決定論のチェックを段ごとに回す
                  factory guard --base <ref>              保護ファイルの変更を調べる
                  factory run --ticket T-001 [--agent "<cmd>"]  1チケットを工場に流す
                """);
            return cmd == "help" ? 0 : 1;
    }
}
catch (Exception ex) when (ex is ArgumentException or InvalidOperationException or IOException)
{
    Console.Error.WriteLine($"エラー: {ex.Message}");
    return 1;
}

static string RepoRoot() => Proc.GitOut(Directory.GetCurrentDirectory(), "rev-parse", "--show-toplevel");
