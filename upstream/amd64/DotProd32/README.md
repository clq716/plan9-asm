# `DotProd32`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `matfuncs` | [DotProdAVX32_amd64.s](DotProdAVX32_amd64.s) | 无 | AVX | 否 | 函数组 |
| [`当前目录`](./) | `matfuncs` | [DotProdSSE32_amd64.s](DotProdSSE32_amd64.s) | 无 | SSE | 否 | 函数组 |

## `DotProdAVX32`

[第一轮切片、配置及关联测试](../../archive/amd64/DotProdAVX32/v_4e7bb1ebb40dc035/) · [来源元数据](../../archive/amd64/DotProdAVX32/v_4e7bb1ebb40dc035/meta.json)

原始签名 `func([]float32,[]float32)(float32)`，归档平台 `linux`。后续建议为优先静态评估。

nlpodyssey/spago

AMD64 符号 `DotProdAVX32`，99 条指令。上游文件 `mat/internal/matfuncs/dotprod_amd64.s`。

projects/nlpodyssey/spago/src/mat/internal/matfuncs/dotprod_amd64.go:10,16、第 23 行，DotProd32 调用同一函数变量 dotProd32，包初始化时按 CPU 特性选择同签名实现。

## `DotProdSSE32`

[第一轮切片、配置及关联测试](../../archive/amd64/DotProdSSE32/v_c78932222651d870/) · [来源元数据](../../archive/amd64/DotProdSSE32/v_c78932222651d870/meta.json)

原始签名 `func([]float32,[]float32)(float32)`，归档平台 `linux`。后续建议为优先静态评估。

nlpodyssey/spago

AMD64 符号 `DotProdSSE32`，141 条指令。上游文件 `mat/internal/matfuncs/dotprod_amd64.s`。

projects/nlpodyssey/spago/src/mat/internal/matfuncs/dotprod_amd64.go:10,16、第 23 行，DotProd32 调用同一函数变量 dotProd32，包初始化时按 CPU 特性选择同签名实现。
