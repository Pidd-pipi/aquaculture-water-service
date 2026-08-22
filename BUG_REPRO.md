# BUG_REPRO: aquaculture-water-service-009

## Bug 是什么
规则校验链路形同虚设：`opsEvaluateViolations` 检测到违规直接 `return nil`（吞错）；`opsRuleViolation` 用 `%s` 格式化 sentinel 导致错误链断裂，`errors.Is` 匹配不上 `ErrOpsRuleViolation`；`opsViolationSentinel` 恒返回 false；`opsCollectViolations` 遇到首个违规即返回 nil。缺标签的记录照常通过校验且不报错。

## 如何触发
1. `go test . -run '^TestOpsEvaluateViolationsDetects$' -count=1`
2. `go test . -run '^TestOpsViolationChainCheck$' -count=1`
3. `go test . -run '^TestOpsSentinelMatch$' -count=1`
4. `go test . -run '^TestOpsViolationCollectCount$' -count=1`

## 真实错误信息
- `TestOpsEvaluateViolationsDetects`：`opsEvaluateViolations(record)` 返回 nil（违规被吞）
- `TestOpsViolationChainCheck`：`errors.Is(err, ErrOpsRuleViolation) = false`（链断裂）
- `TestOpsViolationCollectCount`：`collected 0 violations, want 8`
