package main

import "testing"

func TestRuleMergeIndependent(t *testing.T) {
	a := make([]OpsRule, 0, 32)
	a = append(a, opsRules08()...)
	b := opsRules09()
	merged := opsRuleMerge(a, b)
	if len(merged) != len(a)+len(b) {
		t.Fatalf("merged len = %d, want %d", len(merged), len(a)+len(b))
	}
	original := a[0].Name
	merged[0].Name = "mutated"
	if a[0].Name != original {
		t.Fatalf("merge aliased source: a[0].Name = %q", a[0].Name)
	}
}

func TestRuleSubsetNoAlias(t *testing.T) {
	src := opsRules08()
	subset := opsRuleSubset(src, []string{"OPS-0808"})
	if len(subset) != 1 {
		t.Fatalf("subset len = %d, want 1", len(subset))
	}
	if subset[0].Code != "OPS-0808" {
		t.Fatalf("subset code = %q, want OPS-0808", subset[0].Code)
	}
	original := src[0].Name
	subset[0].Name = "mutated"
	if src[0].Name != original {
		t.Fatalf("subset aliased source: src[0].Name = %q", src[0].Name)
	}
}

func TestRuleGroupBySeverityStable(t *testing.T) {
	src := opsRules08()
	groups := opsRuleGroupBySeverity(src)
	if len(groups) == 0 {
		t.Fatal("no groups produced")
	}
	for severity, group := range groups {
		for _, rule := range group {
			if rule.Severity != severity {
				t.Fatalf("rule %s has severity %s in %s group", rule.Code, rule.Severity, severity)
			}
		}
	}
	seen := map[string]bool{}
	for _, rule := range src {
		if seen[rule.Code] {
			t.Fatalf("source corrupted: duplicate code %s", rule.Code)
		}
		seen[rule.Code] = true
	}
	if len(seen) != 8 {
		t.Fatalf("source lost codes: %d", len(seen))
	}
}

func TestRuleCopyIndependent(t *testing.T) {
	src := opsRules10()
	copied := opsRuleCopy(src)
	original := src[0].Name
	copied[0].Name = "mutated"
	if src[0].Name != original {
		t.Fatalf("copy aliased source: src[0].Name = %q", src[0].Name)
	}
}
