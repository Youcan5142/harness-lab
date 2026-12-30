package ipplan

import (
	"fmt"
	"strconv"
	"strings"
)

// Subnet はIPv4サブネット（例: 192.168.0.0/24）。
type Subnet struct {
	Network IPv4
	Prefix  int
}

// ParseSubnet は "10.1.2.3/24" を読む。ホスト部が入っていてもネットワークアドレスにそろえる。
func ParseSubnet(cidr string) (Subnet, error) {
	addr, prefixText, ok := strings.Cut(cidr, "/")
	if !ok {
		return Subnet{}, fmt.Errorf("'/プレフィックス長' がありません: %q", cidr)
	}
	ip, err := ParseIPv4(addr)
	if err != nil {
		return Subnet{}, err
	}
	prefix, ok := parsePrefix(prefixText)
	if !ok {
		return Subnet{}, fmt.Errorf("プレフィックス長は0〜32です: %q", cidr)
	}
	return NewSubnet(ip, prefix), nil
}

// parsePrefix は「24」のようなプレフィックス長を読む。符号（+24・-0）は受け付けない。
// 以前は strconv.Atoi で読んで「+24」を後から弾いていた。Atoi は符号を通すので、同じ書き方が広がらないよう
// 禁止パターン go-no-atoi-for-input にした（harness/banned-patterns.json）。
func parsePrefix(text string) (int, bool) {
	n, err := strconv.ParseUint(text, 10, 8)
	if err != nil || n > 32 {
		return 0, false
	}
	return int(n), true
}

// NewSubnet は prefix が 0〜32 であることを前提にサブネットを作る。
func NewSubnet(anyAddress IPv4, prefix int) Subnet {
	return Subnet{Network: anyAddress & mask(prefix), Prefix: prefix}
}

func mask(prefix int) IPv4 {
	if prefix == 0 {
		return 0
	}
	return IPv4(^uint32(0) << (32 - prefix))
}

// Mask はサブネットマスク。
func (s Subnet) Mask() IPv4 { return mask(s.Prefix) }

// Broadcast はブロードキャストアドレス。
func (s Subnet) Broadcast() IPv4 { return s.Network | ^s.Mask() }

// FirstUsable は機器に割り当てられる最初のアドレス。/31と/32は全アドレスが使える（RFC 3021）。
func (s Subnet) FirstUsable() IPv4 {
	if s.Prefix >= 31 {
		return s.Network
	}
	return s.Network + 1
}

// LastUsable は機器に割り当てられる最後のアドレス。
func (s Subnet) LastUsable() IPv4 {
	if s.Prefix >= 31 {
		return s.Broadcast()
	}
	return s.Broadcast() - 1
}

// UsableCount は割り当てに使えるアドレスの数。
func (s Subnet) UsableCount() int64 { return int64(s.LastUsable()) - int64(s.FirstUsable()) + 1 }

// Contains はアドレスがこのサブネットに入っているか。
func (s Subnet) Contains(ip IPv4) bool { return ip&s.Mask() == s.Network }

// IsUsable はネットワークアドレス・ブロードキャストを除いた、割り当てに使えるアドレスか。
func (s Subnet) IsUsable(ip IPv4) bool { return ip >= s.FirstUsable() && ip <= s.LastUsable() }

func (s Subnet) String() string { return fmt.Sprintf("%s/%d", s.Network, s.Prefix) }
