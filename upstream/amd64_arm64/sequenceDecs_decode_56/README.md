# `sequenceDecs_decode_56`

[第二轮首页](../../README.md) · [完整索引](../../index.csv) · [另一分类中的同名目录](../../amd64/sequenceDecs_decode_56/README.md)

分类 `amd64_arm64`，共 8 个实现，0 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_psiphon_tunnel_core`](linux_psiphon_tunnel_core/) | `zstd` | [sequenceDecs_decode_56_amd64.s](linux_buildah_and_skycoin/body/sequenceDecs_decode_56_amd64.s) · [入口](linux_psiphon_tunnel_core/sequenceDecs_decode_56_amd64.s) | [sequenceDecs_decode_56_arm64.s](linux_psiphon_tunnel_core/sequenceDecs_decode_56_arm64.s) | AMD64 | 否 | 仅源码 |
| [`linux_buildah_and_skycoin`](linux_buildah_and_skycoin/) | `zstd` | [sequenceDecs_decode_56_amd64.s](linux_buildah_and_skycoin/body/sequenceDecs_decode_56_amd64.s) · [入口](linux_buildah_and_skycoin/sequenceDecs_decode_56_amd64.s) | [sequenceDecs_decode_56_arm64.s](linux_buildah_and_skycoin/sequenceDecs_decode_56_arm64.s) | AMD64 | 否 | 仅源码 |
| [`linux_compress`](linux_compress/) | `zstd` | [sequenceDecs_decode_56_amd64.s](linux_compress/sequenceDecs_decode_56_amd64.s) | [sequenceDecs_decode_56_arm64.s](linux_compress/sequenceDecs_decode_56_arm64.s) | AMD64 | 否 | 仅源码 |
| [`linux_buildkit_and_2_more`](linux_buildkit_and_2_more/) | `zstd` | [sequenceDecs_decode_56_amd64.s](linux_buildkit_and_2_more/sequenceDecs_decode_56_amd64.s) | [sequenceDecs_decode_56_arm64.s](linux_buildkit_and_2_more/sequenceDecs_decode_56_arm64.s) | AMD64 | 否 | 仅源码 |
| [`linux_buildah_and_skycoin`](linux_buildah_and_skycoin/) | `zstd` | [sequenceDecs_decode_56_bmi2_amd64.s](linux_buildah_and_skycoin/body/sequenceDecs_decode_56_bmi2_amd64.s) · [入口](linux_buildah_and_skycoin/sequenceDecs_decode_56_bmi2_amd64.s) | [sequenceDecs_decode_56_arm64.s](linux_buildah_and_skycoin/sequenceDecs_decode_56_arm64.s) | BMI2 | 否 | 仅源码 |
| [`linux_psiphon_tunnel_core`](linux_psiphon_tunnel_core/) | `zstd` | [sequenceDecs_decode_56_bmi2_amd64.s](linux_buildah_and_skycoin/body/sequenceDecs_decode_56_bmi2_amd64.s) · [入口](linux_psiphon_tunnel_core/sequenceDecs_decode_56_bmi2_amd64.s) | [sequenceDecs_decode_56_arm64.s](linux_psiphon_tunnel_core/sequenceDecs_decode_56_arm64.s) | BMI2 | 否 | 仅源码 |
| [`linux_compress`](linux_compress/) | `zstd` | [sequenceDecs_decode_56_bmi2_amd64.s](linux_compress/sequenceDecs_decode_56_bmi2_amd64.s) | [sequenceDecs_decode_56_arm64.s](linux_compress/sequenceDecs_decode_56_arm64.s) | BMI2 | 否 | 仅源码 |
| [`linux_buildkit_and_2_more`](linux_buildkit_and_2_more/) | `zstd` | [sequenceDecs_decode_56_bmi2_amd64.s](linux_buildkit_and_2_more/sequenceDecs_decode_56_bmi2_amd64.s) | [sequenceDecs_decode_56_arm64.s](linux_buildkit_and_2_more/sequenceDecs_decode_56_arm64.s) | BMI2 | 否 | 仅源码 |

表中正文可由多个版本共用。“入口”链接指向保留本版本构建条件的汇编文件。头文件按各自入口所在目录查找。

## `linux_psiphon_tunnel_core` · `sequenceDecs_decode_56_amd64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_decode_56_amd64/v_1b6d42bf27b790c0/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_decode_56_amd64/v_1b6d42bf27b790c0/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core

AMD64 符号 `sequenceDecs_decode_56_amd64`，221 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_decode_56_arm64`，217 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_arm64.s`。

