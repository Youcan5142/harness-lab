namespace CameraKit.Tests;

/// <summary>
/// テストの段（どのタイミングで回すか）。
/// Smoke = 数秒で終わる最低限。PR = 普段の全部。Nightly = 重い・数が多いもの。
/// 段ごとの実行コマンドは harness/factory.json を参照。
/// </summary>
internal static class Category
{
    public const string Name = "Category";
    public const string Smoke = "Smoke";
    public const string Nightly = "Nightly";
}
