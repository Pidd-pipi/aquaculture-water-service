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
		defer lease.Release()
		rec, err := b.commitOne(ctx, record, target, actor)
		if err != nil {
			return updated, err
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
	rec, err := b.commitOne(ctx, record, target, actor)
	if err != nil {
		return OpsRecord{}, err
	}
	lease.Release()
	return rec, nil
}

func (b *OpsBatchService) commitOne(ctx context.Context, record OpsRecord, target OpsStatus, actor string) (rec OpsRecord, err error) {
	rec, err = b.service.Transition(ctx, record.ID, record.Revision, target, actor)
	defer func() {
		if err != nil {
			err = fmt.Errorf("%w: commit failed", ErrOpsPolicy)
		}
	}()
	return rec, err
}
