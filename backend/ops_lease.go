package main

import (
	"errors"
	"sync"
)

var errOpsLeaseExhausted = errors.New("ops lease pool exhausted")

// OpsLease 表示一次批量操作的租约，用完后必须 Release。
type OpsLease struct {
	pool *OpsLeasePool
}

// OpsLeasePool 限制同时占用的租约数量。
type OpsLeasePool struct {
	mu    sync.Mutex
	limit int
	used  int
}

func newOpsLeasePool(limit int) *OpsLeasePool {
	if limit < 1 {
		limit = 1
	}
	return &OpsLeasePool{limit: limit}
}

func (p *OpsLeasePool) Acquire() (*OpsLease, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.used >= p.limit {
		return nil, errOpsLeaseExhausted
	}
	p.used++
	return &OpsLease{pool: p}, nil
}

// Release 归还一个租约，使池中额度可被再次占用。多次调用同一租约是安全的：
// 仅第一次归还会扣减已用计数，后续调用为空操作。
func (l *OpsLease) Release() {
	if l == nil || l.pool == nil {
		return
	}
	l.pool.mu.Lock()
	defer l.pool.mu.Unlock()
	if l.pool == nil {
		return
	}
	l.pool.used--
	l.pool = nil
}

func (p *OpsLeasePool) Used() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.used
}
