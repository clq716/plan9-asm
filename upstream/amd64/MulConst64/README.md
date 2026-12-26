# `MulConst64`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `matfuncs` | [MulConstAVX64_amd64.s](MulConstAVX64_amd64.s) | 无 | AVX | 否 | 函数组 |
| [`当前目录`](./) | `matfuncs` | [MulConstSSE64_amd64.s](MulConstSSE64_amd64.s) | 无 | SSE | 否 | 函数组 |

## `MulConstAVX64`

[第一轮切片、配置及关联测试](../../archive/amd64/MulConstAVX64/v_e18525564a3c2448/) · [来源元数据](../../archive/amd64/MulConstAVX64/v_e18525564a3c2448/meta.json)

原始签名 `func(float64,[]float64,[]float64)()`，归档平台 `linux`。后续建议为优先静态评估。

nlpodyssey/spago

AMD64 符号 `MulConstAVX64`，93 条指令。上游文件 `mat/internal/matfuncs/mulconst_amd64.s`。

projects/nlpodyssey/spago/src/mat/internal/matfuncs/mulconst_amd64.go:11,17、第 28 行，MulConst64 调用同一函数变量 mulConst64，包初始化时按 CPU 特性选择同签名实现。

## `MulConstSSE64`

[第一轮切片、配置及关联测试](../../archive/amd64/MulConstSSE64/v_511436c4618ddfa2/) · [来源元数据](../../archive/amd64/MulConstSSE64/v_511436c4618ddfa2/meta.json)

原始签名 `func(float64,[]float64,[]float64)()`，归档平台 `linux`。后续建议为优先静态评估。

nlpodyssey/spago

AMD64 符号 `MulConstSSE64`，120 条指令。上游文件 `mat/internal/matfuncs/mulconst_amd64.s`。

projects/nlpodyssey/spago/src/mat/internal/matfuncs/mulconst_amd64.go:11,17、第 28 行，MulConst64 调用同一函数变量 mulConst64，包初始化时按 CPU 特性选择同签名实现。
