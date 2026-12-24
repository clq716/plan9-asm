# `p256SelectBase`

[第二轮首页](../../README.md) · [完整索引](../../index.csv) · [另一分类中的同名目录](../../amd64/p256SelectBase/README.md)

分类 `amd64_arm64`，共 1 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_ehoney`](linux_ehoney/) | `elliptic` | [p256SelectBase_amd64.s](linux_ehoney/p256SelectBase_amd64.s) | [p256SelectBase_arm64.s](linux_ehoney/p256SelectBase_arm64.s) | 未标注 | 否 | 仅源码 |
## `linux_ehoney` · `p256SelectBase`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/p256SelectBase/v_087d4e91652682a8/) · [来源元数据](../../archive/amd64_arm64/p256SelectBase/v_087d4e91652682a8/meta.json)

原始签名 `func([]uint64,[]uint64,int)()`，归档平台 `linux`。后续建议为优先静态评估。

seccome/Ehoney

AMD64 符号 `p256SelectBase`，52 条指令。上游文件 `tool/go/src/crypto/elliptic/p256_asm_amd64.s`。

ARM64 符号 `p256SelectBase`，33 条指令。上游文件 `tool/go/src/crypto/elliptic/p256_asm_arm64.s`。