projects/Psiphon-Labs/psiphon-tunnel-core/src/vendor/github.com/klauspost/compress/zstd/seqdec_amd64.go:47,49,54，decodeAsm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。seqdec_arm64.go:36 两者均对应 sequenceDecs_decode_56_arm64。

## `linux_buildah_and_skycoin` · `sequenceDecs_decode_56_amd64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_decode_56_amd64/v_31f6bc0d11c1e644/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_decode_56_amd64/v_31f6bc0d11c1e644/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

podman-container-tools/buildah, skycoin/skycoin

AMD64 符号 `sequenceDecs_decode_56_amd64`，221 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_decode_56_arm64`，199 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_arm64.s`。

projects/podman-container-tools/buildah/src/vendor/github.com/klauspost/compress/zstd/seqdec_amd64.go:47,49,54，decodeAsm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。seqdec_arm64.go:36 两者均对应 sequenceDecs_decode_56_arm64。

## `linux_compress` · `sequenceDecs_decode_56_amd64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_decode_56_amd64/v_b272ffd96f30877b/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_decode_56_amd64/v_b272ffd96f30877b/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

klauspost/compress

AMD64 符号 `sequenceDecs_decode_56_amd64`，218 条指令。上游文件 `zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_decode_56_arm64`，196 条指令。上游文件 `zstd/seqdec_arm64.s`。

projects/klauspost/compress/src/zstd/seqdec_amd64.go:47,49,54，decodeAsm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。seqdec_arm64.go:36 两者均对应 sequenceDecs_decode_56_arm64。

## `linux_buildkit_and_2_more` · `sequenceDecs_decode_56_amd64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_decode_56_amd64/v_ba0f8100e386ff89/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_decode_56_amd64/v_ba0f8100e386ff89/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

moby/buildkit, neuvector/neuvector, u-root/u-root

AMD64 符号 `sequenceDecs_decode_56_amd64`，220 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_decode_56_arm64`，216 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_arm64.s`。

projects/moby/buildkit/src/vendor/github.com/klauspost/compress/zstd/seqdec_amd64.go:37,39,44，decodeAsm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。seqdec_arm64.go:25 两者均对应 sequenceDecs_decode_56_arm64。

## `linux_buildah_and_skycoin` · `sequenceDecs_decode_56_bmi2`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_decode_56_bmi2/v_05e02543994bb8b2/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_decode_56_bmi2/v_05e02543994bb8b2/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

podman-container-tools/buildah, skycoin/skycoin

AMD64 符号 `sequenceDecs_decode_56_bmi2`，203 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_decode_56_arm64`，199 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_arm64.s`。

projects/podman-container-tools/buildah/src/vendor/github.com/klauspost/compress/zstd/seqdec_amd64.go:47,49,54，decodeAsm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。seqdec_arm64.go:36 两者均对应 sequenceDecs_decode_56_arm64。

## `linux_psiphon_tunnel_core` · `sequenceDecs_decode_56_bmi2`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_decode_56_bmi2/v_0e761a740403c226/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_decode_56_bmi2/v_0e761a740403c226/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core

AMD64 符号 `sequenceDecs_decode_56_bmi2`，203 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_decode_56_arm64`，217 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_arm64.s`。

projects/Psiphon-Labs/psiphon-tunnel-core/src/vendor/github.com/klauspost/compress/zstd/seqdec_amd64.go:47,49,54，decodeAsm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。seqdec_arm64.go:36 两者均对应 sequenceDecs_decode_56_arm64。

## `linux_compress` · `sequenceDecs_decode_56_bmi2`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_decode_56_bmi2/v_b46633fa4a29f3ac/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_decode_56_bmi2/v_b46633fa4a29f3ac/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

klauspost/compress

AMD64 符号 `sequenceDecs_decode_56_bmi2`，200 条指令。上游文件 `zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_decode_56_arm64`，196 条指令。上游文件 `zstd/seqdec_arm64.s`。

projects/klauspost/compress/src/zstd/seqdec_amd64.go:47,49,54，decodeAsm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。seqdec_arm64.go:36 两者均对应 sequenceDecs_decode_56_arm64。

## `linux_buildkit_and_2_more` · `sequenceDecs_decode_56_bmi2`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_decode_56_bmi2/v_f04e1cf1db08f545/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_decode_56_bmi2/v_f04e1cf1db08f545/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

moby/buildkit, neuvector/neuvector, u-root/u-root

AMD64 符号 `sequenceDecs_decode_56_bmi2`，202 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_decode_56_arm64`，216 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_arm64.s`。

projects/moby/buildkit/src/vendor/github.com/klauspost/compress/zstd/seqdec_amd64.go:37,39,44，decodeAsm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。seqdec_arm64.go:25 两者均对应 sequenceDecs_decode_56_arm64。
