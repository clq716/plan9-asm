# `sequenceDecs_decode`

[第二轮首页](../../README.md) · [完整索引](../../index.csv) · [另一分类中的同名目录](../../amd64/sequenceDecs_decode/README.md)

分类 `amd64_arm64`，共 8 个实现，0 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_buildkit_and_2_more`](linux_buildkit_and_2_more/) | `zstd` | [sequenceDecs_decode_amd64.s](linux_buildkit_and_2_more/sequenceDecs_decode_amd64.s) | [sequenceDecs_decode_arm64.s](linux_buildkit_and_2_more/sequenceDecs_decode_arm64.s) | AMD64 | 否 | 仅源码 |
| [`linux_compress`](linux_compress/) | `zstd` | [sequenceDecs_decode_amd64.s](linux_compress/sequenceDecs_decode_amd64.s) | [sequenceDecs_decode_arm64.s](linux_compress/sequenceDecs_decode_arm64.s) | AMD64 | 否 | 仅源码 |
| [`linux_psiphon_tunnel_core`](linux_psiphon_tunnel_core/) | `zstd` | [sequenceDecs_decode_amd64.s](linux_buildah_and_skycoin/body/sequenceDecs_decode_amd64.s) · [入口](linux_psiphon_tunnel_core/sequenceDecs_decode_amd64.s) | [sequenceDecs_decode_arm64.s](linux_psiphon_tunnel_core/sequenceDecs_decode_arm64.s) | AMD64 | 否 | 仅源码 |
| [`linux_buildah_and_skycoin`](linux_buildah_and_skycoin/) | `zstd` | [sequenceDecs_decode_amd64.s](linux_buildah_and_skycoin/body/sequenceDecs_decode_amd64.s) · [入口](linux_buildah_and_skycoin/sequenceDecs_decode_amd64.s) | [sequenceDecs_decode_arm64.s](linux_buildah_and_skycoin/sequenceDecs_decode_arm64.s) | AMD64 | 否 | 仅源码 |
| [`linux_buildah_and_skycoin`](linux_buildah_and_skycoin/) | `zstd` | [sequenceDecs_decode_bmi2_amd64.s](linux_buildah_and_skycoin/body/sequenceDecs_decode_bmi2_amd64.s) · [入口](linux_buildah_and_skycoin/sequenceDecs_decode_bmi2_amd64.s) | [sequenceDecs_decode_arm64.s](linux_buildah_and_skycoin/sequenceDecs_decode_arm64.s) | BMI2 | 否 | 仅源码 |
| [`linux_buildkit_and_2_more`](linux_buildkit_and_2_more/) | `zstd` | [sequenceDecs_decode_bmi2_amd64.s](linux_buildkit_and_2_more/sequenceDecs_decode_bmi2_amd64.s) | [sequenceDecs_decode_arm64.s](linux_buildkit_and_2_more/sequenceDecs_decode_arm64.s) | BMI2 | 否 | 仅源码 |
| [`linux_compress`](linux_compress/) | `zstd` | [sequenceDecs_decode_bmi2_amd64.s](linux_compress/sequenceDecs_decode_bmi2_amd64.s) | [sequenceDecs_decode_arm64.s](linux_compress/sequenceDecs_decode_arm64.s) | BMI2 | 否 | 仅源码 |
| [`linux_psiphon_tunnel_core`](linux_psiphon_tunnel_core/) | `zstd` | [sequenceDecs_decode_bmi2_amd64.s](linux_buildah_and_skycoin/body/sequenceDecs_decode_bmi2_amd64.s) · [入口](linux_psiphon_tunnel_core/sequenceDecs_decode_bmi2_amd64.s) | [sequenceDecs_decode_arm64.s](linux_psiphon_tunnel_core/sequenceDecs_decode_arm64.s) | BMI2 | 否 | 仅源码 |

表中正文可由多个版本共用。“入口”链接指向保留本版本构建条件的汇编文件。头文件按各自入口所在目录查找。

## `linux_buildkit_and_2_more` · `sequenceDecs_decode_amd64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_decode_amd64/v_61e0379b3106e6d8/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_decode_amd64/v_61e0379b3106e6d8/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

moby/buildkit, neuvector/neuvector, u-root/u-root

AMD64 符号 `sequenceDecs_decode_amd64`，242 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_decode_arm64`，237 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_arm64.s`。

