# `memmove`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 2 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_biscuit`](linux_biscuit/) | `runtime` | [memmove_amd64.s](linux_biscuit/memmove_amd64.s) | [memmove_arm64.s](linux_biscuit/memmove_arm64.s) | 未标注 | 否 | 仅源码 |
| [`linux_golang_runtime_reading`](linux_golang_runtime_reading/) | `runtime` | [memmove_amd64.s](linux_golang_runtime_reading/memmove_amd64.s) | [memmove_arm64.s](linux_golang_runtime_reading/memmove_arm64.s) | 未标注 | 否 | 仅源码 |

## `linux_biscuit` · `memmove`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/memmove/v_8ceeb9253d6d956e/) · [来源元数据](../../archive/amd64_arm64/memmove/v_8ceeb9253d6d956e/meta.json)

原始签名 `func(unsafe.Pointer,unsafe.Pointer,uintptr)() unsafe=unsafe`，归档平台 `linux`。后续建议为按依赖环境单列。

mit-pdos/biscuit

AMD64 符号 `memmove`，360 条指令。上游文件 `src/runtime/memmove_amd64.s`。

ARM64 符号 `memmove`，69 条指令。上游文件 `src/runtime/memmove_arm64.s`。

amd64 正文直接引用 runtime·support_erms, runtime·useAVXmemmove

## `linux_golang_runtime_reading` · `memmove`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/memmove/v_de704f4eb19e3e78/) · [来源元数据](../../archive/amd64_arm64/memmove/v_de704f4eb19e3e78/meta.json)

原始签名 `func(unsafe.Pointer,unsafe.Pointer,uintptr)() unsafe=unsafe`，归档平台 `linux`。后续建议为按依赖环境单列。

zboya/golang_runtime_reading

AMD64 符号 `memmove`，361 条指令。上游文件 `src/runtime/memmove_amd64.s`。

ARM64 符号 `memmove`，44 条指令。上游文件 `src/runtime/memmove_arm64.s`。

amd64 正文直接引用 runtime·support_erms, runtime·useAVXmemmove
