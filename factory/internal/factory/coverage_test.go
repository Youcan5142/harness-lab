package factory

import "testing"

func TestHarnessCoverage(t *testing.T) {
	g := &Gate{Config: &Config{Gate: GateConfig{Skip: []string{"go-fuzz"}}}}
	c := harnessCoverage(g, map[string]bool{"go-build": true, "go-test-pr": true}, 10, 8, 2)
	if c.Detection != 100 {
		t.Errorf("確かめられた 8 件すべて鳴ったので 100%%: %v", c.Detection)
	}
	has := func(xs []string, x string) bool {
		for _, v := range xs {
			if v == x {
				return true
			}
		}
		return false
	}
	if !has(c.Covered, "go-test-smoke") || !has(c.Covered, "go-build") {
		t.Errorf("go-test-smoke は go-test-pr で確かめたことになるはず: %v", c.Covered)
	}
	if has(c.Uncovered, "go-fuzz") || has(c.Covered, "go-fuzz") {
		t.Errorf("gate.skip の手は数えないはず: %v", c.Uncovered)
	}
	if !has(c.Uncovered, "e2e") || c.StepCoverage <= 0 || c.StepCoverage >= 100 {
		t.Errorf("e2e はまだ確かめていない手: %+v", c)
	}
	if c.Steps != len(c.Covered)+len(c.Uncovered) {
		t.Errorf("数が合わない: %+v", c)
	}
}
