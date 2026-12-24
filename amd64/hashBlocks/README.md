# `hashBlocks`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 9 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_crypto_and_2_more`](linux_crypto_and_2_more/) | `blake2s` | [hashBlocksSSE2_amd64.s](linux_crypto_and_2_more/hashBlocksSSE2_amd64.s) | 无 | SSE2 | 否 | 仅源码 |
| [`linux_cloudflare_go`](linux_cloudflare_go/) | `blake2s` | [hashBlocksSSE2_amd64.s](linux_cloudflare_go/hashBlocksSSE2_amd64.s) | 无 | SSE2 | 否 | 仅源码 |
| [`linux_bytom_and_2_more`](linux_bytom_and_2_more/) | `blake2s` | [hashBlocksSSE2_amd64.s](linux_bytom_and_2_more/hashBlocksSSE2_amd64.s) | 无 | SSE2 | 否 | 仅源码 |
| [`linux_cloudflare_go`](linux_cloudflare_go/) | `blake2s` | [hashBlocksSSE4_amd64.s](linux_cloudflare_go/hashBlocksSSE4_amd64.s) | 无 | SSE4 | 否 | 仅源码 |
| [`linux_crypto_and_2_more`](linux_crypto_and_2_more/) | `blake2s` | [hashBlocksSSE4_amd64.s](linux_crypto_and_2_more/hashBlocksSSE4_amd64.s) | 无 | SSE4 | 否 | 仅源码 |
| [`linux_bytom_and_2_more`](linux_bytom_and_2_more/) | `blake2s` | [hashBlocksSSE4_amd64.s](linux_bytom_and_2_more/hashBlocksSSE4_amd64.s) | 无 | SSE4 | 否 | 仅源码 |
| [`linux_cloudflare_go`](linux_cloudflare_go/) | `blake2s` | [hashBlocksSSSE3_amd64.s](linux_cloudflare_go/hashBlocksSSSE3_amd64.s) | 无 | SSSE3 | 否 | 仅源码 |
| [`linux_bytom_and_2_more`](linux_bytom_and_2_more/) | `blake2s` | [hashBlocksSSSE3_amd64.s](linux_bytom_and_2_more/hashBlocksSSSE3_amd64.s) | 无 | SSSE3 | 否 | 仅源码 |
| [`linux_crypto_and_2_more`](linux_crypto_and_2_more/) | `blake2s` | [hashBlocksSSSE3_amd64.s](linux_crypto_and_2_more/hashBlocksSSSE3_amd64.s) | 无 | SSSE3 | 否 | 仅源码 |

## `linux_crypto_and_2_more` · `hashBlocksSSE2`

[第一轮切片、配置及关联测试](../../archive/amd64/hashBlocksSSE2/v_0b835bcea9a713fd/) · [来源元数据](../../archive/amd64/hashBlocksSSE2/v_0b835bcea9a713fd/meta.json)