projects/moby/buildkit/src/vendor/github.com/klauspost/compress/zstd/seqdec_amd64.go:37,41,46，decodeAsm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。seqdec_arm64.go:27 两者均对应 sequenceDecs_decode_arm64。

## `linux_compress` · `sequenceDecs_decode_amd64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_decode_amd64/v_78121d29a4cd16f7/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_decode_amd64/v_78121d29a4cd16f7/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

klauspost/compress

AMD64 符号 `sequenceDecs_decode_amd64`，240 条指令。上游文件 `zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_decode_arm64`，217 条指令。上游文件 `zstd/seqdec_arm64.s`。

projects/klauspost/compress/src/zstd/seqdec_amd64.go:47,51,56，decodeAsm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。seqdec_arm64.go:38 两者均对应 sequenceDecs_decode_arm64。

## `linux_psiphon_tunnel_core` · `sequenceDecs_decode_amd64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_decode_amd64/v_c2da9f2a8b201d28/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_decode_amd64/v_c2da9f2a8b201d28/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core

AMD64 符号 `sequenceDecs_decode_amd64`，243 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_decode_arm64`，238 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_arm64.s`。

projects/Psiphon-Labs/psiphon-tunnel-core/src/vendor/github.com/klauspost/compress/zstd/seqdec_amd64.go:47,51,56，decodeAsm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。seqdec_arm64.go:38 两者均对应 sequenceDecs_decode_arm64。

## `linux_buildah_and_skycoin` · `sequenceDecs_decode_amd64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_decode_amd64/v_e2c58a88c193e307/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_decode_amd64/v_e2c58a88c193e307/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

podman-container-tools/buildah, skycoin/skycoin

AMD64 符号 `sequenceDecs_decode_amd64`，243 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_decode_arm64`，220 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_arm64.s`。

projects/podman-container-tools/buildah/src/vendor/github.com/klauspost/compress/zstd/seqdec_amd64.go:47,51,56，decodeAsm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。seqdec_arm64.go:38 两者均对应 sequenceDecs_decode_arm64。

## `linux_buildah_and_skycoin` · `sequenceDecs_decode_bmi2`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_decode_bmi2/v_576e4fa0d9a1b78f/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_decode_bmi2/v_576e4fa0d9a1b78f/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

podman-container-tools/buildah, skycoin/skycoin

AMD64 符号 `sequenceDecs_decode_bmi2`，225 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_decode_arm64`，220 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_arm64.s`。

projects/podman-container-tools/buildah/src/vendor/github.com/klauspost/compress/zstd/seqdec_amd64.go:47,51,56，decodeAsm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。seqdec_arm64.go:38 两者均对应 sequenceDecs_decode_arm64。

## `linux_buildkit_and_2_more` · `sequenceDecs_decode_bmi2`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_decode_bmi2/v_6d114367b265afa5/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_decode_bmi2/v_6d114367b265afa5/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

moby/buildkit, neuvector/neuvector, u-root/u-root

AMD64 符号 `sequenceDecs_decode_bmi2`，224 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_decode_arm64`，237 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_arm64.s`。

projects/moby/buildkit/src/vendor/github.com/klauspost/compress/zstd/seqdec_amd64.go:37,41,46，decodeAsm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。seqdec_arm64.go:27 两者均对应 sequenceDecs_decode_arm64。

## `linux_compress` · `sequenceDecs_decode_bmi2`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_decode_bmi2/v_a04354a25c64a884/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_decode_bmi2/v_a04354a25c64a884/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

klauspost/compress

AMD64 符号 `sequenceDecs_decode_bmi2`，222 条指令。上游文件 `zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_decode_arm64`，217 条指令。上游文件 `zstd/seqdec_arm64.s`。

projects/klauspost/compress/src/zstd/seqdec_amd64.go:47,51,56，decodeAsm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。seqdec_arm64.go:38 两者均对应 sequenceDecs_decode_arm64。

## `linux_psiphon_tunnel_core` · `sequenceDecs_decode_bmi2`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_decode_bmi2/v_a74b6872dd344b2f/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_decode_bmi2/v_a74b6872dd344b2f/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core

AMD64 符号 `sequenceDecs_decode_bmi2`，225 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_decode_arm64`，238 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_arm64.s`。

projects/Psiphon-Labs/psiphon-tunnel-core/src/vendor/github.com/klauspost/compress/zstd/seqdec_amd64.go:47,51,56，decodeAsm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。seqdec_arm64.go:38 两者均对应 sequenceDecs_decode_arm64。
