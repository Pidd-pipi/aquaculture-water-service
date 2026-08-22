package domain

import "testing"

func TestApplyInterventionNilPond(t *testing.T) {
	defer func() {
		if rec := recover(); rec != nil {
			t.Fatalf("panic: %v", rec)
		}
	}()
	if err := ApplyIntervention(nil, "aerate"); err == nil {
		t.Fatal("expected error for nil pond")
	}
}
