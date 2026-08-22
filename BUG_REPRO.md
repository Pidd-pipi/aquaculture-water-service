# BUG_REPRO: aquaculture-water-service-004

## Bug 是什么
规则列表的 slice 底层数组被原地改写：`opsFilterRules`/`opsRuleSummary` 用 `s[:0]` 复用输入切片底层数组做原地压缩，`opsRules01`/`opsRules02` 返回包级共享池切片。按严重度过滤或去重后，原规则列表被污染（规则码重复/丢失），多次取同一规则组互相串改。

## 如何触发
1. `go test . -run '^TestOpsFilterRulesPreservesSource$' -count=1`
2. `go test . -run '^TestOpsRuleSummaryDedups$' -count=1`
3. `go test . -run '^TestOpsRules01PoolIsolation$' -count=1`
4. `go test . -run '^TestOpsRules02PoolIsolation$' -count=1`

## 真实错误信息
- `TestOpsFilterRulesPreservesSource`：过滤后源列表出现重复规则码/丢失规则
- `TestOpsRuleSummaryDedups`：去重后源规则被覆盖（`dup[2]` 内容变化）
- `TestOpsRules01PoolIsolation`：修改一次结果后再次调用拿到被改过的数据（`pool polluted`）
