# `EuclideanDistance32`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 4 个实现，4 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `calc` | [__euclideanDistance32_AVX_amd64.s](__euclideanDistance32_AVX_amd64.s) | 无 | AVX | 是 | 函数组 |
| [`当前目录`](./) | `calc` | [__euclideanDistance32_AVX512_amd64.s](__euclideanDistance32_AVX512_amd64.s) | 无 | AVX512 | 是 | 函数组 |
| [`当前目录`](./) | `calc` | [__euclideanDistance32_AVX512_FMA_amd64.s](__euclideanDistance32_AVX512_FMA_amd64.s) | 无 | AVX512+FMA | 是 | 函数组 |
| [`当前目录`](./) | `calc` | [__euclideanDistance32_AVX_FMA_amd64.s](__euclideanDistance32_AVX_FMA_amd64.s) | 无 | AVX+FMA | 是 | 函数组 |

## `__euclideanDistance32_AVX`

[第一轮切片、配置及关联测试](../../archive/amd64/__euclideanDistance32_AVX/v_14cdccea54d0bc6f/) · [来源元数据](../../archive/amd64/__euclideanDistance32_AVX/v_14cdccea54d0bc6f/meta.json)

原始签名 `func([]float32,[]float32)(float32)`，归档平台 `linux`。后续建议为优先静态评估。

monetr/monetr

AMD64 符号 `__euclideanDistance32_AVX`，27 条指令。上游文件 `server/internal/calc/euclidean_amd64.s`。

原名以下划线开头，沿用的 Go 入口通过 `load__euclideanDistance32_AVX_amd64.s` 引入该文件。

projects/monetr/monetr/src/server/internal/calc/euclidean_amd64.go:36,39,42,45、projects/monetr/monetr/src/server/internal/calc/euclidean.go:55，EuclideanDistance32 调用同一函数变量 euclideanImplementation32，包初始化时按 CPU 特性选择同签名实现。

## `__euclideanDistance32_AVX512`

[第一轮切片、配置及关联测试](../../archive/amd64/__euclideanDistance32_AVX512/v_2cf0647e78ca6f2e/) · [来源元数据](../../archive/amd64/__euclideanDistance32_AVX512/v_2cf0647e78ca6f2e/meta.json)

原始签名 `func([]float32,[]float32)(float32)`，归档平台 `linux`。后续建议为优先静态评估。

monetr/monetr

AMD64 符号 `__euclideanDistance32_AVX512`，32 条指令。上游文件 `server/internal/calc/euclidean_amd64.s`。

原名以下划线开头，沿用的 Go 入口通过 `load__euclideanDistance32_AVX512_amd64.s` 引入该文件。

projects/monetr/monetr/src/server/internal/calc/euclidean_amd64.go:36,39,42,45、projects/monetr/monetr/src/server/internal/calc/euclidean.go:55，EuclideanDistance32 调用同一函数变量 euclideanImplementation32，包初始化时按 CPU 特性选择同签名实现。

## `__euclideanDistance32_AVX512_FMA`

[第一轮切片、配置及关联测试](../../archive/amd64/__euclideanDistance32_AVX512_FMA/v_1b00e64902a5bea7/) · [来源元数据](../../archive/amd64/__euclideanDistance32_AVX512_FMA/v_1b00e64902a5bea7/meta.json)

原始签名 `func([]float32,[]float32)(float32)`，归档平台 `linux`。后续建议为优先静态评估。

monetr/monetr

AMD64 符号 `__euclideanDistance32_AVX512_FMA`，30 条指令。上游文件 `server/internal/calc/euclidean_amd64.s`。

原名以下划线开头，沿用的 Go 入口通过 `load__euclideanDistance32_AVX512_FMA_amd64.s` 引入该文件。

projects/monetr/monetr/src/server/internal/calc/euclidean_amd64.go:36,39,42,45、projects/monetr/monetr/src/server/internal/calc/euclidean.go:55，EuclideanDistance32 调用同一函数变量 euclideanImplementation32，包初始化时按 CPU 特性选择同签名实现。

## `__euclideanDistance32_AVX_FMA`

[第一轮切片、配置及关联测试](../../archive/amd64/__euclideanDistance32_AVX_FMA/v_8861114b4f632c76/) · [来源元数据](../../archive/amd64/__euclideanDistance32_AVX_FMA/v_8861114b4f632c76/meta.json)

原始签名 `func([]float32,[]float32)(float32)`，归档平台 `linux`。后续建议为优先静态评估。

monetr/monetr

AMD64 符号 `__euclideanDistance32_AVX_FMA`，25 条指令。上游文件 `server/internal/calc/euclidean_amd64.s`。

原名以下划线开头，沿用的 Go 入口通过 `load__euclideanDistance32_AVX_FMA_amd64.s` 引入该文件。

projects/monetr/monetr/src/server/internal/calc/euclidean_amd64.go:36,39,42,45、projects/monetr/monetr/src/server/internal/calc/euclidean.go:55，EuclideanDistance32 调用同一函数变量 euclideanImplementation32，包初始化时按 CPU 特性选择同签名实现。
