package main

import "testing"

func TestOpsFilterRulesPreservesSource(t *testing.T) {
	all := opsRules()
	high := opsFilterRules(all, OpsPriorityHigh)
	if len(high) == 0 {
		t.Fatal("no high severity rules filtered")
	}
	for _, r := range high {
		if r.Severity != OpsPriorityHigh {
			t.Fatalf("filtered rule %s has severity %s", r.Code, r.Severity)
		}
	}
	seen := map[string]bool{}
	for _, r := range all {
		if seen[r.Code] {
			t.Fatalf("duplicate code %s after filtering", r.Code)
		}
		seen[r.Code] = true
	}
	if len(seen) != len(all) {
		t.Fatalf("source lost %d rules", len(all)-len(seen))
	}
}

func TestOpsRuleSummaryDedups(t *testing.T) {
	dup := opsRules()
	if len(dup) < 3 {
		t.Fatal("expected rule list")
	}
	orig2 := dup[2]
	dup[0].Code = dup[1].Code
	summary := opsRuleSummary(dup)
	if len(summary) != len(dup)-1 {
		t.Fatalf("summary len = %d, want %d", len(summary), len(dup)-1)
	}
	if dup[2].Code != orig2.Code || dup[2].Name != orig2.Name {
		t.Fatalf("source rule at index 2 corrupted by summary: %+v", dup[2])
	}
}

func TestOpsRules01PoolIsolation(t *testing.T) {
	a := opsRules01()
	if len(a) == 0 {
		t.Fatal("opsRules01 empty")
	}
	originalName := a[0].Name
	a[0].Name = "mutated"
	b := opsRules01()
	if b[0].Name != originalName {
		t.Fatalf("opsRules01 pool polluted: %q", b[0].Name)
	}
}

func TestOpsRules02PoolIsolation(t *testing.T) {
	a := opsRules02()
	if len(a) == 0 {
		t.Fatal("opsRules02 empty")
	}
	originalName := a[0].Name
	a[0].Name = "mutated"
	b := opsRules02()
	if b[0].Name != originalName {
		t.Fatalf("opsRules02 pool polluted: %q", b[0].Name)
	}
}
