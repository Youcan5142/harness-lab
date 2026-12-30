namespace CameraKit.Tests;

/// <summary>
/// 夜間だけ回す「数で攻める」テスト。乱数の種は固定して、落ちたら再現できるようにする。
/// </summary>
public class NightlyPropertyTests
{
    private const int Seed = 20261230;

    [Fact]
    [Trait(Category.Name, Category.Nightly)]
    public void Random_addresses_round_trip_through_text()
    {
        var rng = new Random(Seed);
        for (var i = 0; i < 50_000; i++)
        {
            var ip = new Ipv4((uint)rng.NextInt64(0, (long)uint.MaxValue + 1));
            Assert.Equal(ip, Ipv4.Parse(ip.ToString()));
        }
    }

    [Fact]
    [Trait(Category.Name, Category.Nightly)]
    public void Every_subnet_contains_its_own_usable_range()
    {
        var rng = new Random(Seed);
        for (var i = 0; i < 20_000; i++)
        {
            var s = Subnet.Create(new Ipv4((uint)rng.NextInt64(0, (long)uint.MaxValue + 1)), rng.Next(0, 33));
            Assert.True(s.Contains(s.FirstUsable));
            Assert.True(s.Contains(s.LastUsable));
            Assert.True(s.UsableCount >= 1);
        }
    }
}
