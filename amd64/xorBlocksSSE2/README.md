# `xorBlocksSSE2`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_goku_lite`](linux_goku_lite/) | `argon2` | [xorBlocksSSE2_amd64.s](linux_goku_lite/xorBlocksSSE2_amd64.s) | 无 | 未标注 | 否 | 仅源码 |
| [`linux_crypto_and_5_more`](linux_crypto_and_5_more/) | `argon2` | [xorBlocksSSE2_amd64.s](linux_crypto_and_5_more/xorBlocksSSE2_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

## `linux_goku_lite` · `xorBlocksSSE2`

[第一轮切片、配置及关联测试](../../archive/amd64/xorBlocksSSE2/v_c4a38c2839f6ea7c/) · [来源元数据](../../archive/amd64/xorBlocksSSE2/v_c4a38c2839f6ea7c/meta.json)

原始签名 `func(*block,*block,*block,*block)()`，归档平台 `linux`。后续建议为优先静态评估。

eolinker/goku_lite

AMD64 符号 `xorBlocksSSE2`，20 条指令。上游文件 `pkg/mod/golang.org/x/crypto@v0.0.0-20200221231518-2aa609cf4a9d/argon2/blamka_amd64.s`。

## `linux_crypto_and_5_more` · `xorBlocksSSE2`

[第一轮切片、配置及关联测试](../../archive/amd64/xorBlocksSSE2/v_f18e49ecc233c23f/) · [来源元数据](../../archive/amd64/xorBlocksSSE2/v_f18e49ecc233c23f/meta.json)

原始签名 `func(*block,*block,*block,*block)()`，归档平台 `linux`。后续建议为优先静态评估。

golang/crypto, moby/buildkit, occupysaas/zeroauthy, podman-container-tools/buildah, status-im/status-go, t8y2/motty

AMD64 符号 `xorBlocksSSE2`，20 条指令。上游文件 `argon2/blamka_amd64.s`、`internal/crypto/argon2/blamka_amd64.s`、`internal/third_party/argon2/blamka_amd64.s`、`third_party/golang.org/x/crypto/argon2/blamka_amd64.s`、`vendor/golang.org/x/crypto/argon2/blamka_amd64.s`。
