# `xorUint32`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `atomicbitops` | [xorUint32_amd64.s](xorUint32_amd64.s) | [xorUint32_arm64.s](xorUint32_arm64.s) | 未标注 | 否 | 函数组 |

## `xorUint32`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/xorUint32/v_7bcfae5f94182d6a/) · [来源元数据](../../archive/amd64_arm64/xorUint32/v_7bcfae5f94182d6a/meta.json)

原始签名 `func(*uint32,uint32)()`，归档平台 `linux`。后续建议为优先静态评估。

ProjectClash/Clash-Legacy, gvisor/gvisor, yaklang/yaklang

AMD64 符号 `xorUint32`，5 条指令。上游文件 `common/lowtun/netstack/gvisor/pkg/atomicbitops/atomicbitops_amd64.s`、`pkg/atomicbitops/atomicbitops_amd64.s`、`third_party/gvisor/pkg/atomicbitops/atomicbitops_amd64.s`。

ARM64 符号 `xorUint32`，11 条指令。上游文件 `common/lowtun/netstack/gvisor/pkg/atomicbitops/atomicbitops_arm64.s`、`pkg/atomicbitops/atomicbitops_arm64.s`、`third_party/gvisor/pkg/atomicbitops/atomicbitops_arm64.s`。
