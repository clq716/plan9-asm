# `Xadd64`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 2 个实现，2 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_ehoney`](linux_ehoney/) | `atomic` | [Xadd64_amd64.s](linux_biscuit_and_golang_runtime_reading/Xadd64_amd64.s) · [入口](linux_ehoney/Xadd64_amd64.s) | [Xadd64_arm64.s](linux_ehoney/Xadd64_arm64.s) | 未标注 | 是 | 函数组 |
| [`linux_biscuit_and_golang_runtime_reading`](linux_biscuit_and_golang_runtime_reading/) | `atomic` | [Xadd64_amd64.s](linux_biscuit_and_golang_runtime_reading/Xadd64_amd64.s) | [Xadd64_arm64.s](linux_biscuit_and_golang_runtime_reading/Xadd64_arm64.s) | 未标注 | 是 | 函数组 |

表中正文可由多个版本共用。“入口”链接指向保留本版本构建条件的汇编文件。头文件按各自入口所在目录查找。

## `linux_ehoney` · `Xadd64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/Xadd64/v_858d14a30179c60e/) · [来源元数据](../../archive/amd64_arm64/Xadd64/v_858d14a30179c60e/meta.json)

原始签名 `func(*uint64,int64)(uint64)`，归档平台 `linux`。后续建议为优先静态评估。

seccome/Ehoney

AMD64 符号 `Xadd64`，8 条指令。上游文件 `tool/go/src/runtime/internal/atomic/asm_amd64.s`。

ARM64 符号 `Xadd64`，8 条指令。上游文件 `tool/go/src/runtime/internal/atomic/atomic_arm64.s`。

## `linux_biscuit_and_golang_runtime_reading` · `Xadd64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/Xadd64/v_b91c17c31c9adea8/) · [来源元数据](../../archive/amd64_arm64/Xadd64/v_b91c17c31c9adea8/meta.json)

原始签名 `func(*uint64,int64)(uint64)`，归档平台 `linux`。后续建议为优先静态评估。

mit-pdos/biscuit, zboya/golang_runtime_reading

AMD64 符号 `Xadd64`，8 条指令。上游文件 `src/runtime/internal/atomic/asm_amd64.s`。

ARM64 符号 `Xadd64`，8 条指令。上游文件 `src/runtime/internal/atomic/atomic_arm64.s`。
