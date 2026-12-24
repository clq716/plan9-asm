# `sequenceDecs_decodeSync`

[第二轮首页](../../README.md) · [完整索引](../../index.csv) · [另一分类中的同名目录](../../amd64/sequenceDecs_decodeSync/README.md)

分类 `amd64_arm64`，共 8 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_buildah_and_skycoin`](linux_buildah_and_skycoin/) | `zstd` | [sequenceDecs_decodeSync_amd64.s](linux_buildah_and_skycoin/sequenceDecs_decodeSync_amd64.s) | [sequenceDecs_decodeSync_arm64.s](linux_buildah_and_skycoin/sequenceDecs_decodeSync_arm64.s) | AMD64 | 否 | 仅源码 |
| [`linux_compress`](linux_compress/) | `zstd` | [sequenceDecs_decodeSync_amd64.s](linux_compress/sequenceDecs_decodeSync_amd64.s) | [sequenceDecs_decodeSync_arm64.s](linux_compress/sequenceDecs_decodeSync_arm64.s) | AMD64 | 否 | 仅源码 |
| [`linux_psiphon_tunnel_core`](linux_psiphon_tunnel_core/) | `zstd` | [sequenceDecs_decodeSync_amd64.s](linux_psiphon_tunnel_core/sequenceDecs_decodeSync_amd64.s) | [sequenceDecs_decodeSync_arm64.s](linux_psiphon_tunnel_core/sequenceDecs_decodeSync_arm64.s) | AMD64 | 否 | 仅源码 |
| [`linux_buildkit_and_2_more`](linux_buildkit_and_2_more/) | `zstd` | [sequenceDecs_decodeSync_amd64.s](linux_buildkit_and_2_more/sequenceDecs_decodeSync_amd64.s) | [sequenceDecs_decodeSync_arm64.s](linux_buildkit_and_2_more/sequenceDecs_decodeSync_arm64.s) | AMD64 | 否 | 仅源码 |
| [`linux_psiphon_tunnel_core`](linux_psiphon_tunnel_core/) | `zstd` | [sequenceDecs_decodeSync_bmi2_amd64.s](linux_psiphon_tunnel_core/sequenceDecs_decodeSync_bmi2_amd64.s) | [sequenceDecs_decodeSync_arm64.s](linux_psiphon_tunnel_core/sequenceDecs_decodeSync_arm64.s) | BMI2 | 否 | 仅源码 |
| [`linux_buildah_and_skycoin`](linux_buildah_and_skycoin/) | `zstd` | [sequenceDecs_decodeSync_bmi2_amd64.s](linux_buildah_and_skycoin/sequenceDecs_decodeSync_bmi2_amd64.s) | [sequenceDecs_decodeSync_arm64.s](linux_buildah_and_skycoin/sequenceDecs_decodeSync_arm64.s) | BMI2 | 否 | 仅源码 |
| [`linux_compress`](linux_compress/) | `zstd` | [sequenceDecs_decodeSync_bmi2_amd64.s](linux_compress/sequenceDecs_decodeSync_bmi2_amd64.s) | [sequenceDecs_decodeSync_arm64.s](linux_compress/sequenceDecs_decodeSync_arm64.s) | BMI2 | 否 | 仅源码 |
| [`linux_buildkit_and_2_more`](linux_buildkit_and_2_more/) | `zstd` | [sequenceDecs_decodeSync_bmi2_amd64.s](linux_buildkit_and_2_more/sequenceDecs_decodeSync_bmi2_amd64.s) | [sequenceDecs_decodeSync_arm64.s](linux_buildkit_and_2_more/sequenceDecs_decodeSync_arm64.s) | BMI2 | 否 | 仅源码 |

## `linux_buildah_and_skycoin` · `sequenceDecs_decodeSync_amd64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_decodeSync_amd64/v_37d2e2a0dfbf2529/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_decodeSync_amd64/v_37d2e2a0dfbf2529/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeSyncAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

podman-container-tools/buildah, skycoin/skycoin

AMD64 符号 `sequenceDecs_decodeSync_amd64`，424 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_decodeSync_arm64`，416 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_arm64.s`。

projects/podman-container-tools/buildah/src/vendor/github.com/klauspost/compress/zstd/seqdec_amd64.go:83,87,92，decodeSyncAsm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。seqdec_arm64.go:58 两者均对应 sequenceDecs_decodeSync_arm64。

## `linux_compress` · `sequenceDecs_decodeSync_amd64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_decodeSync_amd64/v_51076771c8fd5a14/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_decodeSync_amd64/v_51076771c8fd5a14/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeSyncAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

