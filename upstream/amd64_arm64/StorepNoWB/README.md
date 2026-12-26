# `StorepNoWB`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，1 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_ehoney`](linux_ehoney/) | `atomic` | [StorepNoWB_amd64.s](linux_ehoney/StorepNoWB_amd64.s) | [StorepNoWB_arm64.s](linux_ehoney/StorepNoWB_arm64.s) | 未标注 | 是 | 函数组 |

## `linux_ehoney` · `StorepNoWB`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/StorepNoWB/v_6cb58e0dc495589e/) · [来源元数据](../../archive/amd64_arm64/StorepNoWB/v_6cb58e0dc495589e/meta.json)

原始签名 `func(unsafe.Pointer,unsafe.Pointer)() unsafe=unsafe`，归档平台 `linux`。后续建议为优先静态评估。

seccome/Ehoney

AMD64 符号 `StorepNoWB`，4 条指令。上游文件 `tool/go/src/runtime/internal/atomic/asm_amd64.s`。

ARM64 符号 `StorepNoWB`，1 条指令。上游文件 `tool/go/src/runtime/internal/atomic/atomic_arm64.s`。

ARM64 跳转至同包原子操作 runtime/internal/atomic.Store64(SB)，AMD64 无此依赖

仅 ARM64 端为纯跳转，AMD64 端有实际指令。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- AMD64 与 ARM64，mit-pdos/biscuit, zboya/golang_runtime_reading，原包 `atomic`，原实现 `v_666fd5b951be025c`。
