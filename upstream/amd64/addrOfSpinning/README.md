# `addrOfSpinning`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_yaklang`](linux_yaklang/) | `sync` | [addrOfSpinning_amd64.s](linux_yaklang/addrOfSpinning_amd64.s) | 无 | 未标注 | 否 | 仅源码 |
| [`linux_clash_legacy`](linux_clash_legacy/) | `sync` | [addrOfSpinning_amd64.s](linux_clash_legacy/addrOfSpinning_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

## `linux_yaklang` · `addrOfSpinning`

[第一轮切片、配置及关联测试](../../archive/amd64/addrOfSpinning/v_131c90aa96cde68b/) · [来源元数据](../../archive/amd64/addrOfSpinning/v_131c90aa96cde68b/meta.json)

原始签名 `func()(*int32)`，归档平台 `linux`。后续建议为按依赖环境单列。

yaklang/yaklang

AMD64 符号 `addrOfSpinning`，4 条指令。上游文件 `common/lowtun/netstack/gvisor/pkg/sync/runtime_spinning_amd64.s`。

amd64 正文直接引用 runtime·sched

## `linux_clash_legacy` · `addrOfSpinning`

[第一轮切片、配置及关联测试](../../archive/amd64/addrOfSpinning/v_24511a332d9c723c/) · [来源元数据](../../archive/amd64/addrOfSpinning/v_24511a332d9c723c/meta.json)

原始签名 `func()(*int32)`，归档平台 `linux`。后续建议为按依赖环境单列。

ProjectClash/Clash-Legacy

AMD64 符号 `addrOfSpinning`，4 条指令。上游文件 `third_party/gvisor/pkg/sync/runtime_spinning_asm_impl_amd64.s`。

amd64 正文直接引用 runtime·sched
