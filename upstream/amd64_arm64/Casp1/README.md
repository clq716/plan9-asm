# `Casp1`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 2 个实现，0 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_golang_go`](linux_golang_go/) | `atomic` | [Casp1_amd64.s](linux_golang_go/Casp1_amd64.s) | [Casp1_arm64.s](linux_golang_go/Casp1_arm64.s) | 未标注 | 否 | 仅源码 |
| [`linux_biscuit_and_golang_runtime_reading`](linux_biscuit_and_golang_runtime_reading/) | `atomic` | [Casp1_amd64.s](linux_biscuit_and_golang_runtime_reading/Casp1_amd64.s) | [Casp1_arm64.s](linux_biscuit_and_golang_runtime_reading/Casp1_arm64.s) | 未标注 | 否 | 仅源码 |

## `linux_golang_go` · `Casp1`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/Casp1/v_15e1c41caed7ed3f/) · [来源元数据](../../archive/amd64_arm64/Casp1/v_15e1c41caed7ed3f/meta.json)

原始签名 `func(*unsafe.Pointer,unsafe.Pointer,unsafe.Pointer)(bool) unsafe=unsafe`，归档平台 `linux`。后续建议为优先静态评估。

golang/go

AMD64 符号 `Casp1`，7 条指令。上游文件 `src/internal/runtime/atomic/atomic_amd64.s`。

ARM64 符号 `Casp1`，1 条指令。上游文件 `src/internal/runtime/atomic/atomic_arm64.s`。

ARM64 跳转至同包原子操作 <unlinkable>.Cas64(SB)，AMD64 无此依赖

仅 ARM64 端为纯跳转，AMD64 端有实际指令。

## `linux_biscuit_and_golang_runtime_reading` · `Casp1`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/Casp1/v_dc1c8a8e32017c27/) · [来源元数据](../../archive/amd64_arm64/Casp1/v_dc1c8a8e32017c27/meta.json)

原始签名 `func(*unsafe.Pointer,unsafe.Pointer,unsafe.Pointer)(bool) unsafe=unsafe`，归档平台 `linux`。后续建议为优先静态评估。

mit-pdos/biscuit, zboya/golang_runtime_reading

AMD64 符号 `Casp1`，7 条指令。上游文件 `src/runtime/internal/atomic/asm_amd64.s`。

ARM64 符号 `Casp1`，1 条指令。上游文件 `src/runtime/internal/atomic/asm_arm64.s`。

ARM64 跳转至同包原子操作 runtime/internal/atomic.Cas64(SB)，AMD64 无此依赖

仅 ARM64 端为纯跳转，AMD64 端有实际指令。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- AMD64 与 ARM64，seccome/Ehoney，原包 `atomic`，原实现 `v_e898c48e30e2c0cf`。
