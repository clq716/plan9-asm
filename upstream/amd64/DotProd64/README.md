# `DotProd64`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `matfuncs` | [DotProdAVX64_amd64.s](DotProdAVX64_amd64.s) | 无 | AVX | 否 | 函数组 |
| [`当前目录`](./) | `matfuncs` | [DotProdSSE64_amd64.s](DotProdSSE64_amd64.s) | 无 | SSE | 否 | 函数组 |

## `DotProdAVX64`

[第一轮切片、配置及关联测试](../../archive/amd64/DotProdAVX64/v_c98fb9b498446968/) · [来源元数据](../../archive/amd64/DotProdAVX64/v_c98fb9b498446968/meta.json)

原始签名 `func([]float64,[]float64)(float64)`，归档平台 `linux`。后续建议为优先静态评估。

nlpodyssey/spago

AMD64 符号 `DotProdAVX64`，98 条指令。上游文件 `mat/internal/matfuncs/dotprod_amd64.s`。

projects/nlpodyssey/spago/src/mat/internal/matfuncs/dotprod_amd64.go:11,17、第 28 行，DotProd64 调用同一函数变量 dotProd64，包初始化时按 CPU 特性选择同签名实现。

## `DotProdSSE64`

[第一轮切片、配置及关联测试](../../archive/amd64/DotProdSSE64/v_34c94cdebbfe5e12/) · [来源元数据](../../archive/amd64/DotProdSSE64/v_34c94cdebbfe5e12/meta.json)

原始签名 `func([]float64,[]float64)(float64)`，归档平台 `linux`。后续建议为优先静态评估。

nlpodyssey/spago

AMD64 符号 `DotProdSSE64`，134 条指令。上游文件 `mat/internal/matfuncs/dotprod_amd64.s`。

projects/nlpodyssey/spago/src/mat/internal/matfuncs/dotprod_amd64.go:11,17、第 28 行，DotProd64 调用同一函数变量 dotProd64，包初始化时按 CPU 特性选择同签名实现。
