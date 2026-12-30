namespace CameraKit.Tests;

public class Ipv4Tests
{
    [Fact]
    [Trait(Category.Name, Category.Smoke)]
    public void Parse_and_ToString_round_trip()
    {
        Assert.Equal("192.168.0.10", Ipv4.Parse("192.168.0.10").ToString());
    }

    [Theory]
    [InlineData("")]
    [InlineData("1.2.3")]
    [InlineData("1.2.3.4.5")]
    [InlineData("256.0.0.1")]
    [InlineData("01.2.3.4")]
    [InlineData("1..3.4")]
    [InlineData("a.b.c.d")]
    [InlineData("-1.2.3.4")]
    [InlineData(" 1.2.3.4")]
    public void TryParse_rejects_invalid_text(string text)
    {
        Assert.False(Ipv4.TryParse(text, out _));
        Assert.Throws<FormatException>(() => Ipv4.Parse(text));
    }

    [Fact]
    public void TryParse_rejects_null()
    {
        Assert.False(Ipv4.TryParse(null, out _));
    }

    [Fact]
    public void Add_moves_forward_and_backward()
    {
        var ip = Ipv4.Parse("10.0.0.255");
        Assert.Equal(Ipv4.Parse("10.0.1.0"), ip.Add(1));
        Assert.Equal(Ipv4.Parse("10.0.0.254"), ip.Add(-1));
    }

    [Fact]
    public void Add_throws_when_leaving_ipv4_range()
    {
        Assert.Throws<OverflowException>(() => Ipv4.Parse("255.255.255.255").Add(1));
        Assert.Throws<OverflowException>(() => Ipv4.Parse("0.0.0.0").Add(-1));
    }

    [Fact]
    public void Comparison_operators_follow_numeric_order()
    {
        var a = Ipv4.Parse("10.0.0.1");
        var b = Ipv4.Parse("10.0.0.2");
        Assert.True(a < b);
        Assert.True(b > a);
        Assert.True(a <= Ipv4.Parse("10.0.0.1"));
        Assert.True(b >= a);
        Assert.False(a > b);
        Assert.False(b < a);
        Assert.True(a.CompareTo(b) < 0);
    }
}
