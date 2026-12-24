# `MostSignificantOne64`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，1 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `bits` | [MostSignificantOne64_amd64.s](MostSignificantOne64_amd64.s) | [MostSignificantOne64_arm64.s](MostSignificantOne64_arm64.s) | 未标注 | 是 | 函数组 |

## `MostSignificantOne64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/MostSignificantOne64/v_754b081caec491fd/) · [来源元数据](../../archive/amd64_arm64/MostSignificantOne64/v_754b081caec491fd/meta.json)

原始签名 `func(uint64)(int)`，归档平台 `linux`。后续建议为优先静态评估。

ProjectClash/Clash-Legacy, gvisor/gvisor, yaklang/yaklang

AMD64 符号 `MostSignificantOne64`，5 条指令。上游文件 `common/lowtun/netstack/gvisor/pkg/bits/uint64_arch_amd64_asm.s`、`pkg/bits/uint64_arch_amd64_asm.s`、`third_party/gvisor/pkg/bits/uint64_arch_amd64_asm.s`。

ARM64 符号 `MostSignificantOne64`，8 条指令。上游文件 `common/lowtun/netstack/gvisor/pkg/bits/uint64_arch_arm64_asm.s`、`pkg/bits/uint64_arch_arm64_asm.s`、`third_party/gvisor/pkg/bits/uint64_arch_arm64_asm.s`。
