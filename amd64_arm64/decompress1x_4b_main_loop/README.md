# `decompress1x_4b_main_loop`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 4 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_buildkit_and_2_more`](linux_buildkit_and_2_more/) | `huff0` | [decompress1x_4b_main_loop_amd64.s](linux_buildkit_and_2_more/decompress1x_4b_main_loop_amd64.s) | [decompress1x_4b_main_loop_arm64.s](linux_buildkit_and_2_more/decompress1x_4b_main_loop_arm64.s) | AMD64 | 否 | 仅源码 |
| [`linux_compress_and_3_more`](linux_compress_and_3_more/) | `huff0` | [decompress1x_4b_main_loop_amd64.s](linux_compress_and_3_more/decompress1x_4b_main_loop_amd64.s) | [decompress1x_4b_main_loop_arm64.s](linux_compress_and_3_more/decompress1x_4b_main_loop_arm64.s) | AMD64 | 否 | 仅源码 |
| [`linux_buildkit_and_2_more`](linux_buildkit_and_2_more/) | `huff0` | [decompress1x_4b_main_loop_bmi2_amd64.s](linux_buildkit_and_2_more/decompress1x_4b_main_loop_bmi2_amd64.s) | [decompress1x_4b_main_loop_arm64.s](linux_buildkit_and_2_more/decompress1x_4b_main_loop_arm64.s) | BMI2 | 否 | 仅源码 |
| [`linux_compress_and_3_more`](linux_compress_and_3_more/) | `huff0` | [decompress1x_4b_main_loop_bmi2_amd64.s](linux_compress_and_3_more/decompress1x_4b_main_loop_bmi2_amd64.s) | [decompress1x_4b_main_loop_arm64.s](linux_compress_and_3_more/decompress1x_4b_main_loop_arm64.s) | BMI2 | 否 | 仅源码 |

## `linux_buildkit_and_2_more` · `decompress1x_4b_main_loop_amd64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/decompress1x_4b_main_loop_amd64/v_a2ea3d7e8f939ef0/) · [来源元数据](../../archive/amd64_arm64/decompress1x_4b_main_loop_amd64/v_a2ea3d7e8f939ef0/meta.json)

原始签名 `func(*decompress1xContext)()`，归档平台 `linux`。后续建议为优先静态评估。

moby/buildkit, neuvector/neuvector, u-root/u-root

AMD64 符号 `decompress1x_4b_main_loop_amd64`，161 条指令。上游文件 `vendor/github.com/klauspost/compress/huff0/decompress_amd64.s`。

ARM64 符号 `decompress1x_4b_main_loop_arm64`，136 条指令。上游文件 `vendor/github.com/klauspost/compress/huff0/decompress_arm64.s`。

projects/moby/buildkit/src/vendor/github.com/klauspost/compress/huff0/decompress_amd64.go:123,124,126，decompress1x_4b_main_loop_asm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。decompress_arm64.go:71 两者均对应 decompress1x_4b_main_loop_arm64。

## `linux_compress_and_3_more` · `decompress1x_4b_main_loop_amd64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/decompress1x_4b_main_loop_amd64/v_e78109ab69611a07/) · [来源元数据](../../archive/amd64_arm64/decompress1x_4b_main_loop_amd64/v_e78109ab69611a07/meta.json)

原始签名 `func(*decompress1xContext)()`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core, klauspost/compress, podman-container-tools/buildah, skycoin/skycoin

AMD64 符号 `decompress1x_4b_main_loop_amd64`，162 条指令。上游文件 `huff0/decompress_amd64.s`、`vendor/github.com/klauspost/compress/huff0/decompress_amd64.s`。

ARM64 符号 `decompress1x_4b_main_loop_arm64`，137 条指令。上游文件 `huff0/decompress_arm64.s`、`vendor/github.com/klauspost/compress/huff0/decompress_arm64.s`。

projects/Psiphon-Labs/psiphon-tunnel-core/src/vendor/github.com/klauspost/compress/huff0/decompress_amd64.go:123,124,126，decompress1x_4b_main_loop_asm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。decompress_arm64.go:71 两者均对应 decompress1x_4b_main_loop_arm64。

## `linux_buildkit_and_2_more` · `decompress1x_4b_main_loop_bmi2`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/decompress1x_4b_main_loop_bmi2/v_04c04a1f3c1e756c/) · [来源元数据](../../archive/amd64_arm64/decompress1x_4b_main_loop_bmi2/v_04c04a1f3c1e756c/meta.json)

原始签名 `func(*decompress1xContext)()`，归档平台 `linux`。后续建议为优先静态评估。

moby/buildkit, neuvector/neuvector, u-root/u-root

AMD64 符号 `decompress1x_4b_main_loop_bmi2`，132 条指令。上游文件 `vendor/github.com/klauspost/compress/huff0/decompress_amd64.s`。

ARM64 符号 `decompress1x_4b_main_loop_arm64`，136 条指令。上游文件 `vendor/github.com/klauspost/compress/huff0/decompress_arm64.s`。

projects/moby/buildkit/src/vendor/github.com/klauspost/compress/huff0/decompress_amd64.go:123,124,126，decompress1x_4b_main_loop_asm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。decompress_arm64.go:71 两者均对应 decompress1x_4b_main_loop_arm64。

## `linux_compress_and_3_more` · `decompress1x_4b_main_loop_bmi2`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/decompress1x_4b_main_loop_bmi2/v_477bb005cb21e9e0/) · [来源元数据](../../archive/amd64_arm64/decompress1x_4b_main_loop_bmi2/v_477bb005cb21e9e0/meta.json)

原始签名 `func(*decompress1xContext)()`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core, klauspost/compress, podman-container-tools/buildah, skycoin/skycoin

AMD64 符号 `decompress1x_4b_main_loop_bmi2`，133 条指令。上游文件 `huff0/decompress_amd64.s`、`vendor/github.com/klauspost/compress/huff0/decompress_amd64.s`。

ARM64 符号 `decompress1x_4b_main_loop_arm64`，137 条指令。上游文件 `huff0/decompress_arm64.s`、`vendor/github.com/klauspost/compress/huff0/decompress_arm64.s`。

projects/Psiphon-Labs/psiphon-tunnel-core/src/vendor/github.com/klauspost/compress/huff0/decompress_amd64.go:123,124,126，decompress1x_4b_main_loop_asm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。decompress_arm64.go:71 两者均对应 decompress1x_4b_main_loop_arm64。
