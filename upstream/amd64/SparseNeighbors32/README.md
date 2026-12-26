# `SparseNeighbors32`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 3 个实现，3 个关联原始直接测试或基准。构建标签修复后，3 个实现均在 shanghai 上通过功能测试并产出基准。见[正式复测结果](../../../reports/build-tags-20261222-1429/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `calc` | [__sparseNeighbors32_AVX_amd64.s](__sparseNeighbors32_AVX_amd64.s) | 无 | AVX | 是 | 函数组 |
| [`当前目录`](./) | `calc` | [__sparseNeighbors32_AVX512_amd64.s](__sparseNeighbors32_AVX512_amd64.s) | 无 | AVX512 | 是 | 函数组 |
| [`当前目录`](./) | `calc` | [__sparseNeighbors32_AVX512VL_amd64.s](__sparseNeighbors32_AVX512VL_amd64.s) | 无 | AVX512VL | 是 | 函数组 |

## `__sparseNeighbors32_AVX`

[第一轮切片、配置及关联测试](../../archive/amd64/__sparseNeighbors32_AVX/v_37f4f91f03f2c87c/) · [来源元数据](../../archive/amd64/__sparseNeighbors32_AVX/v_37f4f91f03f2c87c/meta.json)

原始签名 `func([]float32,uint64,float32,float32,[]uint64,[]float32,[]int32,[]int32,[]float32,[]int32)(int)`，归档平台 `linux`。后续建议为优先静态评估。

monetr/monetr

AMD64 符号 `__sparseNeighbors32_AVX`，121 条指令。上游文件 `server/internal/calc/sparse_neighbors_amd64.s`。

原名以下划线开头，沿用的 Go 入口通过 `load__sparseNeighbors32_AVX_amd64.s` 引入该文件。

projects/monetr/monetr/src/server/internal/calc/sparse_neighbors_amd64.go:52,54,56、projects/monetr/monetr/src/server/internal/calc/sparse_neighbors.go:85，SparseNeighbors32 调用同一函数变量 sparseNeighborsImplementation32，包初始化时按 CPU 特性选择同签名实现。

## `__sparseNeighbors32_AVX512`

[第一轮切片、配置及关联测试](../../archive/amd64/__sparseNeighbors32_AVX512/v_3f5d61cca36c3c46/) · [来源元数据](../../archive/amd64/__sparseNeighbors32_AVX512/v_3f5d61cca36c3c46/meta.json)

原始签名 `func([]float32,uint64,float32,float32,[]uint64,[]float32,[]int32,[]int32,[]float32,[]int32)(int)`，归档平台 `linux`。后续建议为优先静态评估。

monetr/monetr

AMD64 符号 `__sparseNeighbors32_AVX512`，116 条指令。上游文件 `server/internal/calc/sparse_neighbors_amd64.s`。

原名以下划线开头，沿用的 Go 入口通过 `load__sparseNeighbors32_AVX512_amd64.s` 引入该文件。

projects/monetr/monetr/src/server/internal/calc/sparse_neighbors_amd64.go:52,54,56、projects/monetr/monetr/src/server/internal/calc/sparse_neighbors.go:85，SparseNeighbors32 调用同一函数变量 sparseNeighborsImplementation32，包初始化时按 CPU 特性选择同签名实现。

## `__sparseNeighbors32_AVX512VL`

[第一轮切片、配置及关联测试](../../archive/amd64/__sparseNeighbors32_AVX512VL/v_c9b7041c72a222ac/) · [来源元数据](../../archive/amd64/__sparseNeighbors32_AVX512VL/v_c9b7041c72a222ac/meta.json)

原始签名 `func([]float32,uint64,float32,float32,[]uint64,[]float32,[]int32,[]int32,[]float32,[]int32)(int)`，归档平台 `linux`。后续建议为优先静态评估。

monetr/monetr

AMD64 符号 `__sparseNeighbors32_AVX512VL`，117 条指令。上游文件 `server/internal/calc/sparse_neighbors_amd64.s`。

原名以下划线开头，沿用的 Go 入口通过 `load__sparseNeighbors32_AVX512VL_amd64.s` 引入该文件。

projects/monetr/monetr/src/server/internal/calc/sparse_neighbors_amd64.go:52,54,56、projects/monetr/monetr/src/server/internal/calc/sparse_neighbors.go:85，SparseNeighbors32 调用同一函数变量 sparseNeighborsImplementation32，包初始化时按 CPU 特性选择同签名实现。
