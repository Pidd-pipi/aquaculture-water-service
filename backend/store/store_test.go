package store

import (
	"example.com/aquaculture-water-service/domain"
	"testing"
)

func TestStoreCreatePondEmptyStore(t *testing.T) {
	s := NewEmpty()
	defer func() {
		if rec := recover(); rec != nil {
			t.Fatalf("panic creating pond: %v", rec)
		}
	}()
	if err := s.CreatePond(&domain.Pond{ID: "pond-99", Name: "Test", WaterState: "attention"}); err != nil {
		t.Fatal(err)
	}
	if got := len(s.List()); got != 1 {
		t.Fatalf("got %d ponds, want 1", got)
	}
}

func TestStoreCreatePondRejectsDuplicate(t *testing.T) {
	s := New()
	if err := s.CreatePond(&domain.Pond{ID: "pond-01", Name: "Dup", WaterState: "attention"}); err == nil {
		t.Fatal("expected duplicate error for pond-01")
	}
}

func TestStoreListEmptyNotNull(t *testing.T) {
	s := NewEmpty()
	if ponds := s.List(); ponds == nil {
		t.Fatal("List returned nil slice for empty store")
	}
}
