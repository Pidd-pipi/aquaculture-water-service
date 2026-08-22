# BUG_REPRO: aquaculture-water-service-003

## Bug 是什么
错误链断裂导致分类全面失效：`wrapOps` 用 `fmt.Errorf("%s: %s: %v")` 丢失底层错误链，`opsCode` 丢失 sentinel 回退分支，`opsIsNotFound` 恒为 false，`opsErrorStatus` 恒返回 500。结果是不存在的记录、版本冲突、非法迁移全部被当成 internal 错误（HTTP 500）。

## 如何触发
1. `go test . -run '^TestOpsErrorChainPreserved$' -count=1`
2. `go test . -run '^TestOpsCodeClassifiesSentinels$' -count=1`
3. `go test . -run '^TestOpsIsNotFoundHelper$' -count=1`
4. `go test . -run '^TestOpsErrorStatusMapping$' -count=1`

## 真实错误信息
- `errors.Is(wrapOps(...), ErrOpsNotFound) = false`（链已断）
- `opsCode(ErrOpsNotFound) = "internal"`，应为 `"not_found"`
- `opsErrorStatus(ErrOpsNotFound) = 500`，应为 `404`；`opsErrorStatus(ErrOpsConflict) = 500`，应为 `409`
