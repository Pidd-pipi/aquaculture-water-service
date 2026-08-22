package main

import (
	"errors"
	"testing"
)

func noLabelRecord() OpsRecord {
	return OpsRecord{ID: "r9", Owner: "ops", Labels: map[string]string{}}
}

func TestOpsEvaluateViolationsDetects(t *testing.T) {
	err := opsEvaluateViolations(noLabelRecord())
	if err == nil {
		t.Fatal("violations not detected")
	}
	if !errors.Is(err, ErrOpsRuleViolation) {
		t.Fatalf("error = %v, want ErrOpsRuleViolation in chain", err)
	}
}

func TestOpsViolationChainCheck(t *testing.T) {
	rule := opsRules05()[0]
	err := opsRuleViolation(rule, noLabelRecord())
	if err == nil {
		t.Fatal("expected violation error")
	}
	if !errors.Is(err, ErrOpsRuleViolation) {
		t.Fatalf("chain broken: %v", err)
	}
}

func TestOpsSentinelMatch(t *testing.T) {
	rule := opsRules05()[0]
	if !opsViolationSentinel(opsRuleViolation(rule, noLabelRecord())) {
		t.Fatal("violation sentinel not recognized")
	}
	if opsViolationSentinel(nil) {
		t.Fatal("nil error classified as violation")
	}
}

func TestOpsViolationCollectCount(t *testing.T) {
	violations := opsCollectViolations(noLabelRecord())
	if len(violations) != 8 {
		t.Fatalf("collected %d violations, want 8", len(violations))
	}
	for _, err := range violations {
		if !errors.Is(err, ErrOpsRuleViolation) {
			t.Fatalf("collected error chain broken: %v", err)
		}
	}
}
