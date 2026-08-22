# BUG_REPRO: aquaculture-water-service-007

## Bug 是什么
池塘生命周期状态机错位：`pondTransitionTable` 缺失 attention 的出边、却允许 stable（终态）重新进入 attention；`LifecycleTarget` 把 aerate/exchange/isolate 的目标状态映射错；`Store.Transition` 绕过状态机直接改写 `WaterState`；`intervene` handler 吞掉迁移错误。结果稳定塘可被标回待处理、恢复塘处理完不回稳定、非法迁移不报错。

## 如何触发
1. `go test ./api -run '^TestInterveneAdvanceAttentionToRecovery$' -count=1`
2. `go test ./api -run '^TestInterveneExchangeRecoveryToStable$' -count=1`
3. `go test ./api -run '^TestInterveneIsolateMovesToAttention$' -count=1`
4. `go test ./api -run '^TestInterveneExchangeAttentionRejected$' -count=1`
5. `go test ./domain -run '^TestPondLifecycleCanTransition$' -count=1`
6. `go test ./store -run '^TestStoreTransitionRejectsTerminal$' -count=1`

## 真实错误信息
- `TestInterveneAdvanceAttentionToRecovery`：aerate 后池塘状态是 `stable`/`attention` 而非 `recovery`
- `TestInterveneExchangeAttentionRejected`：对 attention 塘直接 exchange 返回 200 而非 409
- `TestPondLifecycleCanTransition`：`CanTransition(Stable, Attention)` 返回 true（终态可再迁移）
- `TestStoreTransitionRejectsTerminal`：stable 塘被 `Transition` 改回 attention（绕过状态机）
