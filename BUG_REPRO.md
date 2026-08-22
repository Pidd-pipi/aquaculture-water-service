# BUG_REPRO: aquaculture-water-service-005

## Bug 是什么
空配置/零值路径没有兜底：`store.NewEmpty()` 返回 `ponds` 为 nil map 的 Store，`CreatePond` 直接写入 nil map；`domain.ApplyIntervention` 缺少 nil 池塘守卫；`newOpsPolicyRegistry(nil)` 返回 typed-nil 注册表，`opsPolicyProvider` 把 typed-nil 塞进接口导致判空恒真。空配置启动后一建记录就 panic，或空指针崩溃。

## 如何触发
1. `go test ./store -run '^TestStoreCreatePondEmptyStore$' -count=1`
2. `go test ./store -run '^TestStoreCreatePondRejectsDuplicate$' -count=1`
3. `go test ./store -run '^TestStoreListEmptyNotNull$' -count=1`
4. `go test ./domain -run '^TestApplyInterventionNilPond$' -count=1`
5. `go test . -run '^TestOpsPolicyRegistryEmptyDefault$' -count=1`
6. `go test . -run '^TestOpsPolicyProviderTypedNil$' -count=1`

## 真实错误信息
```
panic: runtime error: invalid memory address or nil pointer dereference
[signal SIGSEGV: segmentation violation code=0x2 addr=0x48 pc=0x1020aee0c]

goroutine 1 [running]:
example.com/aquaculture-water-service/domain.ApplyIntervention(...)
	.../domain/rules.go:8
main.main()
	.../cmd/paniccap/main.go:6 +0x1c
```
`TestStoreCreatePondEmptyStore` 报 `panic creating pond: assignment to entry in nil map`；`TestStoreCreatePondRejectsDuplicate` 报 `expected duplicate error for pond-01`（重复 ID 未拒绝）；`TestStoreListEmptyNotNull` 报 `List returned nil slice for empty store`。
