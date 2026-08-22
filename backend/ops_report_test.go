package main

import (
	"context"
	"sync"
	"testing"
	"time"
)

func sampleOpsRecord() OpsRecord {
	return OpsRecord{
		ID:     "r1",
		Owner:  "ops",
		Labels: map[string]string{"site": "s1", "operator": "op", "evidence": "ev"},
	}
}

func TestReportBuildFull(t *testing.T) {
	svc := newOpsReportService()
	groups := opsReportGroups()
	start := make(chan struct{})
	got := make([]int, 2)
	var wg sync.WaitGroup
	wg.Add(2)
	for i := 0; i < 2; i++ {
		go func(idx int) {
			defer wg.Done()
			<-start
			reports, err := svc.Build(context.Background(), groups, sampleOpsRecord())
			if err != nil {
				got[idx] = -1
				return
			}
			got[idx] = len(reports)
		}(i)
	}
	close(start)
	wg.Wait()
	for i := 0; i < 2; i++ {
		if got[i] != 3 {
			t.Fatalf("worker %d got %d reports, want 3", i, got[i])
		}
	}
	reports, err := svc.Build(context.Background(), groups, sampleOpsRecord())
	if err != nil {
		t.Fatal(err)
	}
	total := 0
	for _, report := range reports {
		if report.Total == 0 {
			t.Fatalf("group %q has 0 rules", report.Group)
		}
		total += report.Total
	}
	if total != 24 {
		t.Fatalf("total rules = %d, want 24", total)
	}
}

func TestReportBuildErrorPath(t *testing.T) {
	svc := newOpsReportService()
	groups := opsReportGroups()
	start := make(chan struct{})
	done := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func() {
			<-start
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			_, err := svc.Build(ctx, groups, sampleOpsRecord())
			done <- err
		}()
	}
	close(start)
	for i := 0; i < 2; i++ {
		select {
		case err := <-done:
			if err == nil {
				t.Fatal("Build returned nil error on cancelled context")
			}
		case <-time.After(2 * time.Second):
			t.Fatal("Build hung on cancelled context")
		}
	}
}

func TestReportRuleCounts(t *testing.T) {
	svc := newOpsReportService()
	rec := OpsRecord{ID: "r2", Labels: map[string]string{"site": "s1"}}
	start := make(chan struct{})
	reports := make([]OpsReport, 2)
	var wg sync.WaitGroup
	wg.Add(2)
	for i := 0; i < 2; i++ {
		go func(idx int) {
			defer wg.Done()
			<-start
			reports[idx] = svc.ruleCounts(opsRules03(), rec)
		}(i)
	}
	close(start)
	wg.Wait()
	for i := 0; i < 2; i++ {
		if reports[i].Total != 8 {
			t.Fatalf("worker %d total = %d, want 8", i, reports[i].Total)
		}
		if reports[i].Matched != 0 {
			t.Fatalf("worker %d matched = %d, want 0 for incomplete labels", i, reports[i].Matched)
		}
	}
}

func reportGroupTotal() int {
	total := 0
	for _, group := range opsReportGroups() {
		total += len(group)
	}
	return total
}

func TestReportGroupsCoverage(t *testing.T) {
	start := make(chan struct{})
	totals := make([]int, 2)
	var wg sync.WaitGroup
	wg.Add(2)
	for i := 0; i < 2; i++ {
		go func(idx int) {
			defer wg.Done()
			<-start
			totals[idx] = reportGroupTotal()
		}(i)
	}
	close(start)
	wg.Wait()
	for i := 0; i < 2; i++ {
		if totals[i] != 24 {
			t.Fatalf("worker %d total rules = %d, want 24", i, totals[i])
		}
	}
}
