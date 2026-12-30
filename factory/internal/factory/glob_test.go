package factory

import "testing"

func TestMatch(t *testing.T) {
	cases := []struct {
		pattern, path string
		want          bool
	}{
		{"**/*_test.go", "app/api/internal/ipplan/ipv4_test.go", true},
		{"**/*_test.go", "ipv4_test.go", true},
		{"**/*_test.go", "app/api/internal/ipplan/ipv4.go", false},
		{"app/web/src/**/*.test.tsx", "app/web/src/App.test.tsx", true},
		{"app/web/src/**/*.test.tsx", "app/web/src/parts/Form.test.tsx", true},
		{"app/web/src/**", "app/web/src/App.tsx", true},
		{"app/api/internal/**", "app/api/cmd/server/main.go", false},
		{"AGENTS.md", "AGENTS.md", true},
		{"AGENTS.md", "docs/AGENTS.md", false},
		{"tickets/**", "tickets/T-001/ticket.md", true},
		{"a?c", "abc", true},
		{"a?c", "a/c", false},
		{"go.sum", "go.sum", true},
		{"*.md", "x/README.md", false},
	}
	for _, c := range cases {
		if got := Match(c.pattern, c.path); got != c.want {
			t.Errorf("Match(%q, %q) = %v, want %v", c.pattern, c.path, got, c.want)
		}
	}
}
