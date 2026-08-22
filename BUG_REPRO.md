# BUG_REPRO: aquaculture-water-service-002

## Bug 是什么
context 取消与超时没有向下游传播：`opsContext` 忽略父 context（改用 `context.Background()` 派生），`opsDelay` 不再监听 `ctx.Done()`，`OpsStore` 的 Get/Put/Update 全部丢失 `ctx.Done()` 预检查。调用方取消请求或超时到期后，操作仍继续执行、长时间不返回。

## 如何触发
1. `go test . -run '^TestOpsContextPropagatesCancel$' -count=1`
2. `go test . -run '^TestOpsDelayInterruptible$' -count=1`
3. `go test . -run '^TestOpsStoreGetHonorsCancel$' -count=1`
4. `go test . -run '^TestOpsStorePutHonorsCancel$' -count=1`
5. `go test . -run '^TestOpsStoreUpdateHonorsCancel$' -count=1`

## 真实错误信息
- `TestOpsContextPropagatesCancel`：派生 context 在父取消后 300ms 内未关闭 → `opsContext did not propagate parent cancellation`
- `TestOpsDelayInterruptible`：`opsDelay` 返回 nil（超时被忽略），测试失败
- `TestOpsStoreGetHonorsCancel`/Put/Update：已取消 context 下操作仍返回成功/NotFound，而非 `context.Canceled`
