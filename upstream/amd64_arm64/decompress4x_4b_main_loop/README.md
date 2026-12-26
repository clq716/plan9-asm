# `decompress4x_4b_main_loop`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 6 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_buildkit_and_2_more`](linux_buildkit_and_2_more/) | `huff0` | [decompress4x_4b_main_loop_amd64.s](linux_buildkit_and_2_more/decompress4x_4b_main_loop_amd64.s) | [decompress4x_4b_main_loop_arm64.s](linux_buildkit_and_2_more/decompress4x_4b_main_loop_arm64.s) | AMD64 | 否 | 仅源码 |
| [`linux_compress_and_2_more`](linux_compress_and_2_more/) | `huff0` | [decompress4x_4b_main_loop_amd64.s](linux_compress_and_2_more/decompress4x_4b_main_loop_amd64.s) | [decompress4x_4b_main_loop_arm64.s](linux_compress_and_2_more/decompress4x_4b_main_loop_arm64.s) | AMD64 | 否 | 仅源码 |
| [`linux_psiphon_tunnel_core`](linux_psiphon_tunnel_core/) | `huff0` | [decompress4x_4b_main_loop_amd64.s](linux_psiphon_tunnel_core/decompress4x_4b_main_loop_amd64.s) | [decompress4x_4b_main_loop_arm64.s](linux_psiphon_tunnel_core/decompress4x_4b_main_loop_arm64.s) | AMD64 | 否 | 仅源码 |
| [`linux_compress_and_2_more`](linux_compress_and_2_more/) | `huff0` | [decompress4x_4b_main_loop_bmi2_amd64.s](linux_compress_and_2_more/decompress4x_4b_main_loop_bmi2_amd64.s) | [decompress4x_4b_main_loop_arm64.s](linux_compress_and_2_more/decompress4x_4b_main_loop_arm64.s) | BMI2 | 否 | 仅源码 |
| [`linux_psiphon_tunnel_core`](linux_psiphon_tunnel_core/) | `huff0` | [decompress4x_4b_main_loop_bmi2_amd64.s](linux_psiphon_tunnel_core/decompress4x_4b_main_loop_bmi2_amd64.s) | [decompress4x_4b_main_loop_arm64.s](linux_psiphon_tunnel_core/decompress4x_4b_main_loop_arm64.s) | BMI2 | 否 | 仅源码 |
| [`linux_buildkit_and_2_more`](linux_buildkit_and_2_more/) | `huff0` | [decompress4x_4b_main_loop_bmi2_amd64.s](linux_buildkit_and_2_more/decompress4x_4b_main_loop_bmi2_amd64.s) | [decompress4x_4b_main_loop_arm64.s](linux_buildkit_and_2_more/decompress4x_4b_main_loop_arm64.s) | BMI2 | 否 | 仅源码 |

## `linux_buildkit_and_2_more` · `decompress4x_4b_main_loop_amd64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/decompress4x_4b_main_loop_amd64/v_78e8b58906b74290/) · [来源元数据](../../archive/amd64_arm64/decompress4x_4b_main_loop_amd64/v_78e8b58906b74290/meta.json)

原始签名 `func(*decompress4xContext)()`，归档平台 `linux`。后续建议为优先静态评估。

moby/buildkit, neuvector/neuvector, u-root/u-root

AMD64 符号 `decompress4x_4b_main_loop_amd64`，511 条指令。上游文件 `vendor/github.com/klauspost/compress/huff0/decompress_amd64.s`。

ARM64 符号 `decompress4x_4b_main_loop_arm64`，422 条指令。上游文件 `vendor/github.com/klauspost/compress/huff0/decompress_arm64.s`。

projects/moby/buildkit/src/vendor/github.com/klauspost/compress/huff0/decompress_amd64.go:99,100,102，decompress4x_4b_main_loop_asm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。decompress_arm64.go:59 两者均对应 decompress4x_4b_main_loop_arm64。

## `linux_compress_and_2_more` · `decompress4x_4b_main_loop_amd64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/decompress4x_4b_main_loop_amd64/v_dd3fceadea00a51c/) · [来源元数据](../../archive/amd64_arm64/decompress4x_4b_main_loop_amd64/v_dd3fceadea00a51c/meta.json)

原始签名 `func(*decompress4xContext)()`，归档平台 `linux`。后续建议为优先静态评估。

klauspost/compress, podman-container-tools/buildah, skycoin/skycoin

AMD64 符号 `decompress4x_4b_main_loop_amd64`，522 条指令。上游文件 `huff0/decompress_amd64.s`、`vendor/github.com/klauspost/compress/huff0/decompress_amd64.s`。

