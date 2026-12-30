// このファイルは T-001 の受け入れ条件そのもの。工場が固定するので、AIは書き換えない。
package ipplan

import (
	"reflect"
	"strings"
	"testing"
)

func ips(texts ...string) []IPv4 {
	out := make([]IPv4, len(texts))
	for i, t := range texts {
		out[i] = MustParseIPv4(t)
	}
	return out
}

var lan = Subnet{Network: MustParseIPv4("192.168.10.0"), Prefix: 24}

func TestT001_AC1_consecutive_from_start(t *testing.T) {
	got, err := Allocate(lan, MustParseIPv4("192.168.10.20"), 3, nil)
	if err != nil || !reflect.DeepEqual(got, ips("192.168.10.20", "192.168.10.21", "192.168.10.22")) {
		t.Fatalf("got %v, err %v", got, err)
	}
}

func TestT001_AC2_skips_reserved(t *testing.T) {
	got, err := Allocate(lan, MustParseIPv4("192.168.10.20"), 3, ips("192.168.10.21", "192.168.10.23"))
	if err != nil || !reflect.DeepEqual(got, ips("192.168.10.20", "192.168.10.22", "192.168.10.24")) {
		t.Fatalf("got %v, err %v", got, err)
	}
}

func TestT001_AC3_never_network_address(t *testing.T) {
	got, err := Allocate(lan, MustParseIPv4("192.168.10.0"), 2, nil)
	if err != nil || !reflect.DeepEqual(got, ips("192.168.10.1", "192.168.10.2")) {
		t.Fatalf("got %v, err %v", got, err)
	}
}

func TestT001_AC3_never_broadcast_address(t *testing.T) {
	if got, err := Allocate(lan, MustParseIPv4("192.168.10.253"), 3, nil); err == nil {
		t.Fatalf("ブロードキャストを含めずに3つは取れないのでエラーのはず: got %v", got)
	}
	got, err := Allocate(lan, MustParseIPv4("192.168.10.253"), 2, nil)
	if err != nil || !reflect.DeepEqual(got, ips("192.168.10.253", "192.168.10.254")) {
		t.Fatalf("got %v, err %v", got, err)
	}
}

func TestT001_AC4_not_enough_reports_counts(t *testing.T) {
	_, err := Allocate(lan, MustParseIPv4("192.168.10.250"), 5, ips("192.168.10.251"))
	if err == nil || !strings.Contains(err.Error(), "必要数 5") || !strings.Contains(err.Error(), "空き数 4") {
		t.Fatalf("err = %v", err)
	}
}

func TestT001_AC5_start_outside_subnet(t *testing.T) {
	if _, err := Allocate(lan, MustParseIPv4("192.168.11.1"), 1, nil); err == nil {
		t.Fatal("サブネットの外ならエラー")
	}
}

func TestT001_AC6_count_must_be_positive(t *testing.T) {
	for _, n := range []int{0, -1} {
		if _, err := Allocate(lan, MustParseIPv4("192.168.10.1"), n, nil); err == nil {
			t.Fatalf("count=%d はエラー", n)
		}
	}
}
