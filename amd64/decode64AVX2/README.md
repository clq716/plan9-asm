# `decode64AVX2`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 1 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `base58` | [decode64AVX2_amd64.s](decode64AVX2_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

## `decode64AVX2`

[第一轮切片、配置及关联测试](../../archive/amd64/decode64AVX2/v_9ab16234795a0db7/) · [来源元数据](../../archive/amd64/decode64AVX2/v_9ab16234795a0db7/meta.json)

原始签名 `func(*byte,int,*[64]byte)(int)`，归档平台 `linux`。后续建议为优先静态评估。

solana-foundation/solana-go

AMD64 符号 `decode64AVX2`，320 条指令。上游文件 `base58/avx2_amd64.s`。
