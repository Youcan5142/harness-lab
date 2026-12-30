using System.Text.Json;

namespace Factory;

/// <summary>
/// エディタ側のフック。Claude Code の PreToolUse フックから呼ばれ、保護ファイルへの書き込みを「書く前に」止める。
/// guard（書いた後に見つける）より早い段階で止められる。終了コード 2 で止め、標準エラーの文がAIに返る。
/// </summary>
internal static class Hooks
{
    public static int Protect(string stdinJson)
    {
        string? filePath = null;
        try
        {
            using var doc = JsonDocument.Parse(stdinJson);
            if (doc.RootElement.TryGetProperty("tool_input", out var input) && input.TryGetProperty("file_path", out var fp))
            {
                filePath = fp.GetString();
            }
        }
        catch (JsonException)
        {
            // 読めない入力は「止める」側に倒す（Claude Code 公式ガイドの例と同じ。見張りが壊れたら通さない）
            Console.Error.WriteLine("hook-protect: フックの入力を読めないので止めました。");
            return 2;
        }

        if (string.IsNullOrEmpty(filePath))
        {
            return 0;
        }

        var root = Proc.GitOut(Path.GetDirectoryName(Path.GetFullPath(filePath)) is { } d && Directory.Exists(d) ? d : Directory.GetCurrentDirectory(), "rev-parse", "--show-toplevel");
        var rel = Path.GetRelativePath(root, Path.GetFullPath(filePath)).Replace('\\', '/');
        var config = FactoryConfig.Load(root);
        if (Guard.IsUnder(rel, config.ProtectedPaths))
        {
            Console.Error.WriteLine($"{rel} は保護されたファイルです。テスト・ルール・CI設定は変更できません。実装（{string.Join(", ", config.AgentWritablePaths)}）で直してください。");
            return 2;
        }

        return 0;
    }

    /// <summary>
    /// Claude Code の Stop フック用：AIが「終わりました」と止まる前に smoke 段を回し、落ちたら作業を続けさせる。
    /// stop_hook_active が true（すでにフックで続けさせた後）なら何もしない。無限ループを防ぐため。
    /// </summary>
    public static int Stop(string stdinJson, Func<GateResult> runSmoke)
    {
        try
        {
            using var doc = JsonDocument.Parse(stdinJson);
            if (doc.RootElement.TryGetProperty("stop_hook_active", out var active) && active.ValueKind == JsonValueKind.True)
            {
                return 0;
            }
        }
        catch (JsonException)
        {
            return 0;
        }

        var result = runSmoke();
        if (result.Ok)
        {
            return 0; // 成功は静かに
        }

        Console.Error.WriteLine(result.FirstFailure!.Feedback());
        return 2;
    }
}
