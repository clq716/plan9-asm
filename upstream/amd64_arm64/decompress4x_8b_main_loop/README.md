# `decompress4x_8b_main_loop`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 6 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_compress_and_2_more`](linux_compress_and_2_more/) | `huff0` | [decompress4x_8b_main_loop_amd64.s](linux_compress_and_2_more/decompress4x_8b_main_loop_amd64.s) | [decompress4x_8b_main_loop_arm64.s](linux_compress_and_2_more/decompress4x_8b_main_loop_arm64.s) | AMD64 | 否 | 仅源码 |
| [`linux_psiphon_tunnel_core`](linux_psiphon_tunnel_core/) | `huff0` | [decompress4x_8b_main_loop_amd64.s](linux_psiphon_tunnel_core/decompress4x_8b_main_loop_amd64.s) | [decompress4x_8b_main_loop_arm64.s](linux_psiphon_tunnel_core/decompress4x_8b_main_loop_arm64.s) | AMD64 | 否 | 仅源码 |
| [`linux_buildkit_and_2_more`](linux_buildkit_and_2_more/) | `huff0` | [decompress4x_8b_main_loop_amd64.s](linux_buildkit_and_2_more/decompress4x_8b_main_loop_amd64.s) | [decompress4x_8b_main_loop_arm64.s](linux_buildkit_and_2_more/decompress4x_8b_main_loop_arm64.s) | AMD64 | 否 | 仅源码 |
| [`linux_psiphon_tunnel_core`](linux_psiphon_tunnel_core/) | `huff0` | [decompress4x_8b_main_loop_bmi2_amd64.s](linux_psiphon_tunnel_core/decompress4x_8b_main_loop_bmi2_amd64.s) | [decompress4x_8b_main_loop_arm64.s](linux_psiphon_tunnel_core/decompress4x_8b_main_loop_arm64.s) | BMI2 | 否 | 仅源码 |
| [`linux_buildkit_and_2_more`](linux_buildkit_and_2_more/) | `huff0` | [decompress4x_8b_main_loop_bmi2_amd64.s](linux_buildkit_and_2_more/decompress4x_8b_main_loop_bmi2_amd64.s) | [decompress4x_8b_main_loop_arm64.s](linux_buildkit_and_2_more/decompress4x_8b_main_loop_arm64.s) | BMI2 | 否 | 仅源码 |
| [`linux_compress_and_2_more`](linux_compress_and_2_more/) | `huff0` | [decompress4x_8b_main_loop_bmi2_amd64.s](linux_compress_and_2_more/decompress4x_8b_main_loop_bmi2_amd64.s) | [decompress4x_8b_main_loop_arm64.s](linux_compress_and_2_more/decompress4x_8b_main_loop_arm64.s) | BMI2 | 否 | 仅源码 |

## `linux_compress_and_2_more` · `decompress4x_8b_main_loop_amd64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/decompress4x_8b_main_loop_amd64/v_1e69368f2e06de3f/) · [来源元数据](../../archive/amd64_arm64/decompress4x_8b_main_loop_amd64/v_1e69368f2e06de3f/meta.json)

原始签名 `func(*decompress4xContext)()`，归档平台 `linux`。后续建议为优先静态评估。

klauspost/compress, podman-container-tools/buildah, skycoin/skycoin

AMD64 符号 `decompress4x_8b_main_loop_amd64`，326 条指令。上游文件 `huff0/decompress_amd64.s`、`vendor/github.com/klauspost/compress/huff0/decompress_amd64.s`。

ARM64 符号 `decompress4x_8b_main_loop_arm64`，275 条指令。上游文件 `huff0/decompress_arm64.s`、`vendor/github.com/klauspost/compress/huff0/decompress_arm64.s`。

projects/klauspost/compress/src/huff0/decompress_amd64.go:91,92,94，decompress4x_8b_main_loop_asm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。decompress_arm64.go:55 两者均对应 decompress4x_8b_main_loop_arm64。

## `linux_psiphon_tunnel_core` · `decompress4x_8b_main_loop_amd64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/decompress4x_8b_main_loop_amd64/v_84d396ca8fb288c9/) · [来源元数据](../../archive/amd64_arm64/decompress4x_8b_main_loop_amd64/v_84d396ca8fb288c9/meta.json)

原始签名 `func(*decompress4xContext)()`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core

AMD64 符号 `decompress4x_8b_main_loop_amd64`，316 条指令。上游文件 `vendor/github.com/klauspost/compress/huff0/decompress_amd64.s`。

ARM64 符号 `decompress4x_8b_main_loop_arm64`，283 条指令。上游文件 `vendor/github.com/klauspost/compress/huff0/decompress_arm64.s`。

