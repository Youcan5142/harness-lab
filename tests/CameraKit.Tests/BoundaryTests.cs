namespace CameraKit.Tests;

/// <summary>
/// ミューテーションテスト（Stryker.NET）で「生き残った」変異を潰すために人が足した境界値のテスト。
/// 行カバレッジは99%だったのに、境界（ちょうど等しい・ちょうど端）は確かめていなかった。
/// </summary>
public class BoundaryTests
{
    [Fact]
    public void Add_can_reach_both_ends_of_ipv4_range()
    {
        Assert.Equal("255.255.255.255", Ipv4.Parse("255.255.255.254").Add(1).ToString());
        Assert.Equal("0.0.0.0", Ipv4.Parse("0.0.0.1").Add(-1).ToString());
    }

    [Fact]
    public void Comparison_with_equal_value()
    {
        var a = Ipv4.Parse("10.0.0.1");
        var same = Ipv4.Parse("10.0.0.1");
        Assert.False(a < same);
        Assert.False(a > same);
        Assert.True(a <= same);
        Assert.True(a >= same);
    }

    [Fact]
    public void Error_messages_name_the_bad_input()
    {
        Assert.Contains("1.2.3", Assert.Throws<FormatException>(() => Ipv4.Parse("1.2.3")).Message, StringComparison.Ordinal);
        Assert.Contains("255.255.255.255", Assert.Throws<OverflowException>(() => Ipv4.Parse("255.255.255.255").Add(1)).Message, StringComparison.Ordinal);
        Assert.Contains("10.0.0.0", Assert.Throws<FormatException>(() => Subnet.Parse("10.0.0.0")).Message, StringComparison.Ordinal);
        Assert.Contains("10.0.0.0/40", Assert.Throws<FormatException>(() => Subnet.Parse("10.0.0.0/40")).Message, StringComparison.Ordinal);
    }

    [Fact]
    public void Parse_null_throws_argument_null()
    {
        Assert.Throws<ArgumentNullException>(() => Subnet.Parse(null!));
    }

    [Fact]
    public void First_and_last_usable_are_usable()
    {
        var s = Subnet.Parse("192.168.5.0/24");
        Assert.True(s.IsUsable(s.FirstUsable));
        Assert.True(s.IsUsable(s.LastUsable));
    }
}
