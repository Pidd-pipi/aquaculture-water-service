package main

import (
	"context"
	"errors"
	"fmt"
	"testing"
)

func seedBatchRecords(n int, status OpsStatus) []OpsRecord {
	records := make([]OpsRecord, 0, n)
	for i := 0; i < n; i++ {
		records = append(records, OpsRecord{
			ID:       fmt.Sprintf("batch-%02d", i),
			Subject:  "batch transition",
			Owner:    "ops",
			Status:   status,
			Priority: OpsPriorityNormal,
			Revision: 1,
			Labels:   map[string]string{"site": "s1"},
		})
	}
	return records
}

func TestOpsBatchAppliesAll(t *testing.T) {
	svc := newOpsService(seedBatchRecords(5, OpsStatusQueued))
	batch := newOpsBatchService(svc, newOpsLeasePool(3))
	updated, err := batch.ApplyBatch(context.Background(), seedBatchRecords(5, OpsStatusQueued), OpsStatusActive, "bob")
	if err != nil {
		t.Fatalf("batch failed: %v", err)
	}
	if len(updated) != 5 {
		t.Fatalf("updated %d records, want 5", len(updated))
	}
	if got := svc.Snapshot().Active; got != 5 {
		t.Fatalf("active count = %d, want 5", got)
	}
}

func TestOpsBatchPreservesError(t *testing.T) {
	svc := newOpsService(seedBatchRecords(1, OpsStatusClosed))
	batch := newOpsBatchService(svc, newOpsLeasePool(2))
	_, err := batch.ApplyBatch(context.Background(), seedBatchRecords(1, OpsStatusClosed), OpsStatusActive, "bob")
	if err == nil {
		t.Fatal("expected transition error")
	}
	if !errors.Is(err, ErrOpsTransition) {
		t.Fatalf("error = %v, want ErrOpsTransition in chain", err)
	}
}

func TestOpsBatchPartialCommitReleasesLeases(t *testing.T) {
	seed := seedBatchRecords(2, OpsStatusQueued)
	seed[1].Status = OpsStatusClosed
	svc := newOpsService(seed)
	pool := newOpsLeasePool(3)
	batch := newOpsBatchService(svc, pool)
	records := []OpsRecord{
		{ID: "batch-00", Subject: "ok", Owner: "ops", Status: OpsStatusQueued, Priority: OpsPriorityNormal, Revision: 1, Labels: map[string]string{"site": "s1"}},
		{ID: "batch-01", Subject: "bad", Owner: "ops", Status: OpsStatusClosed, Priority: OpsPriorityNormal, Revision: 1, Labels: map[string]string{"site": "s1"}},
	}
	_, err := batch.ApplyBatch(context.Background(), records, OpsStatusActive, "bob")
	if err == nil {
		t.Fatal("expected error for illegal transition")
	}
	if used := pool.Used(); used != 0 {
		t.Fatalf("leases still held after failed batch: used=%d", used)
	}
}

func TestOpsLeasePoolReuses(t *testing.T) {
	pool := newOpsLeasePool(3)
	for i := 0; i < 4; i++ {
		lease, err := pool.Acquire()
		if err != nil {
			t.Fatalf("acquire %d failed: %v", i, err)
		}
		lease.Release()
	}
	if used := pool.Used(); used != 0 {
		t.Fatalf("pool used = %d after releases", used)
	}
}

func TestOpsLeaseDoubleReleaseSafe(t *testing.T) {
	pool := newOpsLeasePool(2)
	lease, err := pool.Acquire()
	if err != nil {
		t.Fatal(err)
	}
	lease.Release()
	lease.Release()
	if used := pool.Used(); used != 0 {
		t.Fatalf("pool used = %d after double release", used)
	}
}
