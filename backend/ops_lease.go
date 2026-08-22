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

func (l *OpsLease) Release() {
	l.pool.mu.Lock()
	defer l.pool.mu.Unlock()
	l.pool = nil
}

func (p *OpsLeasePool) Used() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.used
}
