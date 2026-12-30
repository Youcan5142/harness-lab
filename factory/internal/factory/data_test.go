package factory

import (
	"reflect"
	"regexp"
	"testing"
)

func TestCountLinesLeavesOutDataFiles(t *testing.T) {
	numstat := "10\t2\tapp/api/internal/voyage/route.go\n300\t0\tapp/api/internal/voyage/seaways.go\n-\t-\timg.png\n"
	total, data := countLines(numstat, []string{"app/api/internal/voyage/seaways.go"})
	if total != 12 || data != 300 {
		t.Fatalf("total=%d data=%d, 12 と 300 のはず", total, data)
	}
	if total, _ := countLines(numstat, nil); total != 312 {
		t.Fatalf("dataFiles なしなら全部数える: %d", total)
	}
}

func TestGlobRegexp(t *testing.T) {
	cases := []struct {
		glob, path string
		want       bool
	}{
		{"app/api/internal/voyage/seaways.go", "app/api/internal/voyage/seaways.go", true},
		{"app/api/internal/voyage/seaways.go", "app/api/internal/voyage/seawaysXgo", false},
		{"**/data_*.go", "app/api/x/data_ports.go", true},
		{"**/data_*.go", "data_ports.go", true},
		{"app/*/data.go", "app/api/x/data.go", false},
	}
	for _, c := range cases {
		if got := regexp.MustCompile(globRegexp(c.glob)).MatchString(c.path); got != c.want {
			t.Errorf("%s ~ %s = %v, want %v", c.glob, c.path, got, c.want)
		}
	}
}

func TestChangedGoPackages(t *testing.T) {
	changed := []string{"M app/api/internal/voyage/route.go", "A app/api/internal/voyage/route_test.go",
		"M app/api/internal/voyage/seaways.go", "M app/web/src/App.tsx", "D app/api/old/old.go", "M app/api/internal/httpapi/api.go"}
	got := changedGoPackages(changed, []string{"app/api/internal/voyage/seaways.go"})
	want := []string{"./app/api/internal/httpapi", "./app/api/internal/voyage"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