原始签名 `func(*[8]uint32,*[2]uint32,uint32,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core, golang/crypto, podman-container-tools/buildah

AMD64 符号 `hashBlocksSSE2`，794 条指令。上游文件 `blake2s/blake2s_amd64.s`、`vendor/golang.org/x/crypto/blake2s/blake2s_amd64.s`。

projects/Psiphon-Labs/psiphon-tunnel-core/src/vendor/golang.org/x/crypto/blake2s/blake2s_amd64.go:18，同一来源包、同一组 Go 声明和相同签名，按指令集版本并列展示。

## `linux_cloudflare_go` · `hashBlocksSSE2`

[第一轮切片、配置及关联测试](../../archive/amd64/hashBlocksSSE2/v_bc616395542ebb0a/) · [来源元数据](../../archive/amd64/hashBlocksSSE2/v_bc616395542ebb0a/meta.json)

原始签名 `func(*[8]uint32,*[2]uint32,uint32,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

cloudflare/go

AMD64 符号 `hashBlocksSSE2`，794 条指令。上游文件 `src/vendor/golang.org/x/crypto/blake2s/blake2s_amd64.s`。

projects/cloudflare/go/src/src/vendor/golang.org/x/crypto/blake2s/blake2s_amd64.go:18，同一来源包、同一组 Go 声明和相同签名，按指令集版本并列展示。

## `linux_bytom_and_2_more` · `hashBlocksSSE2`

[第一轮切片、配置及关联测试](../../archive/amd64/hashBlocksSSE2/v_efdd0d9ec30069c0/) · [来源元数据](../../archive/amd64/hashBlocksSSE2/v_efdd0d9ec30069c0/meta.json)

原始签名 `func(*[8]uint32,*[2]uint32,uint32,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

BytomDAO/bytom, Golangltd/codeclass, eolinker/goku_lite

AMD64 符号 `hashBlocksSSE2`，799 条指令。上游文件 `interface{}/src/golang.org/x/crypto/blake2s/blake2s_amd64.s`、`lib/golang.org/x/crypto/blake2s/blake2s_amd64.s`、`pkg/mod/golang.org/x/crypto@v0.0.0-20200221231518-2aa609cf4a9d/blake2s/blake2s_amd64.s`。

projects/BytomDAO/bytom/src/lib/golang.org/x/crypto/blake2s/blake2s_amd64.go:22，同一来源包、同一组 Go 声明和相同签名，按指令集版本并列展示。

## `linux_cloudflare_go` · `hashBlocksSSE4`

[第一轮切片、配置及关联测试](../../archive/amd64/hashBlocksSSE4/v_3ac503726d98d080/) · [来源元数据](../../archive/amd64/hashBlocksSSE4/v_3ac503726d98d080/meta.json)

原始签名 `func(*[8]uint32,*[2]uint32,uint32,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

cloudflare/go

AMD64 符号 `hashBlocksSSE4`，658 条指令。上游文件 `src/vendor/golang.org/x/crypto/blake2s/blake2s_amd64.s`。

projects/cloudflare/go/src/src/vendor/golang.org/x/crypto/blake2s/blake2s_amd64.go:24，同一来源包、同一组 Go 声明和相同签名，按指令集版本并列展示。

## `linux_crypto_and_2_more` · `hashBlocksSSE4`

[第一轮切片、配置及关联测试](../../archive/amd64/hashBlocksSSE4/v_69be439fa0c931aa/) · [来源元数据](../../archive/amd64/hashBlocksSSE4/v_69be439fa0c931aa/meta.json)

原始签名 `func(*[8]uint32,*[2]uint32,uint32,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core, golang/crypto, podman-container-tools/buildah

AMD64 符号 `hashBlocksSSE4`，658 条指令。上游文件 `blake2s/blake2s_amd64.s`、`vendor/golang.org/x/crypto/blake2s/blake2s_amd64.s`。

projects/Psiphon-Labs/psiphon-tunnel-core/src/vendor/golang.org/x/crypto/blake2s/blake2s_amd64.go:24，同一来源包、同一组 Go 声明和相同签名，按指令集版本并列展示。

## `linux_bytom_and_2_more` · `hashBlocksSSE4`

[第一轮切片、配置及关联测试](../../archive/amd64/hashBlocksSSE4/v_b03cf6a93c17aa36/) · [来源元数据](../../archive/amd64/hashBlocksSSE4/v_b03cf6a93c17aa36/meta.json)

原始签名 `func(*[8]uint32,*[2]uint32,uint32,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

BytomDAO/bytom, Golangltd/codeclass, eolinker/goku_lite

AMD64 符号 `hashBlocksSSE4`，663 条指令。上游文件 `interface{}/src/golang.org/x/crypto/blake2s/blake2s_amd64.s`、`lib/golang.org/x/crypto/blake2s/blake2s_amd64.s`、`pkg/mod/golang.org/x/crypto@v0.0.0-20200221231518-2aa609cf4a9d/blake2s/blake2s_amd64.s`。

projects/BytomDAO/bytom/src/lib/golang.org/x/crypto/blake2s/blake2s_amd64.go:28，同一来源包、同一组 Go 声明和相同签名，按指令集版本并列展示。

## `linux_cloudflare_go` · `hashBlocksSSSE3`

[第一轮切片、配置及关联测试](../../archive/amd64/hashBlocksSSSE3/v_0de03e7bddb7ecbc/) · [来源元数据](../../archive/amd64/hashBlocksSSSE3/v_0de03e7bddb7ecbc/meta.json)

原始签名 `func(*[8]uint32,*[2]uint32,uint32,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

cloudflare/go

AMD64 符号 `hashBlocksSSSE3`，674 条指令。上游文件 `src/vendor/golang.org/x/crypto/blake2s/blake2s_amd64.s`。

projects/cloudflare/go/src/src/vendor/golang.org/x/crypto/blake2s/blake2s_amd64.go:21，同一来源包、同一组 Go 声明和相同签名，按指令集版本并列展示。

## `linux_bytom_and_2_more` · `hashBlocksSSSE3`

[第一轮切片、配置及关联测试](../../archive/amd64/hashBlocksSSSE3/v_1e01067ea93a27c1/) · [来源元数据](../../archive/amd64/hashBlocksSSSE3/v_1e01067ea93a27c1/meta.json)

原始签名 `func(*[8]uint32,*[2]uint32,uint32,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

BytomDAO/bytom, Golangltd/codeclass, eolinker/goku_lite

AMD64 符号 `hashBlocksSSSE3`，679 条指令。上游文件 `interface{}/src/golang.org/x/crypto/blake2s/blake2s_amd64.s`、`lib/golang.org/x/crypto/blake2s/blake2s_amd64.s`、`pkg/mod/golang.org/x/crypto@v0.0.0-20200221231518-2aa609cf4a9d/blake2s/blake2s_amd64.s`。

projects/BytomDAO/bytom/src/lib/golang.org/x/crypto/blake2s/blake2s_amd64.go:25，同一来源包、同一组 Go 声明和相同签名，按指令集版本并列展示。

## `linux_crypto_and_2_more` · `hashBlocksSSSE3`

[第一轮切片、配置及关联测试](../../archive/amd64/hashBlocksSSSE3/v_7e4fc33c8694b486/) · [来源元数据](../../archive/amd64/hashBlocksSSSE3/v_7e4fc33c8694b486/meta.json)

原始签名 `func(*[8]uint32,*[2]uint32,uint32,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core, golang/crypto, podman-container-tools/buildah

AMD64 符号 `hashBlocksSSSE3`，674 条指令。上游文件 `blake2s/blake2s_amd64.s`、`vendor/golang.org/x/crypto/blake2s/blake2s_amd64.s`。

projects/Psiphon-Labs/psiphon-tunnel-core/src/vendor/golang.org/x/crypto/blake2s/blake2s_amd64.go:21，同一来源包、同一组 Go 声明和相同签名，按指令集版本并列展示。
