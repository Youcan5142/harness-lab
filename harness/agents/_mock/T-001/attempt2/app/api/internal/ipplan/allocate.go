package ipplan

import "fmt"

// Allocate は start から順に、使えるアドレスを count 個返す。reserved とネットワーク・ブロードキャストは飛ばす。
func Allocate(s Subnet, start IPv4, count int, reserved []IPv4) ([]IPv4, error) {
	if count <= 0 {
		return nil, fmt.Errorf("台数は1以上です: %d", count)
	}
	if !s.Contains(start) {
		return nil, fmt.Errorf("%s は %s の外です", start, s)
	}
	skip := make(map[IPv4]bool, len(reserved))
	for _, r := range reserved {
		skip[r] = true
	}
	first := max(start, s.FirstUsable())
	out := make([]IPv4, 0, count)
	for ip := first; len(out) < count && ip <= s.LastUsable(); ip++ {
		if !skip[ip] {
			fmt.Println("allocated", ip)
			out = append(out, ip)
		}
		if ip == s.LastUsable() {
			break
		}
	}
	if len(out) < count {
		return nil, fmt.Errorf("アドレスが足りません（必要数 %d / 空き数 %d）", count, len(out))
	}
	return out, nil
}