projects/Psiphon-Labs/psiphon-tunnel-core/src/vendor/github.com/klauspost/compress/huff0/decompress_amd64.go:91,92,94，decompress4x_8b_main_loop_asm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。decompress_arm64.go:55 两者均对应 decompress4x_8b_main_loop_arm64。

## `linux_buildkit_and_2_more` · `decompress4x_8b_main_loop_amd64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/decompress4x_8b_main_loop_amd64/v_f1f8f4b08c6e44a6/) · [来源元数据](../../archive/amd64_arm64/decompress4x_8b_main_loop_amd64/v_f1f8f4b08c6e44a6/meta.json)

原始签名 `func(*decompress4xContext)()`，归档平台 `linux`。后续建议为优先静态评估。

moby/buildkit, neuvector/neuvector, u-root/u-root

AMD64 符号 `decompress4x_8b_main_loop_amd64`，315 条指令。上游文件 `vendor/github.com/klauspost/compress/huff0/decompress_amd64.s`。

ARM64 符号 `decompress4x_8b_main_loop_arm64`，282 条指令。上游文件 `vendor/github.com/klauspost/compress/huff0/decompress_arm64.s`。

projects/moby/buildkit/src/vendor/github.com/klauspost/compress/huff0/decompress_amd64.go:91,92,94，decompress4x_8b_main_loop_asm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。decompress_arm64.go:55 两者均对应 decompress4x_8b_main_loop_arm64。

## `linux_psiphon_tunnel_core` · `decompress4x_8b_main_loop_bmi2`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/decompress4x_8b_main_loop_bmi2/v_51ab250e086b66cf/) · [来源元数据](../../archive/amd64_arm64/decompress4x_8b_main_loop_bmi2/v_51ab250e086b66cf/meta.json)

原始签名 `func(*decompress4xContext)()`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core

AMD64 符号 `decompress4x_8b_main_loop_bmi2`，260 条指令。上游文件 `vendor/github.com/klauspost/compress/huff0/decompress_amd64.s`。

ARM64 符号 `decompress4x_8b_main_loop_arm64`，283 条指令。上游文件 `vendor/github.com/klauspost/compress/huff0/decompress_arm64.s`。

projects/Psiphon-Labs/psiphon-tunnel-core/src/vendor/github.com/klauspost/compress/huff0/decompress_amd64.go:91,92,94，decompress4x_8b_main_loop_asm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。decompress_arm64.go:55 两者均对应 decompress4x_8b_main_loop_arm64。

## `linux_buildkit_and_2_more` · `decompress4x_8b_main_loop_bmi2`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/decompress4x_8b_main_loop_bmi2/v_64ef54438f319510/) · [来源元数据](../../archive/amd64_arm64/decompress4x_8b_main_loop_bmi2/v_64ef54438f319510/meta.json)

原始签名 `func(*decompress4xContext)()`，归档平台 `linux`。后续建议为优先静态评估。

moby/buildkit, neuvector/neuvector, u-root/u-root

AMD64 符号 `decompress4x_8b_main_loop_bmi2`，259 条指令。上游文件 `vendor/github.com/klauspost/compress/huff0/decompress_amd64.s`。

ARM64 符号 `decompress4x_8b_main_loop_arm64`，282 条指令。上游文件 `vendor/github.com/klauspost/compress/huff0/decompress_arm64.s`。

projects/moby/buildkit/src/vendor/github.com/klauspost/compress/huff0/decompress_amd64.go:91,92,94，decompress4x_8b_main_loop_asm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。decompress_arm64.go:55 两者均对应 decompress4x_8b_main_loop_arm64。

## `linux_compress_and_2_more` · `decompress4x_8b_main_loop_bmi2`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/decompress4x_8b_main_loop_bmi2/v_d01a3ce514e92820/) · [来源元数据](../../archive/amd64_arm64/decompress4x_8b_main_loop_bmi2/v_d01a3ce514e92820/meta.json)

原始签名 `func(*decompress4xContext)()`，归档平台 `linux`。后续建议为优先静态评估。

klauspost/compress, podman-container-tools/buildah, skycoin/skycoin

AMD64 符号 `decompress4x_8b_main_loop_bmi2`，270 条指令。上游文件 `huff0/decompress_amd64.s`、`vendor/github.com/klauspost/compress/huff0/decompress_amd64.s`。

ARM64 符号 `decompress4x_8b_main_loop_arm64`，275 条指令。上游文件 `huff0/decompress_arm64.s`、`vendor/github.com/klauspost/compress/huff0/decompress_arm64.s`。

projects/klauspost/compress/src/huff0/decompress_amd64.go:91,92,94，decompress4x_8b_main_loop_asm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。decompress_arm64.go:55 两者均对应 decompress4x_8b_main_loop_arm64。
