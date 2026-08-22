# BUG_REPRO: aquaculture-water-service-001

## Bug 是什么
运维记录模块的并发读路径存在锁范围漂移与内部切片引用逃逸：`OpsAudit.For`/`OpsAudit.Since` 在空查询时直接返回内部 `events` 切片且不加读锁，`OpsStore.List` 的读路径丢失锁保护，`opsParallelFilter` 并行过滤时多个 goroutine 无同步地向共享切片写入且 `wg.Add` 在 goroutine 内调用。并发读写会触发 data race，并行检索结果缺条目、顺序错乱。

## 如何触发
1. `go test -race . -run '^TestOpsAuditForConcurrentAdd$' -count=1`
2. `go test -race . -run '^TestOpsAuditSinceConcurrentAdd$' -count=1`
3. `go test -race . -run '^TestOpsSearchParallelAll$' -count=1`
4. `go test -race . -run '^TestOpsSearchParallelSortedByPriority$' -count=1`

## 真实错误信息
```
WARNING: DATA RACE
Write at 0x00c00000c1e0 by goroutine 8:
  example.com/aquaculture-water-service.opsParallelFilter.func1()
      .../ops_query.go:93 +0x2b4
  example.com/aquaculture-water-service.opsParallelFilter.gowrap1()
      .../ops_query.go:96 +0x54
```
并行检索测试报 `total=0`/缺条目或 `data race`；审计并发测试报 `WARNING: DATA RACE`。
