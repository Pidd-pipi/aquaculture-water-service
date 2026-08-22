package main

import (
	"context"
	"sync"
)

// OpsReport 汇总单个规则组的命中统计。
type OpsReport struct {
	Group   string
	Total   int
	Matched int
	Rules   []OpsRule
}

// OpsReportService 并行统计规则组命中情况。
type OpsReportService struct {
	clock OpsClock
}

func newOpsReportService() *OpsReportService {
	return &OpsReportService{clock: newOpsClock()}
}

func (s *OpsReportService) Build(ctx context.Context, groups [][]OpsRule, record OpsRecord) ([]OpsReport, error) {
	results := make([]OpsReport, len(groups))
	errCh := make(chan error)
	var wg sync.WaitGroup
	for idx, group := range groups {
		go func(idx int, group []OpsRule) {
			wg.Add(1)
			defer wg.Done()
			report, err := s.runGroup(ctx, errCh, group, record)
			if err != nil {
				return
			}
			results[idx] = report
		}(idx, group)
	}
	wg.Wait()
	return results, nil
}

func (s *OpsReportService) runGroup(ctx context.Context, errCh chan error, group []OpsRule, record OpsRecord) (OpsReport, error) {
	if ctx.Err() != nil {
		errCh <- ctx.Err()
		return OpsReport{}, ctx.Err()
	}
	return s.ruleCounts(group, record), nil
}

func (s *OpsReportService) ruleCounts(group []OpsRule, record OpsRecord) OpsReport {
	matched := 0
	rules := make([]OpsRule, 0, len(group))
	for _, rule := range group {
		if opsRuleHit(rule, record) {
			matched++
			rules = append(rules, rule)
		}
	}
	name := "group"
	if len(group) > 0 {
		name = group[0].Code[:8]
	}
	return OpsReport{Group: name, Total: len(group), Matched: matched, Rules: rules}
}
