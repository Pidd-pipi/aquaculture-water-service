# BUG_REPRO: aquaculture-water-service-006

## Bug 是什么
批量运维流转的租约管理失效：`OpsBatchService.ApplyBatch` 在循环内 `defer lease.Release()` 导致租约堆积到函数返回才释放；`commitOne` 的命名返回值 defer 把真实错误吞成 `ErrOpsPolicy`；`ApplySingle` 错误分支提前返回漏释放租约；`OpsLease.Release` 不归还计数且对重复释放无 nil 保护。批量数量超过租约上限即报池耗尽，失败时整体仍显示成功且错误丢失。

## 如何触发
1. `go test . -run '^TestOpsBatchAppliesAll$' -count=1`
2. `go test . -run '^TestOpsBatchPreservesError$' -count=1`
3. `go test . -run '^TestOpsBatchPartialCommitReleasesLeases$' -count=1`
4. `go test . -run '^TestOpsLeasePoolReuses$' -count=1`
5. `go test . -run '^TestOpsLeaseDoubleReleaseSafe$' -count=1`

## 真实错误信息
- `TestOpsBatchAppliesAll`：批量 5 条、租约上限 3 → `acquire failed: ops lease pool exhausted`
- `TestOpsBatchPreservesError`：错误被吞成 `ErrOpsPolicy`，`errors.Is(err, ErrOpsTransition)` 为 false
- `TestOpsLeasePoolReuses`：第 4 次 acquire 报 `ops lease pool exhausted`
- `TestOpsLeaseDoubleReleaseSafe`：重复释放触发 `panic: runtime error: invalid memory address or nil pointer dereference`（ops_lease.go Release 行）
