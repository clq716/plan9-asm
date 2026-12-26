# `sequenceDecs_decodeSync_safe`

[第二轮首页](../../README.md) · [完整索引](../../index.csv) · [另一分类中的同名目录](../../amd64/sequenceDecs_decodeSync_safe/README.md)

分类 `amd64_arm64`，共 8 个实现，0 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_buildkit_and_2_more`](linux_buildkit_and_2_more/) | `zstd` | [sequenceDecs_decodeSync_safe_amd64.s](linux_buildkit_and_2_more/sequenceDecs_decodeSync_safe_amd64.s) | [sequenceDecs_decodeSync_safe_arm64.s](linux_buildkit_and_2_more/sequenceDecs_decodeSync_safe_arm64.s) | AMD64 | 否 | 仅源码 |
| [`linux_psiphon_tunnel_core`](linux_psiphon_tunnel_core/) | `zstd` | [sequenceDecs_decodeSync_safe_amd64.s](linux_buildah_and_skycoin/body/sequenceDecs_decodeSync_safe_amd64.s) · [入口](linux_psiphon_tunnel_core/sequenceDecs_decodeSync_safe_amd64.s) | [sequenceDecs_decodeSync_safe_arm64.s](linux_psiphon_tunnel_core/sequenceDecs_decodeSync_safe_arm64.s) | AMD64 | 否 | 仅源码 |
| [`linux_buildah_and_skycoin`](linux_buildah_and_skycoin/) | `zstd` | [sequenceDecs_decodeSync_safe_amd64.s](linux_buildah_and_skycoin/body/sequenceDecs_decodeSync_safe_amd64.s) · [入口](linux_buildah_and_skycoin/sequenceDecs_decodeSync_safe_amd64.s) | [sequenceDecs_decodeSync_safe_arm64.s](linux_buildah_and_skycoin/sequenceDecs_decodeSync_safe_arm64.s) | AMD64 | 否 | 仅源码 |
| [`linux_compress`](linux_compress/) | `zstd` | [sequenceDecs_decodeSync_safe_amd64.s](linux_compress/sequenceDecs_decodeSync_safe_amd64.s) | [sequenceDecs_decodeSync_safe_arm64.s](linux_compress/sequenceDecs_decodeSync_safe_arm64.s) | AMD64 | 否 | 仅源码 |
| [`linux_compress`](linux_compress/) | `zstd` | [sequenceDecs_decodeSync_safe_bmi2_amd64.s](linux_compress/sequenceDecs_decodeSync_safe_bmi2_amd64.s) | [sequenceDecs_decodeSync_safe_arm64.s](linux_compress/sequenceDecs_decodeSync_safe_arm64.s) | BMI2 | 否 | 仅源码 |
| [`linux_buildkit_and_2_more`](linux_buildkit_and_2_more/) | `zstd` | [sequenceDecs_decodeSync_safe_bmi2_amd64.s](linux_buildkit_and_2_more/sequenceDecs_decodeSync_safe_bmi2_amd64.s) | [sequenceDecs_decodeSync_safe_arm64.s](linux_buildkit_and_2_more/sequenceDecs_decodeSync_safe_arm64.s) | BMI2 | 否 | 仅源码 |
| [`linux_psiphon_tunnel_core`](linux_psiphon_tunnel_core/) | `zstd` | [sequenceDecs_decodeSync_safe_bmi2_amd64.s](linux_buildah_and_skycoin/body/sequenceDecs_decodeSync_safe_bmi2_amd64.s) · [入口](linux_psiphon_tunnel_core/sequenceDecs_decodeSync_safe_bmi2_amd64.s) | [sequenceDecs_decodeSync_safe_arm64.s](linux_psiphon_tunnel_core/sequenceDecs_decodeSync_safe_arm64.s) | BMI2 | 否 | 仅源码 |
| [`linux_buildah_and_skycoin`](linux_buildah_and_skycoin/) | `zstd` | [sequenceDecs_decodeSync_safe_bmi2_amd64.s](linux_buildah_and_skycoin/body/sequenceDecs_decodeSync_safe_bmi2_amd64.s) · [入口](linux_buildah_and_skycoin/sequenceDecs_decodeSync_safe_bmi2_amd64.s) | [sequenceDecs_decodeSync_safe_arm64.s](linux_buildah_and_skycoin/sequenceDecs_decodeSync_safe_arm64.s) | BMI2 | 否 | 仅源码 |

表中正文可由多个版本共用。“入口”链接指向保留本版本构建条件的汇编文件。头文件按各自入口所在目录查找。

## `linux_buildkit_and_2_more` · `sequenceDecs_decodeSync_safe_amd64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_decodeSync_safe_amd64/v_0d4f2c6f3317980c/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_decodeSync_safe_amd64/v_0d4f2c6f3317980c/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeSyncAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

moby/buildkit, neuvector/neuvector, u-root/u-root

AMD64 符号 `sequenceDecs_decodeSync_safe_amd64`，476 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_decodeSync_safe_arm64`，522 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_arm64.s`。

projects/moby/buildkit/src/vendor/github.com/klauspost/compress/zstd/seqdec_amd64.go:73,75,80，decodeSyncAsm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。seqdec_arm64.go:45 两者均对应 sequenceDecs_decodeSync_safe_arm64。

