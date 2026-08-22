package main

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"
)

func seedOpsRecords(n int) []OpsRecord {
	seed := make([]OpsRecord, 0, n)
	for i := 0; i < n; i++ {
		prio := OpsPriorityNormal
		if i%5 == 0 {
			prio = OpsPriorityHigh
		}
		if i%7 == 0 {
			prio = OpsPriorityCritical
		}
		seed = append(seed, OpsRecord{
			ID:       fmt.Sprintf("pond-%02d", i),
			Subject:  "water quality check",
			Owner:    "ops-team",
			Status:   OpsStatusQueued,
			Priority: prio,
			Revision: 1,
			Labels:   map[string]string{"site": "s1"},
		})
	}
	return seed
}

func TestOpsAuditForConcurrentAdd(t *testing.T) {
	audit := newOpsAudit()
	audit.Add("r1", "created", "alice")
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 3000; i++ {
			_ = audit.For("")
		}
	}()
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 3000; i++ {
			audit.Add("r2", "updated", "bob")
		}
	}()
	close(start)
	wg.Wait()
	if audit.Count() < 3000 {
		t.Fatalf("lost events: count=%d", audit.Count())
	}
}

func TestOpsAuditSinceConcurrentAdd(t *testing.T) {
	audit := newOpsAudit()
	audit.Add("r1", "created", "alice")
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 3000; i++ {
			_ = audit.Since(time.Time{})
		}
	}()
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 3000; i++ {
			audit.Add("r3", "checked", "carol")
		}
	}()
	close(start)
	wg.Wait()
	if audit.Count() < 3000 {
		t.Fatalf("lost events: count=%d", audit.Count())
	}
}

func TestOpsSearchParallelAll(t *testing.T) {
	svc := newOpsService(seedOpsRecords(50))
	page, err := svc.SearchParallel(context.Background(), OpsQuery{Owner: "ops-team"}, 4)
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 50 {
		t.Fatalf("total=%d want 50", page.Total)
	}
	seen := map[string]bool{}
	for _, item := range page.Items {
		if seen[item.ID] {
			t.Fatalf("duplicate item %s in page", item.ID)
		}
		seen[item.ID] = true
		if item.Owner != "ops-team" {
			t.Fatalf("unexpected owner %q", item.Owner)
		}
	}
}

func TestOpsSearchParallelSortedByPriority(t *testing.T) {
	svc := newOpsService(seedOpsRecords(50))
	page, err := svc.SearchParallel(context.Background(), OpsQuery{Owner: "ops-team"}, 4)
	if err != nil {
		t.Fatal(err)
	}
	prev := 5
	for _, item := range page.Items {
		w := item.Priority.Weight()
		if w > prev {
			t.Fatalf("priority order broken: %d after %d", w, prev)
		}
		prev = w
	}
}
