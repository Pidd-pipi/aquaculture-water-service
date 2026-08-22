package store

import (
	"example.com/aquaculture-water-service/domain"
	"testing"
)

func TestStoreTransitionRejectsTerminal(t *testing.T) {
	s := New()
	if err := s.Transition("pond-02", domain.PondStateAttention); err == nil {
		t.Fatal("stable pond transitioned back to attention")
	}
	if got := s.List()[1].WaterState; got != "stable" {
		t.Fatalf("pond-02 state = %q, want stable", got)
	}
}

func TestStoreTransitionAdvancesRecovery(t *testing.T) {
	s := New()
	if err := s.Transition("pond-01", domain.PondStateRecovery); err != nil {
		t.Fatalf("attention to recovery failed: %v", err)
	}
	if got := s.List()[0].WaterState; got != "recovery" {
		t.Fatalf("pond-01 state = %q, want recovery", got)
	}
}
