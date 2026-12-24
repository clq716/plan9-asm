# `hashBlocksSSE4`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 3 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_cloudflare_go`](linux_cloudflare_go/) | `blake2b` | [hashBlocksSSE4_amd64.s](linux_cloudflare_go/hashBlocksSSE4_amd64.s) | 无 | 未标注 | 否 | 仅源码 |
| [`linux_bytom_and_2_more`](linux_bytom_and_2_more/) | `blake2b` | [hashBlocksSSE4_amd64.s](linux_bytom_and_2_more/hashBlocksSSE4_amd64.s) | 无 | 未标注 | 否 | 仅源码 |
| [`linux_crypto_and_4_more`](linux_crypto_and_4_more/) | `blake2b` | [hashBlocksSSE4_amd64.s](linux_crypto_and_4_more/hashBlocksSSE4_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

## `linux_cloudflare_go` · `hashBlocksSSE4`

[第一轮切片、配置及关联测试](../../archive/amd64/hashBlocksSSE4/v_066e3f461dc7de8b/) · [来源元数据](../../archive/amd64/hashBlocksSSE4/v_066e3f461dc7de8b/meta.json)

原始签名 `func(*[8]uint64,*[2]uint64,uint64,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

cloudflare/go

AMD64 符号 `hashBlocksSSE4`，1404 条指令。上游文件 `src/vendor/golang.org/x/crypto/blake2b/blake2b_amd64.s`。

## `linux_bytom_and_2_more` · `hashBlocksSSE4`

[第一轮切片、配置及关联测试](../../archive/amd64/hashBlocksSSE4/v_0fd7d54f9adce91b/) · [来源元数据](../../archive/amd64/hashBlocksSSE4/v_0fd7d54f9adce91b/meta.json)

原始签名 `func(*[8]uint64,*[2]uint64,uint64,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

BytomDAO/bytom, Golangltd/codeclass, eolinker/goku_lite

AMD64 符号 `hashBlocksSSE4`，1407 条指令。上游文件 `interface{}/src/golang.org/x/crypto/blake2b/blake2b_amd64.s`、`lib/golang.org/x/crypto/blake2b/blake2b_amd64.s`、`pkg/mod/golang.org/x/crypto@v0.0.0-20200221231518-2aa609cf4a9d/blake2b/blake2b_amd64.s`。

## `linux_crypto_and_4_more` · `hashBlocksSSE4`

[第一轮切片、配置及关联测试](../../archive/amd64/hashBlocksSSE4/v_7637ef38afe21982/) · [来源元数据](../../archive/amd64/hashBlocksSSE4/v_7637ef38afe21982/meta.json)

原始签名 `func(*[8]uint64,*[2]uint64,uint64,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core, golang/crypto, moby/buildkit, podman-container-tools/buildah, t8y2/motty

AMD64 符号 `hashBlocksSSE4`，1404 条指令。上游文件 `blake2b/blake2b_amd64.s`、`third_party/golang.org/x/crypto/blake2b/blake2b_amd64.s`、`vendor/golang.org/x/crypto/blake2b/blake2b_amd64.s`。
