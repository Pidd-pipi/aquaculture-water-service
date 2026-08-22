package domain

import "testing"

func TestPondLifecycleCanTransition(t *testing.T) {
	lc := NewPondLifecycle()
	if lc.CanTransition(PondStateStable, PondStateAttention) {
		t.Fatal("stable is terminal but CanTransition allows re-entry")
	}
	if !lc.CanTransition(PondStateAttention, PondStateRecovery) {
		t.Fatal("attention should advance to recovery")
	}
	if !lc.CanTransition(PondStateRecovery, PondStateStable) {
		t.Fatal("recovery should complete to stable")
	}
}
