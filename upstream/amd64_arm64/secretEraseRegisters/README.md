# `secretEraseRegisters`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，0 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_tango`](linux_tango/) | `runtime` | [secretEraseRegisters_amd64.s](linux_tango/secretEraseRegisters_amd64.s) | [secretEraseRegisters_arm64.s](linux_tango/secretEraseRegisters_arm64.s) | 未标注 | 否 | 仅源码 |

## `linux_tango` · `secretEraseRegisters`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/secretEraseRegisters/v_98f3c0e487683257/) · [来源元数据](../../archive/amd64_arm64/secretEraseRegisters/v_98f3c0e487683257/meta.json)

原始签名 `func()()`，归档平台 `linux`。后续建议为按依赖环境单列。

bytedance/tango

AMD64 符号 `secretEraseRegisters`，2 条指令。上游文件 `src/runtime/secret_amd64.s`。

ARM64 符号 `secretEraseRegisters`，3 条指令。上游文件 `src/runtime/secret_arm64.s`。

amd64 依赖 runtime 包内其他辅助符号 ·secretEraseRegistersMcall | arm64 依赖 runtime 包内其他辅助符号 ·secretEraseRegistersMcall

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- AMD64 与 ARM64，golang/go，原包 `runtime`，原实现 `v_312bb6bdce88bb8a`。
