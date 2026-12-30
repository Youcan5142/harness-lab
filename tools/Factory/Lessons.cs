using System.Text.Json;

namespace Factory;

/// <summary>
/// ⑦改善：記録（history.jsonl）から「何度も起きている失敗」を数えて、ルール化の候補を出す。
/// 同じ失敗が3回たまったら、強制の段階を1つ上げる（文書 → AIレビュー → ツール → 構造テスト）。
/// </summary>
internal static class Lessons
{
    public static int Run(string root, FactoryConfig config, int threshold)
    {
        var path = Path.Combine(root, config.EvidenceRoot, "history.jsonl");
        if (!File.Exists(path))
        {
            Console.WriteLine("記録がまだありません。factory run を回すと .factory/evidence/history.jsonl にたまります。");
            return 0;
        }

        var runs = File.ReadAllLines(path).Where(l => l.Length > 0).Select(l => JsonDocument.Parse(l).RootElement).ToList();
        var counts = new Dictionary<string, int>();
        foreach (var run in runs)
        {
            if (run.TryGetProperty("tags", out var tags))
            {
                foreach (var t in tags.EnumerateArray())
                {
                    var tag = t.GetString()!;
                    counts[tag] = counts.GetValueOrDefault(tag) + 1;
                }
            }
        }

        var passed = runs.Count(r => r.GetProperty("result").GetString() == "passed");
        Console.WriteLine($"記録 {runs.Count} 件（合格 {passed} / 差し戻し {runs.Count - passed}）");
        Console.WriteLine();
        Console.WriteLine("回数  失敗の種類");
        foreach (var (tag, count) in counts.OrderByDescending(kv => kv.Value).ThenBy(kv => kv.Key, StringComparer.Ordinal))
        {
            var mark = count >= threshold ? "  ← ルール化の候補" : "";
            Console.WriteLine($"{count,4}  {tag}{mark}");
        }

        var candidates = counts.Where(kv => kv.Value >= threshold).ToList();
        if (candidates.Count == 0)
        {
            Console.WriteLine();
            Console.WriteLine($"{threshold} 回以上くり返している失敗はありません。");
            return 0;
        }

        Console.WriteLine();
        Console.WriteLine("おすすめの次の一手（harness/lessons.md の段階表を参照）:");
        foreach (var (tag, _) in candidates)
        {
            Console.WriteLine($"- {tag}: {Suggest(tag)}");
        }

        return 0;
    }

    private static string Suggest(string tag) => tag.Split(':')[0] switch
    {
        "rule" => "Lintでは止まっている。AGENTS.md に1行足して、最初から避けさせる（センサーにガイドを足す）",
        "test" => "同じ受け入れ条件で毎回つまずく。チケットの書き方か仕様があいまい。参考実装やヒントをチケットに足す",
        "guard" => "AIが保護ファイルを触りにいく。プロンプトか AGENTS.md の書き方を見直す。エディタのフック（hook-protect）で書く前に止める",
        "breaker" => "AIが詰まっている。チケットを小さく分けるか、人が先に方針を決める",
        "gate" => "その段の直し方（FixHint）がAIに伝わっていないかも。エラー文を具体的にする",
        _ => "lessons.md に書いて様子を見る",
    };
}
