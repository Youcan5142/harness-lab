namespace Factory;

/// <summary>
/// 本物のAIの代わりに動く「台本どおりのAI」。AI代ゼロで工場の流れを確かめるためのもの。
/// harness/agents/mock/&lt;チケット&gt;/attempt&lt;N&gt;/ のファイルを作業場所にコピーするだけ。
/// その回の台本がなければ、最後の台本をもう一度使う（＝同じ失敗をくり返すAIの再現）。
/// </summary>
internal static class MockAgent
{
    public static int Run()
    {
        var repo = Env("FACTORY_REPO_ROOT");
        var ticket = Env("FACTORY_TICKET");
        var attempt = int.Parse(Env("FACTORY_ATTEMPT"), System.Globalization.CultureInfo.InvariantCulture);
        var prompt = Env("FACTORY_PROMPT_FILE");
        var scriptRoot = Path.Combine(repo, "harness", "agents", "mock", ticket);
        if (!Directory.Exists(scriptRoot))
        {
            Console.Error.WriteLine($"mock-agent: {ticket} の台本がありません（{scriptRoot}）");
            return 1;
        }

        var dir = Enumerable.Range(1, attempt).Reverse()
            .Select(n => Path.Combine(scriptRoot, $"attempt{n}"))
            .First(Directory.Exists);
        Console.WriteLine($"mock-agent: プロンプト {new FileInfo(prompt).Length} バイトを受け取りました");
        Console.WriteLine($"mock-agent: 台本 {Path.GetFileName(dir)} を使います");
        foreach (var file in Directory.EnumerateFiles(dir, "*", SearchOption.AllDirectories))
        {
            var rel = Path.GetRelativePath(dir, file);
            var dest = Path.Combine(Directory.GetCurrentDirectory(), rel);
            Directory.CreateDirectory(Path.GetDirectoryName(dest)!);
            File.Copy(file, dest, overwrite: true);
            File.SetLastWriteTimeUtc(dest, DateTime.UtcNow); // 本物のエディタと同じく「今変更した」ことにする
            Console.WriteLine($"mock-agent: 書き込み {rel.Replace('\\', '/')}");
        }

        return 0;
    }

    private static string Env(string name) =>
        Environment.GetEnvironmentVariable(name) ?? throw new InvalidOperationException($"環境変数 {name} がありません");
}
