# `swapUint32`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `safecopy` | [swapUint32_amd64.s](swapUint32_amd64.s) | [swapUint32_arm64.s](swapUint32_arm64.s) | 未标注 | 否 | 仅源码 |

## `swapUint32`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/swapUint32/v_03d52171866c7dfb/) · [来源元数据](../../archive/amd64_arm64/swapUint32/v_03d52171866c7dfb/meta.json)

原始签名 `func(unsafe.Pointer,uint32)(uint32,int32) unsafe=unsafe`，归档平台 `linux`。后续建议为优先静态评估。

ProjectClash/Clash-Legacy, gvisor/gvisor

AMD64 符号 `swapUint32`，6 条指令。上游文件 `pkg/safecopy/atomic_amd64.s`、`third_party/gvisor/pkg/safecopy/atomic_amd64.s`。

ARM64 符号 `swapUint32`，8 条指令。上游文件 `pkg/safecopy/atomic_arm64.s`、`third_party/gvisor/pkg/safecopy/atomic_arm64.s`。
