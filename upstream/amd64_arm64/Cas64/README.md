# `Cas64`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，1 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_biscuit_and_golang_runtime_reading`](linux_biscuit_and_golang_runtime_reading/) | `atomic` | [Cas64_amd64.s](linux_biscuit_and_golang_runtime_reading/Cas64_amd64.s) | [Cas64_arm64.s](linux_biscuit_and_golang_runtime_reading/Cas64_arm64.s) | 未标注 | 是 | 函数组 |

## `linux_biscuit_and_golang_runtime_reading` · `Cas64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/Cas64/v_06af8236170a2add/) · [来源元数据](../../archive/amd64_arm64/Cas64/v_06af8236170a2add/meta.json)

原始签名 `func(*uint64,uint64,uint64)(bool)`，归档平台 `linux`。后续建议为优先静态评估。

mit-pdos/biscuit, zboya/golang_runtime_reading

AMD64 符号 `Cas64`，7 条指令。上游文件 `src/runtime/internal/atomic/asm_amd64.s`。

ARM64 符号 `Cas64`，11 条指令。上游文件 `src/runtime/internal/atomic/atomic_arm64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- AMD64 与 ARM64，seccome/Ehoney，原包 `atomic`，原实现 `v_8560b7fea83c3230`。
