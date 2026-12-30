// このファイルは T-002 の受け入れ条件そのもの。工場が固定するので、AIは書き換えない。
package naming

import (
	"reflect"
	"testing"
)

func TestT002_AC1_prefix_and_zero_padded(t *testing.T) {
	got, err := Sequence("DEV", 8, 3, 3)
	if err != nil || !reflect.DeepEqual(got, []string{"DEV-008", "DEV-009", "DEV-010"}) {
		t.Fatalf("got %v, err %v", got, err)
	}
}

func TestT002_AC2_rejects_invalid_prefix(t *testing.T) {
	for _, p := range []string{"", "きき", "DEV 1", "ABCDEFGHIJKLMNOPQ"} {
		if _, err := Sequence(p, 1, 1, 3); err == nil {
			t.Errorf("接頭辞 %q はエラーのはず", p)
		}
	}
}

func TestT002_AC3_number_must_fit_digits(t *testing.T) {
	if _, err := Sequence("DEV", 998, 3, 3); err == nil {
		t.Fatal("1000 は3桁に入らないのでエラー")
	}
}

func TestT002_AC4_count_must_be_positive(t *testing.T) {
	if _, err := Sequence("DEV", 1, 0, 3); err == nil {
		t.Fatal("count=0 はエラー")
	}
}
