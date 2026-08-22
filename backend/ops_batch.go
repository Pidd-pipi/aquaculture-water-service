package main

import (
	"context"
	"fmt"
)

// OpsBatchService 批量执行运维记录状态流转，按租约池限制并发占用。
type OpsBatchService struct {
	service *OpsService
	leases  *OpsLeasePool
}

func newOpsBatchService(service *OpsService, leases *OpsLeasePool) *OpsBatchService {
	return &OpsBatchService{service: service, leases: leases}
}

func (b *OpsBatchService) ApplyBatch(ctx context.Context, records []OpsRecord, target OpsStatus, actor string) ([]OpsRecord, error) {
	updated := make([]OpsRecord, 0, len(records))
	for _, record := range records {
		lease, err := b.leases.Acquire()
		if err != nil {
			return updated, err
		}
		// 每条记录处理完立即归还租约，而不是用 defer 推迟到函数返回：
		// defer 在循环中会累积到函数结束才执行，导致池中额度无法被复用，量大时很快耗尽。
		rec, commitErr := b.commitOne(ctx, record, target, actor)
		lease.Release()
		if commitErr != nil {
			return updated, commitErr
		}
		updated = append(updated, rec)
	}
	return updated, nil
}

func (b *OpsBatchService) ApplySingle(ctx context.Context, record OpsRecord, target OpsStatus, actor string) (OpsRecord, error) {
	lease, err := b.leases.Acquire()
	if err != nil {
		return OpsRecord{}, err
	}
	rec, commitErr := b.commitOne(ctx, record, target, actor)
	lease.Release()
	if commitErr != nil {
		return OpsRecord{}, commitErr
	}
	return rec, nil
}

func (b *OpsBatchService) commitOne(ctx context.Context, record OpsRecord, target OpsStatus, actor string) (OpsRecord, error) {
	rec, err := b.service.Transition(ctx, record.ID, record.Revision, target, actor)
	if err != nil {
		// 保留原始错误链（如 ErrOpsTransition / ErrOpsConflict），仅追加上下文，
		// 不要用 ErrOpsPolicy 覆盖，否则上层无法按类型识别真正的失败原因。
		return OpsRecord{}, fmt.Errorf("commit failed: %w", err)
	}
	return rec, nil
}
