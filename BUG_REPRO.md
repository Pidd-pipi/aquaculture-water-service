# BUG_REPRO: aquaculture-water-service-008

## Bug 是什么
运维报表并行构建的 WaitGroup/channel 生命周期错位：`OpsReportService.Build` 把 `wg.Add(1)` 放进 goroutine 内部（Wait 可能提前通过）、错误分支向无读者的无缓冲 channel 发送导致永久挂死、多个 goroutine 无同步写共享结果切片；`opsRuleHit` 恒返回 true；`opsReportGroups` 只返回一组规则。结果是报表统计少组、坏规则输入直接卡死。

## 如何触发
1. `go test -race . -run '^TestReportBuildFull$' -count=1`
2. `go test -race . -run '^TestReportBuildErrorPath$' -count=1`
3. `go test -race . -run '^TestReportRuleCounts$' -count=1`
4. `go test -race . -run '^TestReportGroupsCoverage$' -count=1`

## 真实错误信息
- `TestReportBuildFull`：`got 1 reports, want 3`（组数缺失）；`-race` 下报 `WARNING: DATA RACE`
- `TestReportBuildErrorPath`：取消 context 后 Build 2 秒不返回（挂死）
- `TestReportRuleCounts`：`matched = 8, want 0`（`opsRuleHit` 恒真）
- `TestReportGroupsCoverage`：`total rules = 8, want 24`（只返回一组规则）
