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

// Build 并行统计每个规则组的命中情况。任意组在执行前发现上下文已取消，
// 立即返回该错误，已启动的组会随 wg 收敛后一并结束，不会阻塞调用方。
func (s *OpsReportService) Build(ctx context.Context, groups [][]OpsRule, record OpsRecord) ([]OpsReport, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	results := make([]OpsReport, len(groups))
	// errCh 用缓冲容量等于组数，保证写入端永远不会因为无人接收而阻塞，
	// 从而避免坏输入或取消场景下 goroutine 泄漏、整个 Build 卡死。
	errCh := make(chan error, len(groups))
	var wg sync.WaitGroup
	// mu 仅保护 results 的并发写入；各 goroutine 写各自下标本可免锁，
	// 但 runGroup 在失败路径下返回零值时仍用锁统一落点，避免误判。
	var mu sync.Mutex
	for idx, group := range groups {
		wg.Add(1)
		go func(idx int, group []OpsRule) {
			defer wg.Done()
			report, err := s.runGroup(ctx, group, record)
			if err != nil {
				errCh <- err
				return
			}
			mu.Lock()
			results[idx] = report
			mu.Unlock()
		}(idx, group)
	}
	wg.Wait()
	close(errCh)
	var firstErr error
	for err := range errCh {
		if firstErr == nil {
			firstErr = err
		}
	}
	if firstErr != nil {
		return results, firstErr
	}
	return results, nil
}

func (s *OpsReportService) runGroup(ctx context.Context, group []OpsRule, record OpsRecord) (OpsReport, error) {
	if err := ctx.Err(); err != nil {
		return OpsReport{}, err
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
	return OpsReport{Group: opsGroupName(group), Total: len(group), Matched: matched, Rules: rules}
}

// opsGroupName 取规则组首条规则的 Code 前缀作为组名，缺失或过短时回退到默认名，
// 避免 Code[:8] 越界 panic 导致整组统计挂死。
func opsGroupName(group []OpsRule) string {
	const fallback = "group"
	if len(group) == 0 {
		return fallback
	}
	code := group[0].Code
	if len(code) < 8 {
		if code == "" {
			return fallback
		}
		return code
	}
	return code[:8]
}
