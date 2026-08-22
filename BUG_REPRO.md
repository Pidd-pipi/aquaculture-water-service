# BUG_REPRO: aquaculture-water-service-010

## Bug 是什么
规则合并/复制/子集/分组共享底层数组：`opsRuleMerge` 复用 `a[:0]` 原地追加，`opsRuleCopy` 直接返回原切片，`opsRuleSubset` 返回 `rules[:n]` 视图，`opsRuleGroupBySeverity` 在源切片底层上原地压缩。任一处修改都会回写源数据，一个分组的改动串到另一组。

## 如何触发
1. `go test . -run '^TestRuleMergeIndependent$' -count=1`
2. `go test . -run '^TestRuleSubsetNoAlias$' -count=1`
3. `go test . -run '^TestRuleGroupBySeverityStable$' -count=1`
4. `go test . -run '^TestRuleCopyIndependent$' -count=1`

## 真实错误信息
- `TestRuleMergeIndependent`：合并结果修改 `merged[0]` 后 `a[0]` 跟着变（共享底层数组）
- `TestRuleSubsetNoAlias`：子集返回 `rules[:1]`，内容是 `OPS-0801` 而非 `OPS-0808`
- `TestRuleGroupBySeverityStable`：分组后源列表规则码重复/丢失
- `TestRuleCopyIndependent`：`copy[0].Name` 修改回写源切片
