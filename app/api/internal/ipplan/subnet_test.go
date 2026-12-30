package ipplan

import (
	"strings"
	"testing"
)

// mustSubnet はテスト用。読めなければその場でテストを落とす（エラーを _ で捨てない）。
func mustSubnet(t *testing.T, cidr string) Subnet {
	t.Helper()
	s, err := ParseSubnet(cidr)
	if err != nil {
		t.Fatalf("ParseSubnet(%q): %v", cidr, err)
	}
	return s
}

func TestSmokeSubnet24(t *testing.T) {
	s, err := ParseSubnet("192.168.1.0/24")
	if err != nil {
		t.Fatal(err)
	}
	checks := map[string]string{
		"network":   s.Network.String(),
		"broadcast": s.Broadcast().String(),
		"first":     s.FirstUsable().String(),
		"last":      s.LastUsable().String(),
		"string":    s.String(),
	}
	want := map[string]string{
		"network": "192.168.1.0", "broadcast": "192.168.1.255",
		"first": "192.168.1.1", "last": "192.168.1.254", "string": "192.168.1.0/24",
	}
	for k, v := range want {
		if checks[k] != v {
			t.Errorf("%s = %s, want %s", k, checks[k], v)
		}
	}
	if s.UsableCount() != 254 {
		t.Errorf("usable = %d", s.UsableCount())
	}
}

func TestSubnetNormalizesHostBits(t *testing.T) {
	s := mustSubnet(t, "10.1.2.99/24")
	if s.String() != "10.1.2.0/24" {
		t.Errorf("got %s", s)
	}
}

func TestSmallSubnetsFollowRFC3021(t *testing.T) {
	cases := []struct {
		cidr, first, last string
		count             int64
	}{
		{"10.0.0.0/31", "10.0.0.0", "10.0.0.1", 2},
		{"10.0.0.5/32", "10.0.0.5", "10.0.0.5", 1},
		{"10.0.0.0/30", "10.0.0.1", "10.0.0.2", 2},
	}
	for _, c := range cases {
		s := mustSubnet(t, c.cidr)
		if s.FirstUsable().String() != c.first || s.LastUsable().String() != c.last || s.UsableCount() != c.count {
			t.Errorf("%s: %s-%s (%d)", c.cidr, s.FirstUsable(), s.LastUsable(), s.UsableCount())
		}
	}
}

func TestPrefixZeroCoversEverything(t *testing.T) {
	s := mustSubnet(t, "1.2.3.4/0")
	if s.Mask() != 0 || !s.Contains(MustParseIPv4("255.0.0.1")) {
		t.Error("/0 は全部を含む")
	}
}

func TestContainsAndIsUsableEdges(t *testing.T) {
	s := mustSubnet(t, "172.16.0.0/28")
	ip := MustParseIPv4
	if !s.Contains(ip("172.16.0.0")) || s.IsUsable(ip("172.16.0.0")) {
		t.Error("ネットワークアドレスは含むが使えない")
	}
	if !s.IsUsable(s.FirstUsable()) || !s.IsUsable(s.LastUsable()) {
		t.Error("最初と最後の使えるアドレスは使える")
	}
	if s.IsUsable(ip("172.16.0.15")) || s.Contains(ip("172.16.0.16")) {
		t.Error("ブロードキャストは使えない・外は含まない")
	}
}

func TestParseSubnetRejectsBadCIDR(t *testing.T) {
	for _, cidr := range []string{"10.0.0.0", "10.0.0.0/33", "10.0.0.0/x", "10.0.0.0/-1", "10.0.0.0/+8", "x/8"} {
		_, err := ParseSubnet(cidr)
		if err == nil {
			t.Errorf("%q はエラーになるべき", cidr)
			continue
		}
		if !strings.Contains(err.Error(), strings.Split(cidr, "/")[0]) {
			t.Errorf("エラー文に入力が入っていない: %v", err)
		}
	}
}
