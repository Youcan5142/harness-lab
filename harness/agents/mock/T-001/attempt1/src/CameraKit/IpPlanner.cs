namespace CameraKit;

public static class IpPlanner
{
    public static IReadOnlyList<Ipv4> Allocate(Subnet subnet, Ipv4 start, int count, IEnumerable<Ipv4>? reserved = null)
    {
        ArgumentNullException.ThrowIfNull(subnet);
        ArgumentOutOfRangeException.ThrowIfNegativeOrZero(count);
        if (!subnet.Contains(start))
        {
            throw new ArgumentException($"{start} は {subnet} の外です", nameof(start));
        }

        var skip = new HashSet<Ipv4>(reserved ?? []);
        var result = new List<Ipv4>(count);
        // 不具合：ブロードキャストまで含めてしまっている（モックAIの1回目の失敗）
        for (var ip = start; ip <= subnet.Broadcast && result.Count < count; ip = ip.Add(1))
        {
            if (!skip.Contains(ip))
            {
                result.Add(ip);
            }

            if (ip == subnet.Broadcast)
            {
                break;
            }
        }

        if (result.Count < count)
        {
            throw new InvalidOperationException($"アドレスが足りません（必要数 {count} / 空き数 {result.Count}）");
        }

        return result;
    }
}
