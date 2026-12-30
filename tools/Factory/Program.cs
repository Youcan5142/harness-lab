using Factory;

// 工場ツールの入口。使い方は README.md と docs/walkthrough.html を参照。
var cmd = args.Length > 0 ? args[0] : "help";
string? Opt(string name) => args.SkipWhile(a => a != name).Skip(1).FirstOrDefault();
bool Flag(string name) => args.Contains(name);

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
                if (!result.Ok && result.FirstFailure is { } failed)
                {
                    Console.WriteLine(failed.Feedback());
                }

                Console.WriteLine(result.Ok ? $"✔ gate {stage} 合格" : $"✖ gate {stage} 不合格（全ログ: {Path.GetRelativePath(root, evidence)}/gate-{stage}.log）");
                return result.Ok ? 0 : 1;
            }

        case "guard":
            {
                // CIで使う：--author ai は工場のPR（全ルール）、human は人のPR（保護ファイルは承認ラベルで通す）
                var root = RepoRoot();
                var config = FactoryConfig.Load(root);
                var author = Opt("--author") ?? "human";
                var result = Guard.Check(root, Opt("--base") ?? "origin/main", config, author, Opt("--risk"));
                foreach (var f in result.Findings)
                {
                    Console.WriteLine($"  [{f.Kind}] {f.Path}: {f.Message}");
                }

                Console.WriteLine($"  リスク {result.Risk.Level}（{string.Join("、", result.Risk.Reasons)}）→ 人の承認 {result.Risk.RequiredApprovals} 人");
                if (author == "human" && result.Findings.All(f => f.Kind is "protected" or "test-weakening") && Flag("--approved"))
                {
                    Console.WriteLine("✔ guard: 保護ファイルの変更あり。ただし人の承認ラベルがあるので通します");
                    return 0;
                }

                Console.WriteLine(result.Ok ? "✔ guard: 問題なし" : $"✖ guard: {result.Findings.Count} 件（人のPRなら承認ラベルを付けると通ります）");
                return result.Ok ? 0 : 3;
            }

        case "run":
            {
                var root = RepoRoot();
                var ticket = Opt("--ticket") ?? throw new ArgumentException("--ticket T-001 のように指定してください");
                return new Runner(root, FactoryConfig.Load(root)).Run(ticket, Opt("--agent"));
            }

        case "lessons":
            {
                var root = RepoRoot();
                return Lessons.Run(root, FactoryConfig.Load(root), int.Parse(Opt("--threshold") ?? "3", System.Globalization.CultureInfo.InvariantCulture));
            }

        case "hook-protect":
            return Hooks.Protect(Console.In.ReadToEnd());

        case "hook-stop":
            {
                var root = RepoRoot();
                var config = FactoryConfig.Load(root);
                var evidence = Path.Combine(root, config.EvidenceRoot, "_hook");
                var stdin = Console.In.ReadToEnd();
                var quiet = Console.Out;
                Console.SetOut(TextWriter.Null); // フックの標準出力はAIの文脈に入るので黙らせる
                var code = Hooks.Stop(stdin, () => new Gate(root, config, evidence).Run("smoke"));
                Console.SetOut(quiet);
                return code;
            }

        case "install-hooks":
            {
                var root = RepoRoot();
                Proc.GitOut(root, "config", "core.hooksPath", "harness/hooks");
                Console.WriteLine("✔ git のフックを harness/hooks に向けました（コミット前に smoke 段が回ります）");
                return 0;
            }

        default:
            Console.WriteLine("""
                使い方:
                  factory run --ticket T-001 [--agent "<cmd>"]   1チケットを工場に流す（隔離→Red確認→AI→見張り→検証→記録）
                  factory gate --stage smoke|pr|nightly         決定論のチェックを段ごとに回す
                  factory guard --base <ref> [--author ai|human] [--approved]   保護ファイル・テスト弱体化・リスクを調べる
                  factory lessons [--threshold 3]               記録から、くり返している失敗とルール化の候補を出す
                  factory install-hooks                         git のコミット前フックを有効にする
                  factory hook-protect                          （Claude Code の PreToolUse フック用）保護ファイルへの書き込みを止める
                  factory hook-stop                             （Claude Code の Stop フック用）終わる前に smoke 段を回す
                """);
            return cmd == "help" ? 0 : 1;
    }
}
catch (Exception ex) when (ex is ArgumentException or InvalidOperationException or IOException or FormatException)
{
    Console.Error.WriteLine($"エラー: {ex.Message}");
    return 1;
}

static string RepoRoot() => Proc.GitOut(Directory.GetCurrentDirectory(), "rev-parse", "--show-toplevel");
