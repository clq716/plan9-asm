# `sequenceDecs_executeSimple_safe_amd64`

[第二轮首页](../../README.md) · [完整索引](../../index.csv) · [另一分类中的同名目录](../../amd64/sequenceDecs_executeSimple_safe_amd64/README.md)

分类 `amd64_arm64`，共 3 个实现，0 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_psiphon_tunnel_core`](linux_psiphon_tunnel_core/) | `zstd` | [sequenceDecs_executeSimple_safe_amd64.s](linux_compress_and_2_more/body/sequenceDecs_executeSimple_safe_amd64.s) · [入口](linux_psiphon_tunnel_core/sequenceDecs_executeSimple_safe_amd64.s) | [sequenceDecs_executeSimple_safe_arm64.s](linux_psiphon_tunnel_core/sequenceDecs_executeSimple_safe_arm64.s) | 未标注 | 否 | 仅源码 |
| [`linux_buildkit_and_2_more`](linux_buildkit_and_2_more/) | `zstd` | [sequenceDecs_executeSimple_safe_amd64.s](linux_buildkit_and_2_more/sequenceDecs_executeSimple_safe_amd64.s) | [sequenceDecs_executeSimple_safe_arm64.s](linux_buildkit_and_2_more/sequenceDecs_executeSimple_safe_arm64.s) | 未标注 | 否 | 仅源码 |
| [`linux_compress_and_2_more`](linux_compress_and_2_more/) | `zstd` | [sequenceDecs_executeSimple_safe_amd64.s](linux_compress_and_2_more/body/sequenceDecs_executeSimple_safe_amd64.s) · [入口](linux_compress_and_2_more/sequenceDecs_executeSimple_safe_amd64.s) | [sequenceDecs_executeSimple_safe_arm64.s](linux_compress_and_2_more/sequenceDecs_executeSimple_safe_arm64.s) | 未标注 | 否 | 仅源码 |

表中正文可由多个版本共用。“入口”链接指向保留本版本构建条件的汇编文件。头文件按各自入口所在目录查找。

## `linux_psiphon_tunnel_core` · `sequenceDecs_executeSimple_safe_amd64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_executeSimple_safe_amd64/v_516a454c0f7c1a4c/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_executeSimple_safe_amd64/v_516a454c0f7c1a4c/meta.json)

原始签名 `func(*executeAsmContext)(bool)`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core

AMD64 符号 `sequenceDecs_executeSimple_safe_amd64`，463 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_executeSimple_safe_arm64`，508 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_arm64.s`。

## `linux_buildkit_and_2_more` · `sequenceDecs_executeSimple_safe_amd64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_executeSimple_safe_amd64/v_d5b7acb2abc6a4c8/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_executeSimple_safe_amd64/v_d5b7acb2abc6a4c8/meta.json)

原始签名 `func(*executeAsmContext)(bool)`，归档平台 `linux`。后续建议为优先静态评估。

moby/buildkit, neuvector/neuvector, u-root/u-root

AMD64 符号 `sequenceDecs_executeSimple_safe_amd64`，256 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_executeSimple_safe_arm64`，301 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_arm64.s`。

## `linux_compress_and_2_more` · `sequenceDecs_executeSimple_safe_amd64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_executeSimple_safe_amd64/v_df8420a5ce5184d3/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_executeSimple_safe_amd64/v_df8420a5ce5184d3/meta.json)

原始签名 `func(*executeAsmContext)(bool)`，归档平台 `linux`。后续建议为优先静态评估。

klauspost/compress, podman-container-tools/buildah, skycoin/skycoin

AMD64 符号 `sequenceDecs_executeSimple_safe_amd64`，463 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_amd64.s`、`zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_executeSimple_safe_arm64`，461 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_arm64.s`、`zstd/seqdec_arm64.s`。
