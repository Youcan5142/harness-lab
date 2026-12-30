using System.Text.Json;
using System.Text.Json.Serialization;

namespace Factory;

/// <summary>harness/factory.json の中身。工場の設計図（Open Factory Spec の factory.yaml に近い役目）。</summary>
internal sealed class FactoryConfig
{
    public string Solution { get; set; } = "CameraKit.sln";

    public string TestProject { get; set; } = "tests/CameraKit.Tests";

    public string AcceptanceTestDir { get; set; } = "tests/CameraKit.Tests/Acceptance";

    /// <summary>AIが変更してはいけない場所。触ったら guard が止める。</summary>
    public List<string> ProtectedPaths { get; set; } = [];

    /// <summary>AIが変更してよい場所。ここ以外は「範囲外」として止める。</summary>
    public List<string> AgentWritablePaths { get; set; } = ["src/"];

    public CoverageConfig Coverage { get; set; } = new();

    public MutationConfig Mutation { get; set; } = new();

    /// <summary>変更行数がこれを超えたらリスクを1段上げる（大きいPRは人もAIもちゃんと読めない）。</summary>
    public int LargeChangeLines { get; set; } = 200;

    public int MaxAttempts { get; set; } = 3;

    public int AgentTimeoutMinutes { get; set; } = 20;

    /// <summary>作業AIを起動するコマンド。{prompt} はプロンプトファイルのパス、{factory} はこのツール自身。</summary>
    public string AgentCommand { get; set; } = "{factory} mock-agent";

    /// <summary>作業AIに渡してよい秘密っぽい環境変数（AIのCLIが自分のログインに使うものだけ）。それ以外は消して渡す。</summary>
    public List<string> AgentEnvAllow { get; set; } = [];

    public string EvidenceRoot { get; set; } = ".factory/evidence";

    public string WorkRoot { get; set; } = ".factory/work";

    public static FactoryConfig Load(string root)
    {
        var path = Path.Combine(root, "harness", "factory.json");
        var json = File.ReadAllText(path);
        return JsonSerializer.Deserialize<FactoryConfig>(json, Json.Options)
            ?? throw new InvalidOperationException($"{path} を読めません");
    }
}

internal sealed class CoverageConfig
{
    public double MinLine { get; set; } = 80;

    public double MinBranch { get; set; } = 70;
}

internal sealed class MutationConfig
{
    public double MinScore { get; set; } = 80;
}

internal static class Json
{
    public static readonly JsonSerializerOptions Options = new()
    {
        PropertyNamingPolicy = JsonNamingPolicy.CamelCase,
        ReadCommentHandling = JsonCommentHandling.Skip,
        AllowTrailingCommas = true,
        WriteIndented = true,
        DefaultIgnoreCondition = JsonIgnoreCondition.WhenWritingNull,
        Encoder = System.Text.Encodings.Web.JavaScriptEncoder.UnsafeRelaxedJsonEscaping,
    };

    /// <summary>1行1件の記録（JSON Lines）用。</summary>
    public static readonly JsonSerializerOptions Line = new(Options) { WriteIndented = false };

    public static void Write(string path, object value)
    {
        Directory.CreateDirectory(Path.GetDirectoryName(path)!);
        File.WriteAllText(path, JsonSerializer.Serialize(value, Options));
    }
}