klauspost/compress

AMD64 符号 `sequenceDecs_decodeSync_amd64`，422 条指令。上游文件 `zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_decodeSync_arm64`，414 条指令。上游文件 `zstd/seqdec_arm64.s`。

projects/klauspost/compress/src/zstd/seqdec_amd64.go:93,100,108，decodeSyncAsm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。seqdec_arm64.go:66 两者均对应 sequenceDecs_decodeSync_arm64。

## `linux_psiphon_tunnel_core` · `sequenceDecs_decodeSync_amd64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_decodeSync_amd64/v_79c3f0ffd9737f63/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_decodeSync_amd64/v_79c3f0ffd9737f63/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeSyncAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core

AMD64 符号 `sequenceDecs_decodeSync_amd64`，420 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_decodeSync_arm64`，447 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_arm64.s`。

projects/Psiphon-Labs/psiphon-tunnel-core/src/vendor/github.com/klauspost/compress/zstd/seqdec_amd64.go:83,87,92，decodeSyncAsm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。seqdec_arm64.go:58 两者均对应 sequenceDecs_decodeSync_arm64。

## `linux_buildkit_and_2_more` · `sequenceDecs_decodeSync_amd64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_decodeSync_amd64/v_c227bd8c7b67e8cc/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_decodeSync_amd64/v_c227bd8c7b67e8cc/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeSyncAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

moby/buildkit, neuvector/neuvector, u-root/u-root

AMD64 符号 `sequenceDecs_decodeSync_amd64`，408 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_decodeSync_arm64`，435 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_arm64.s`。

projects/moby/buildkit/src/vendor/github.com/klauspost/compress/zstd/seqdec_amd64.go:73,77,82，decodeSyncAsm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。seqdec_arm64.go:47 两者均对应 sequenceDecs_decodeSync_arm64。

## `linux_psiphon_tunnel_core` · `sequenceDecs_decodeSync_bmi2`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_decodeSync_bmi2/v_4b3cb16a9233f3a9/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_decodeSync_bmi2/v_4b3cb16a9233f3a9/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeSyncAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core

AMD64 符号 `sequenceDecs_decodeSync_bmi2`，402 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_decodeSync_arm64`，447 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_arm64.s`。

projects/Psiphon-Labs/psiphon-tunnel-core/src/vendor/github.com/klauspost/compress/zstd/seqdec_amd64.go:83,87,92，decodeSyncAsm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。seqdec_arm64.go:58 两者均对应 sequenceDecs_decodeSync_arm64。

## `linux_buildah_and_skycoin` · `sequenceDecs_decodeSync_bmi2`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_decodeSync_bmi2/v_5882253b4fd62b2f/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_decodeSync_bmi2/v_5882253b4fd62b2f/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeSyncAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

podman-container-tools/buildah, skycoin/skycoin

AMD64 符号 `sequenceDecs_decodeSync_bmi2`，406 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_decodeSync_arm64`，416 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_arm64.s`。

projects/podman-container-tools/buildah/src/vendor/github.com/klauspost/compress/zstd/seqdec_amd64.go:83,87,92，decodeSyncAsm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。seqdec_arm64.go:58 两者均对应 sequenceDecs_decodeSync_arm64。

## `linux_compress` · `sequenceDecs_decodeSync_bmi2`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_decodeSync_bmi2/v_a3049b0893b8100e/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_decodeSync_bmi2/v_a3049b0893b8100e/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeSyncAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

klauspost/compress

AMD64 符号 `sequenceDecs_decodeSync_bmi2`，404 条指令。上游文件 `zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_decodeSync_arm64`，414 条指令。上游文件 `zstd/seqdec_arm64.s`。

projects/klauspost/compress/src/zstd/seqdec_amd64.go:93,100,108，decodeSyncAsm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。seqdec_arm64.go:66 两者均对应 sequenceDecs_decodeSync_arm64。

## `linux_buildkit_and_2_more` · `sequenceDecs_decodeSync_bmi2`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_decodeSync_bmi2/v_f243aa6fb07c7035/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_decodeSync_bmi2/v_f243aa6fb07c7035/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeSyncAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

moby/buildkit, neuvector/neuvector, u-root/u-root

AMD64 符号 `sequenceDecs_decodeSync_bmi2`，390 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_decodeSync_arm64`，435 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_arm64.s`。

projects/moby/buildkit/src/vendor/github.com/klauspost/compress/zstd/seqdec_amd64.go:73,77,82，decodeSyncAsm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。seqdec_arm64.go:47 两者均对应 sequenceDecs_decodeSync_arm64。
