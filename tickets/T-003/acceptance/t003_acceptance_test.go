// このファイルは T-003 の受け入れ条件そのもの。工場が固定するので、AIは書き換えない。
package ipplan

import "testing"

func TestT003_AC1_formats_as_cidr(t *testing.T) {
	s, err := ParseSubnet("10.20.30.40/16")
	if err != nil || s.String() != "10.20.0.0/16" {
		t.Fatalf("got %v, err %v", s, err)
	}
}
