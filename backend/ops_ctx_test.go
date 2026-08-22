package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestOpsContextPropagatesCancel(t *testing.T) {
	parent, cancel := context.WithCancel(context.Background())
	derived, derivedCancel := opsContext(parent, 10*time.Second)
	defer derivedCancel()
	cancel()
	select {
	case <-derived.Done():
	case <-time.After(300 * time.Millisecond):
		t.Fatal("opsContext did not propagate parent cancellation")
	}
}

func TestOpsDelayInterruptible(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	start := time.Now()
	err := opsDelay(ctx, 2*time.Second)
	if err == nil {
		t.Fatal("opsDelay returned nil despite ctx deadline")
	}
	if time.Since(start) > time.Second {
		t.Fatal("opsDelay did not interrupt on ctx deadline")
	}
}

func TestOpsStoreGetHonorsCancel(t *testing.T) {
	s := newOpsStore(nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := s.Get(ctx, "missing")
	if err == nil {
		t.Fatal("Get succeeded despite cancelled ctx")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Get returned %v, want context.Canceled", err)
	}
}

func TestOpsStorePutHonorsCancel(t *testing.T) {
	s := newOpsStore(nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := s.Put(ctx, OpsRecord{ID: "r1", Subject: "x", Owner: "o", Priority: OpsPriorityNormal, Status: OpsStatusQueued})
	if err == nil {
		t.Fatal("Put succeeded despite cancelled ctx")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Put returned %v, want context.Canceled", err)
	}
}

func TestOpsStoreUpdateHonorsCancel(t *testing.T) {
	s := newOpsStore([]OpsRecord{{ID: "r1", Subject: "x", Owner: "o", Priority: OpsPriorityNormal, Status: OpsStatusQueued, Revision: 1}})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := s.Update(ctx, OpsRecord{ID: "r1", Subject: "x", Owner: "o", Priority: OpsPriorityNormal, Status: OpsStatusActive, Revision: 1}, 1)
	if err == nil {
		t.Fatal("Update succeeded despite cancelled ctx")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Update returned %v, want context.Canceled", err)
	}
}
