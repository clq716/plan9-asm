# `salsa2020XORKeyStream`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 3 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_goku_lite`](linux_goku_lite/) | `salsa` | [salsa2020XORKeyStream_amd64.s](linux_goku_lite/salsa2020XORKeyStream_amd64.s) | 无 | 未标注 | 否 | 仅源码 |
| [`linux_crypto_and_4_more`](linux_crypto_and_4_more/) | `salsa` | [salsa2020XORKeyStream_amd64.s](linux_crypto_and_4_more/salsa2020XORKeyStream_amd64.s) | 无 | 未标注 | 否 | 仅源码 |
| [`linux_bytom_and_codeclass`](linux_bytom_and_codeclass/) | `salsa` | [salsa2020XORKeyStream_amd64.s](linux_bytom_and_codeclass/salsa2020XORKeyStream_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

## `linux_goku_lite` · `salsa2020XORKeyStream`

[第一轮切片、配置及关联测试](../../archive/amd64/salsa2020XORKeyStream/v_2d481212d38374c2/) · [来源元数据](../../archive/amd64/salsa2020XORKeyStream/v_2d481212d38374c2/meta.json)

原始签名 `func(*byte,*byte,uint64,*byte,*byte)()`，归档平台 `linux`。后续建议为优先静态评估。

eolinker/goku_lite

AMD64 符号 `salsa2020XORKeyStream`，862 条指令。上游文件 `pkg/mod/golang.org/x/crypto@v0.0.0-20200221231518-2aa609cf4a9d/salsa20/salsa/salsa20_amd64.s`。

## `linux_crypto_and_4_more` · `salsa2020XORKeyStream`

[第一轮切片、配置及关联测试](../../archive/amd64/salsa2020XORKeyStream/v_9bfd0fa8a2166705/) · [来源元数据](../../archive/amd64/salsa2020XORKeyStream/v_9bfd0fa8a2166705/meta.json)

原始签名 `func(*byte,*byte,uint64,*byte,*byte)()`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core, golang/crypto, moby/buildkit, podman-container-tools/buildah, t8y2/motty

AMD64 符号 `salsa2020XORKeyStream`，859 条指令。上游文件 `salsa20/salsa/salsa20_amd64.s`、`third_party/golang.org/x/crypto/salsa20/salsa/salsa20_amd64.s`、`vendor/golang.org/x/crypto/salsa20/salsa/salsa20_amd64.s`。

## `linux_bytom_and_codeclass` · `salsa2020XORKeyStream`

[第一轮切片、配置及关联测试](../../archive/amd64/salsa2020XORKeyStream/v_f2ed56bcae5344f1/) · [来源元数据](../../archive/amd64/salsa2020XORKeyStream/v_f2ed56bcae5344f1/meta.json)

原始签名 `func(*byte,*byte,uint64,*byte,*byte)()`，归档平台 `linux`。后续建议为优先静态评估。

BytomDAO/bytom, Golangltd/codeclass

AMD64 符号 `salsa2020XORKeyStream`，868 条指令。上游文件 `interface{}/src/golang.org/x/crypto/salsa20/salsa/salsa2020_amd64.s`、`lib/golang.org/x/crypto/salsa20/salsa/salsa2020_amd64.s`。
