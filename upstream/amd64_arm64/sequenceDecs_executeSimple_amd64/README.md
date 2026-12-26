# `sequenceDecs_executeSimple_amd64`

[第二轮首页](../../README.md) · [完整索引](../../index.csv) · [另一分类中的同名目录](../../amd64/sequenceDecs_executeSimple_amd64/README.md)

分类 `amd64_arm64`，共 3 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_buildkit_and_2_more`](linux_buildkit_and_2_more/) | `zstd` | [sequenceDecs_executeSimple_amd64.s](linux_buildkit_and_2_more/sequenceDecs_executeSimple_amd64.s) | [sequenceDecs_executeSimple_arm64.s](linux_buildkit_and_2_more/sequenceDecs_executeSimple_arm64.s) | 未标注 | 否 | 仅源码 |
| [`linux_compress_and_2_more`](linux_compress_and_2_more/) | `zstd` | [sequenceDecs_executeSimple_amd64.s](linux_compress_and_2_more/sequenceDecs_executeSimple_amd64.s) | [sequenceDecs_executeSimple_arm64.s](linux_compress_and_2_more/sequenceDecs_executeSimple_arm64.s) | 未标注 | 否 | 仅源码 |
| [`linux_psiphon_tunnel_core`](linux_psiphon_tunnel_core/) | `zstd` | [sequenceDecs_executeSimple_amd64.s](linux_psiphon_tunnel_core/sequenceDecs_executeSimple_amd64.s) | [sequenceDecs_executeSimple_arm64.s](linux_psiphon_tunnel_core/sequenceDecs_executeSimple_arm64.s) | 未标注 | 否 | 仅源码 |

## `linux_buildkit_and_2_more` · `sequenceDecs_executeSimple_amd64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_executeSimple_amd64/v_077162490542634e/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_executeSimple_amd64/v_077162490542634e/meta.json)

原始签名 `func(*executeAsmContext)(bool)`，归档平台 `linux`。后续建议为优先静态评估。

moby/buildkit, neuvector/neuvector, u-root/u-root

AMD64 符号 `sequenceDecs_executeSimple_amd64`，188 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_executeSimple_arm64`，213 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_arm64.s`。

## `linux_compress_and_2_more` · `sequenceDecs_executeSimple_amd64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_executeSimple_amd64/v_76b5e7f0cd4e9d7e/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_executeSimple_amd64/v_76b5e7f0cd4e9d7e/meta.json)

原始签名 `func(*executeAsmContext)(bool)`，归档平台 `linux`。后续建议为优先静态评估。

klauspost/compress, podman-container-tools/buildah, skycoin/skycoin

AMD64 符号 `sequenceDecs_executeSimple_amd64`，399 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_amd64.s`、`zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_executeSimple_arm64`，373 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_arm64.s`、`zstd/seqdec_arm64.s`。

## `linux_psiphon_tunnel_core` · `sequenceDecs_executeSimple_amd64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_executeSimple_amd64/v_d74037b0fc1bb8be/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_executeSimple_amd64/v_d74037b0fc1bb8be/meta.json)

原始签名 `func(*executeAsmContext)(bool)`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core

AMD64 符号 `sequenceDecs_executeSimple_amd64`，395 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_executeSimple_arm64`，420 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_arm64.s`。
