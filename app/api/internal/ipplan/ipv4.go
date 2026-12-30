package ipplan

import (
	"fmt"
	"strconv"
	"strings"
)

// IPv4 は32ビットの符号なし整数で持つIPv4アドレス。
type IPv4 uint32

// ParseIPv4 は "192.168.0.10" のような文字列を読む。先頭ゼロ（"01"）や空白は受け付けない。
func ParseIPv4(text string) (IPv4, error) {
	parts := strings.Split(text, ".")
	if len(parts) != 4 {
		return 0, fmt.Errorf("IPv4アドレスとして読めません: %q", text)
	}
	var v uint32
	for _, p := range parts {
		if p == "" || len(p) > 3 || (len(p) > 1 && p[0] == '0') {
			return 0, fmt.Errorf("IPv4アドレスとして読めません: %q", text)
		}
		n, err := strconv.ParseUint(p, 10, 8)
		if err != nil {
			return 0, fmt.Errorf("IPv4アドレスとして読めません: %q", text)
		}
		v = v<<8 | uint32(n)
	}
	return IPv4(v), nil
}

// MustParseIPv4 はテストや定数用。読めなければ panic する。
func MustParseIPv4(text string) IPv4 {
	ip, err := ParseIPv4(text)
	if err != nil {
		panic(err)
	}
	return ip
}

// Add は offset 個先のアドレスを返す。0.0.0.0〜255.255.255.255 をはみ出すとエラー。
func (ip IPv4) Add(offset int64) (IPv4, error) {
	next := int64(ip) + offset
	if next < 0 || next > 0xFFFFFFFF {
		return 0, fmt.Errorf("%s から %d 進むとIPv4の範囲を超えます", ip, offset)
	}
	return IPv4(next), nil
}

func (ip IPv4) String() string {
	return fmt.Sprintf("%d.%d.%d.%d", byte(ip>>24), byte(ip>>16), byte(ip>>8), byte(ip))
}
