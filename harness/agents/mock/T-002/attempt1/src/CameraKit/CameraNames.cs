using System.Globalization;

namespace CameraKit;

public static class CameraNames
{
    public static IReadOnlyList<string> Sequence(string prefix, int start, int count, int digits = 3)
    {
        ArgumentOutOfRangeException.ThrowIfNegativeOrZero(count);
        var last = start + count - 1;
        if (last.ToString(CultureInfo.InvariantCulture).Length > digits)
        {
            throw new ArgumentOutOfRangeException(nameof(count), $"番号 {last} は {digits} 桁に収まりません");
        }

        return Enumerable.Range(start, count)
            .Select(n => $"{prefix}-{n.ToString(CultureInfo.InvariantCulture).PadLeft(digits, '0')}")
            .ToList();
    }
}
