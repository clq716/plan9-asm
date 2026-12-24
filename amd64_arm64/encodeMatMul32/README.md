# `encodeMatMul32`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `base58` | [encodeMatMul32_amd64.s](encodeMatMul32_amd64.s) | [encodeMatMul32_arm64.s](encodeMatMul32_arm64.s) | 未标注 | 否 | 仅源码 |

## `encodeMatMul32`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/encodeMatMul32/v_cc9852a37da1ca8c/) · [来源元数据](../../archive/amd64_arm64/encodeMatMul32/v_cc9852a37da1ca8c/meta.json)

原始签名 `func(*[32]byte,*[intermediateSz32]uint64)()`，归档平台 `linux`。后续建议为优先静态评估。

solana-foundation/solana-go

AMD64 符号 `encodeMatMul32`，145 条指令。上游文件 `base58/matmul_amd64.s`。

ARM64 符号 `encodeMatMul32`，109 条指令。上游文件 `base58/matmul_arm64.s`。
