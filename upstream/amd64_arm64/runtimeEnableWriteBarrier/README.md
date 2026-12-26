# `runtimeEnableWriteBarrier`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `lscq` | [runtimeEnableWriteBarrier_amd64.s](runtimeEnableWriteBarrier_amd64.s) | [runtimeEnableWriteBarrier_arm64.s](runtimeEnableWriteBarrier_arm64.s) | 未标注 | 否 | 仅源码 |

## `runtimeEnableWriteBarrier`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/runtimeEnableWriteBarrier/v_2514b7198dec5826/) · [来源元数据](../../archive/amd64_arm64/runtimeEnableWriteBarrier/v_2514b7198dec5826/meta.json)

原始签名 `func()(bool)`，归档平台 `linux`。后续建议为按依赖环境单列。

bytedance/gopkg

AMD64 符号 `runtimeEnableWriteBarrier`，3 条指令。上游文件 `collection/lscq/asm.s`。

ARM64 符号 `runtimeEnableWriteBarrier`，3 条指令。上游文件 `collection/lscq/asm_arm64.s`。

amd64 正文直接引用 runtime·writeBarrier | arm64 正文直接引用 runtime·writeBarrier
