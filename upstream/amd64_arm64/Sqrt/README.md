# `Sqrt`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 2 个实现，2 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_gonum_math32`](linux_gonum_math32/) | `math32` | [Sqrt_amd64.s](linux_gonum_math32/Sqrt_amd64.s) | [Sqrt_arm64.s](linux_gonum_math32/Sqrt_arm64.s) | 未标注 | 是 | 函数组 |
| [`linux_biscuit_and_2_more_math`](linux_biscuit_and_2_more_math/) | `math` | [Sqrt_amd64.s](linux_biscuit_and_2_more_math/Sqrt_amd64.s) | [Sqrt_arm64.s](linux_biscuit_and_2_more_math/Sqrt_arm64.s) | 未标注 | 是 | 函数组 |

## `linux_gonum_math32` · `Sqrt`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/Sqrt/v_b3a6099add6e6b1f/) · [来源元数据](../../archive/amd64_arm64/Sqrt/v_b3a6099add6e6b1f/meta.json)

原始签名 `func(float32)(float32)`，归档平台 `linux`。后续建议为优先静态评估。

gonum/gonum

AMD64 符号 `Sqrt`，3 条指令。上游文件 `internal/math32/sqrt_amd64.s`。

ARM64 符号 `Sqrt`，4 条指令。上游文件 `internal/math32/sqrt_arm64.s`。

## `linux_biscuit_and_2_more_math` · `Sqrt`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/Sqrt/v_bf185770e7e0ed4c/) · [来源元数据](../../archive/amd64_arm64/Sqrt/v_bf185770e7e0ed4c/meta.json)

原始签名 `func(float64)(float64)`，归档平台 `linux`。后续建议为优先静态评估。

mit-pdos/biscuit, seccome/Ehoney, zboya/golang_runtime_reading

AMD64 符号 `Sqrt`，4 条指令。上游文件 `src/math/sqrt_amd64.s`、`tool/go/src/math/sqrt_amd64.s`。

ARM64 符号 `Sqrt`，4 条指令。上游文件 `src/math/sqrt_arm64.s`、`tool/go/src/math/sqrt_arm64.s`。