ARM64 符号 `decompress4x_4b_main_loop_arm64`，415 条指令。上游文件 `huff0/decompress_arm64.s`、`vendor/github.com/klauspost/compress/huff0/decompress_arm64.s`。

projects/klauspost/compress/src/huff0/decompress_amd64.go:99,100,102，decompress4x_4b_main_loop_asm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。decompress_arm64.go:59 两者均对应 decompress4x_4b_main_loop_arm64。

## `linux_psiphon_tunnel_core` · `decompress4x_4b_main_loop_amd64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/decompress4x_4b_main_loop_amd64/v_e214d3fb9a071051/) · [来源元数据](../../archive/amd64_arm64/decompress4x_4b_main_loop_amd64/v_e214d3fb9a071051/meta.json)

原始签名 `func(*decompress4xContext)()`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core

AMD64 符号 `decompress4x_4b_main_loop_amd64`，512 条指令。上游文件 `vendor/github.com/klauspost/compress/huff0/decompress_amd64.s`。

ARM64 符号 `decompress4x_4b_main_loop_arm64`，423 条指令。上游文件 `vendor/github.com/klauspost/compress/huff0/decompress_arm64.s`。

projects/Psiphon-Labs/psiphon-tunnel-core/src/vendor/github.com/klauspost/compress/huff0/decompress_amd64.go:99,100,102，decompress4x_4b_main_loop_asm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。decompress_arm64.go:59 两者均对应 decompress4x_4b_main_loop_arm64。

## `linux_compress_and_2_more` · `decompress4x_4b_main_loop_bmi2`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/decompress4x_4b_main_loop_bmi2/v_2c8df27404103253/) · [来源元数据](../../archive/amd64_arm64/decompress4x_4b_main_loop_bmi2/v_2c8df27404103253/meta.json)

原始签名 `func(*decompress4xContext)()`，归档平台 `linux`。后续建议为优先静态评估。

klauspost/compress, podman-container-tools/buildah, skycoin/skycoin

AMD64 符号 `decompress4x_4b_main_loop_bmi2`，410 条指令。上游文件 `huff0/decompress_amd64.s`、`vendor/github.com/klauspost/compress/huff0/decompress_amd64.s`。

ARM64 符号 `decompress4x_4b_main_loop_arm64`，415 条指令。上游文件 `huff0/decompress_arm64.s`、`vendor/github.com/klauspost/compress/huff0/decompress_arm64.s`。

projects/klauspost/compress/src/huff0/decompress_amd64.go:99,100,102，decompress4x_4b_main_loop_asm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。decompress_arm64.go:59 两者均对应 decompress4x_4b_main_loop_arm64。

## `linux_psiphon_tunnel_core` · `decompress4x_4b_main_loop_bmi2`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/decompress4x_4b_main_loop_bmi2/v_a467b72152762a45/) · [来源元数据](../../archive/amd64_arm64/decompress4x_4b_main_loop_bmi2/v_a467b72152762a45/meta.json)

原始签名 `func(*decompress4xContext)()`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core

AMD64 符号 `decompress4x_4b_main_loop_bmi2`，400 条指令。上游文件 `vendor/github.com/klauspost/compress/huff0/decompress_amd64.s`。

ARM64 符号 `decompress4x_4b_main_loop_arm64`，423 条指令。上游文件 `vendor/github.com/klauspost/compress/huff0/decompress_arm64.s`。

projects/Psiphon-Labs/psiphon-tunnel-core/src/vendor/github.com/klauspost/compress/huff0/decompress_amd64.go:99,100,102，decompress4x_4b_main_loop_asm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。decompress_arm64.go:59 两者均对应 decompress4x_4b_main_loop_arm64。

## `linux_buildkit_and_2_more` · `decompress4x_4b_main_loop_bmi2`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/decompress4x_4b_main_loop_bmi2/v_f02dc0a3c3ed15c2/) · [来源元数据](../../archive/amd64_arm64/decompress4x_4b_main_loop_bmi2/v_f02dc0a3c3ed15c2/meta.json)

原始签名 `func(*decompress4xContext)()`，归档平台 `linux`。后续建议为优先静态评估。

moby/buildkit, neuvector/neuvector, u-root/u-root

AMD64 符号 `decompress4x_4b_main_loop_bmi2`，399 条指令。上游文件 `vendor/github.com/klauspost/compress/huff0/decompress_amd64.s`。

ARM64 符号 `decompress4x_4b_main_loop_arm64`，422 条指令。上游文件 `vendor/github.com/klauspost/compress/huff0/decompress_arm64.s`。

projects/moby/buildkit/src/vendor/github.com/klauspost/compress/huff0/decompress_amd64.go:99,100,102，decompress4x_4b_main_loop_asm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。decompress_arm64.go:59 两者均对应 decompress4x_4b_main_loop_arm64。