## `linux_psiphon_tunnel_core` · `sequenceDecs_decodeSync_safe_amd64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_decodeSync_safe_amd64/v_2d57731b3a446d8a/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_decodeSync_safe_amd64/v_2d57731b3a446d8a/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeSyncAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core

AMD64 符号 `sequenceDecs_decodeSync_safe_amd64`，488 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_decodeSync_safe_arm64`，534 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_arm64.s`。

projects/Psiphon-Labs/psiphon-tunnel-core/src/vendor/github.com/klauspost/compress/zstd/seqdec_amd64.go:83,85,90，decodeSyncAsm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。seqdec_arm64.go:56 两者均对应 sequenceDecs_decodeSync_safe_arm64。

## `linux_buildah_and_skycoin` · `sequenceDecs_decodeSync_safe_amd64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_decodeSync_safe_amd64/v_4de1f1cbb95307bb/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_decodeSync_safe_amd64/v_4de1f1cbb95307bb/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeSyncAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

podman-container-tools/buildah, skycoin/skycoin

AMD64 符号 `sequenceDecs_decodeSync_safe_amd64`，488 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_decodeSync_safe_arm64`，503 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_arm64.s`。

projects/podman-container-tools/buildah/src/vendor/github.com/klauspost/compress/zstd/seqdec_amd64.go:83,85,90，decodeSyncAsm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。seqdec_arm64.go:56 两者均对应 sequenceDecs_decodeSync_safe_arm64。

## `linux_compress` · `sequenceDecs_decodeSync_safe_amd64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_decodeSync_safe_amd64/v_f35fcda6e516bf7d/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_decodeSync_safe_amd64/v_f35fcda6e516bf7d/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeSyncAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

klauspost/compress

AMD64 符号 `sequenceDecs_decodeSync_safe_amd64`，486 条指令。上游文件 `zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_decodeSync_safe_arm64`，501 条指令。上游文件 `zstd/seqdec_arm64.s`。

projects/klauspost/compress/src/zstd/seqdec_amd64.go:93,95,103，decodeSyncAsm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。seqdec_arm64.go:61 两者均对应 sequenceDecs_decodeSync_safe_arm64。

## `linux_compress` · `sequenceDecs_decodeSync_safe_bmi2`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_decodeSync_safe_bmi2/v_223b1ea54b34aa9a/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_decodeSync_safe_bmi2/v_223b1ea54b34aa9a/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeSyncAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

klauspost/compress

AMD64 符号 `sequenceDecs_decodeSync_safe_bmi2`，468 条指令。上游文件 `zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_decodeSync_safe_arm64`，501 条指令。上游文件 `zstd/seqdec_arm64.s`。

projects/klauspost/compress/src/zstd/seqdec_amd64.go:93,95,103，decodeSyncAsm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。seqdec_arm64.go:61 两者均对应 sequenceDecs_decodeSync_safe_arm64。

## `linux_buildkit_and_2_more` · `sequenceDecs_decodeSync_safe_bmi2`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_decodeSync_safe_bmi2/v_31a37a92314fe633/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_decodeSync_safe_bmi2/v_31a37a92314fe633/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeSyncAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

moby/buildkit, neuvector/neuvector, u-root/u-root

AMD64 符号 `sequenceDecs_decodeSync_safe_bmi2`，458 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_decodeSync_safe_arm64`，522 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_arm64.s`。

projects/moby/buildkit/src/vendor/github.com/klauspost/compress/zstd/seqdec_amd64.go:73,75,80，decodeSyncAsm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。seqdec_arm64.go:45 两者均对应 sequenceDecs_decodeSync_safe_arm64。

## `linux_psiphon_tunnel_core` · `sequenceDecs_decodeSync_safe_bmi2`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_decodeSync_safe_bmi2/v_c4655a6a3876cc78/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_decodeSync_safe_bmi2/v_c4655a6a3876cc78/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeSyncAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core

AMD64 符号 `sequenceDecs_decodeSync_safe_bmi2`，470 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_decodeSync_safe_arm64`，534 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_arm64.s`。

projects/Psiphon-Labs/psiphon-tunnel-core/src/vendor/github.com/klauspost/compress/zstd/seqdec_amd64.go:83,85,90，decodeSyncAsm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。seqdec_arm64.go:56 两者均对应 sequenceDecs_decodeSync_safe_arm64。

## `linux_buildah_and_skycoin` · `sequenceDecs_decodeSync_safe_bmi2`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_decodeSync_safe_bmi2/v_da000eac9686d97c/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_decodeSync_safe_bmi2/v_da000eac9686d97c/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeSyncAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

podman-container-tools/buildah, skycoin/skycoin

AMD64 符号 `sequenceDecs_decodeSync_safe_bmi2`，470 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_decodeSync_safe_arm64`，503 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_arm64.s`。

projects/podman-container-tools/buildah/src/vendor/github.com/klauspost/compress/zstd/seqdec_amd64.go:83,85,90，decodeSyncAsm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。seqdec_arm64.go:56 两者均对应 sequenceDecs_decodeSync_safe_arm64。
