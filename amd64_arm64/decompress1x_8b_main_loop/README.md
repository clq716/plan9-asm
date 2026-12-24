# `decompress1x_8b_main_loop`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 4 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_buildkit_and_2_more`](linux_buildkit_and_2_more/) | `huff0` | [decompress1x_8b_main_loop_amd64.s](linux_buildkit_and_2_more/decompress1x_8b_main_loop_amd64.s) | [decompress1x_8b_main_loop_arm64.s](linux_buildkit_and_2_more/decompress1x_8b_main_loop_arm64.s) | AMD64 | 否 | 仅源码 |
| [`linux_compress_and_3_more`](linux_compress_and_3_more/) | `huff0` | [decompress1x_8b_main_loop_amd64.s](linux_compress_and_3_more/decompress1x_8b_main_loop_amd64.s) | [decompress1x_8b_main_loop_arm64.s](linux_compress_and_3_more/decompress1x_8b_main_loop_arm64.s) | AMD64 | 否 | 仅源码 |
| [`linux_compress_and_3_more`](linux_compress_and_3_more/) | `huff0` | [decompress1x_8b_main_loop_bmi2_amd64.s](linux_compress_and_3_more/decompress1x_8b_main_loop_bmi2_amd64.s) | [decompress1x_8b_main_loop_arm64.s](linux_compress_and_3_more/decompress1x_8b_main_loop_arm64.s) | BMI2 | 否 | 仅源码 |
| [`linux_buildkit_and_2_more`](linux_buildkit_and_2_more/) | `huff0` | [decompress1x_8b_main_loop_bmi2_amd64.s](linux_buildkit_and_2_more/decompress1x_8b_main_loop_bmi2_amd64.s) | [decompress1x_8b_main_loop_arm64.s](linux_buildkit_and_2_more/decompress1x_8b_main_loop_arm64.s) | BMI2 | 否 | 仅源码 |

## `linux_buildkit_and_2_more` · `decompress1x_8b_main_loop_amd64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/decompress1x_8b_main_loop_amd64/v_0bba47405cf5a8b1/) · [来源元数据](../../archive/amd64_arm64/decompress1x_8b_main_loop_amd64/v_0bba47405cf5a8b1/meta.json)

原始签名 `func(*decompress1xContext)()`，归档平台 `linux`。后续建议为优先静态评估。

moby/buildkit, neuvector/neuvector, u-root/u-root

AMD64 符号 `decompress1x_8b_main_loop_amd64`，105 条指令。上游文件 `vendor/github.com/klauspost/compress/huff0/decompress_amd64.s`。

ARM64 符号 `decompress1x_8b_main_loop_arm64`，94 条指令。上游文件 `vendor/github.com/klauspost/compress/huff0/decompress_arm64.s`。

projects/moby/buildkit/src/vendor/github.com/klauspost/compress/huff0/decompress_amd64.go:115,116,118，decompress1x_8b_main_loop_asm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。decompress_arm64.go:67 两者均对应 decompress1x_8b_main_loop_arm64。

## `linux_compress_and_3_more` · `decompress1x_8b_main_loop_amd64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/decompress1x_8b_main_loop_amd64/v_e6e08f6f3304c77f/) · [来源元数据](../../archive/amd64_arm64/decompress1x_8b_main_loop_amd64/v_e6e08f6f3304c77f/meta.json)

原始签名 `func(*decompress1xContext)()`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core, klauspost/compress, podman-container-tools/buildah, skycoin/skycoin

AMD64 符号 `decompress1x_8b_main_loop_amd64`，106 条指令。上游文件 `huff0/decompress_amd64.s`、`vendor/github.com/klauspost/compress/huff0/decompress_amd64.s`。

ARM64 符号 `decompress1x_8b_main_loop_arm64`，95 条指令。上游文件 `huff0/decompress_arm64.s`、`vendor/github.com/klauspost/compress/huff0/decompress_arm64.s`。

projects/Psiphon-Labs/psiphon-tunnel-core/src/vendor/github.com/klauspost/compress/huff0/decompress_amd64.go:115,116,118，decompress1x_8b_main_loop_asm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。decompress_arm64.go:67 两者均对应 decompress1x_8b_main_loop_arm64。

## `linux_compress_and_3_more` · `decompress1x_8b_main_loop_bmi2`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/decompress1x_8b_main_loop_bmi2/v_2604f75ed25839fc/) · [来源元数据](../../archive/amd64_arm64/decompress1x_8b_main_loop_bmi2/v_2604f75ed25839fc/meta.json)

原始签名 `func(*decompress1xContext)()`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core, klauspost/compress, podman-container-tools/buildah, skycoin/skycoin

AMD64 符号 `decompress1x_8b_main_loop_bmi2`，91 条指令。上游文件 `huff0/decompress_amd64.s`、`vendor/github.com/klauspost/compress/huff0/decompress_amd64.s`。

ARM64 符号 `decompress1x_8b_main_loop_arm64`，95 条指令。上游文件 `huff0/decompress_arm64.s`、`vendor/github.com/klauspost/compress/huff0/decompress_arm64.s`。

projects/Psiphon-Labs/psiphon-tunnel-core/src/vendor/github.com/klauspost/compress/huff0/decompress_amd64.go:115,116,118，decompress1x_8b_main_loop_asm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。decompress_arm64.go:67 两者均对应 decompress1x_8b_main_loop_arm64。

## `linux_buildkit_and_2_more` · `decompress1x_8b_main_loop_bmi2`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/decompress1x_8b_main_loop_bmi2/v_aa15637ab1ac647b/) · [来源元数据](../../archive/amd64_arm64/decompress1x_8b_main_loop_bmi2/v_aa15637ab1ac647b/meta.json)

原始签名 `func(*decompress1xContext)()`，归档平台 `linux`。后续建议为优先静态评估。

moby/buildkit, neuvector/neuvector, u-root/u-root

AMD64 符号 `decompress1x_8b_main_loop_bmi2`，90 条指令。上游文件 `vendor/github.com/klauspost/compress/huff0/decompress_amd64.s`。

ARM64 符号 `decompress1x_8b_main_loop_arm64`，94 条指令。上游文件 `vendor/github.com/klauspost/compress/huff0/decompress_arm64.s`。

projects/moby/buildkit/src/vendor/github.com/klauspost/compress/huff0/decompress_amd64.go:115,116,118，decompress1x_8b_main_loop_asm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。decompress_arm64.go:67 两者均对应 decompress1x_8b_main_loop_arm64。
