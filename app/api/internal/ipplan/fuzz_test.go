package ipplan

import "testing"

// 夜間の段で `go test -fuzz` を回す（数秒〜数分、ランダムな入力で壊れないかを探す）。
// 普段の段では、下の種（seed）だけが普通のテストとして動く。
func FuzzParseIPv4RoundTrip(f *testing.F) {
	for _, seed := range []string{"0.0.0.0", "255.255.255.255", "192.168.0.1", "01.2.3.4", "1.2.3"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, text string) {
		ip, err := ParseIPv4(text)
		if err != nil {
			return
		}
		if ip.String() != text {
			t.Fatalf("読めたのに元に戻らない: %q -> %s", text, ip)
		}
	})
}

func FuzzSubnetContainsItsRange(f *testing.F) {
	f.Add(uint32(0xC0A80100), 24)
	f.Add(uint32(0), 0)
	f.Add(uint32(0xFFFFFFFF), 32)
	f.Fuzz(func(t *testing.T, addr uint32, prefix int) {
		if prefix < 0 || prefix > 32 {
			return
		}
		s := NewSubnet(IPv4(addr), prefix)
		if !s.Contains(s.FirstUsable()) || !s.Contains(s.LastUsable()) || s.UsableCount() < 1 {
			t.Fatalf("%s の使える範囲がおかしい", s)
		}
	})
}
