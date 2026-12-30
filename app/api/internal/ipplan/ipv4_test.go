package ipplan

import (
	"strings"
	"testing"
)

func TestSmokeParseIPv4RoundTrip(t *testing.T) {
	if got := MustParseIPv4("192.168.0.10").String(); got != "192.168.0.10" {
		t.Fatalf("got %s", got)
	}
}

func TestParseIPv4RejectsInvalid(t *testing.T) {
	for _, text := range []string{"", "1.2.3", "1.2.3.4.5", "256.0.0.1", "01.2.3.4", "1..3.4", "a.b.c.d", "-1.2.3.4", " 1.2.3.4", "1.2.3.4 ", "1234.1.1.1"} {
		t.Run(text, func(t *testing.T) {
			_, err := ParseIPv4(text)
			if err == nil {
				t.Fatalf("%q はエラーになるべき", text)
			}
			if !strings.Contains(err.Error(), text) {
				t.Errorf("エラー文に入力が入っていない: %v", err)
			}
		})
	}
}

func TestMustParseIPv4Panics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("panic するべき")
		}
	}()
	MustParseIPv4("x")
}

func TestAdd(t *testing.T) {
	ip := MustParseIPv4("10.0.0.255")
	if got, err := ip.Add(1); err != nil || got.String() != "10.0.1.0" {
		t.Errorf("+1 = %s, err %v", got, err)
	}
	if got, err := ip.Add(-1); err != nil || got.String() != "10.0.0.254" {
		t.Errorf("-1 = %s, err %v", got, err)
	}
}

func TestAddReachesBothEnds(t *testing.T) {
	if got, err := MustParseIPv4("255.255.255.254").Add(1); err != nil || got.String() != "255.255.255.255" {
		t.Errorf("上端: %s %v", got, err)
	}
	if got, err := MustParseIPv4("0.0.0.1").Add(-1); err != nil || got.String() != "0.0.0.0" {
		t.Errorf("下端: %s %v", got, err)
	}
}

func TestAddRejectsOverflow(t *testing.T) {
	if _, err := MustParseIPv4("255.255.255.255").Add(1); err == nil || !strings.Contains(err.Error(), "255.255.255.255") {
		t.Errorf("上にはみ出すとエラー: %v", err)
	}
	if _, err := MustParseIPv4("0.0.0.0").Add(-1); err == nil {
		t.Error("下にはみ出すとエラー")
	}
}
