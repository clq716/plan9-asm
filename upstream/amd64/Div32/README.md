# `Div32`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `matfuncs` | [DivAVX32_amd64.s](DivAVX32_amd64.s) | 无 | AVX | 否 | 函数组 |
| [`当前目录`](./) | `matfuncs` | [DivSSE32_amd64.s](DivSSE32_amd64.s) | 无 | SSE | 否 | 函数组 |

## `DivAVX32`

[第一轮切片、配置及关联测试](../../archive/amd64/DivAVX32/v_8810e2f9e7812f70/) · [来源元数据](../../archive/amd64/DivAVX32/v_8810e2f9e7812f70/meta.json)

原始签名 `func([]float32,[]float32,[]float32)()`，归档平台 `linux`。后续建议为优先静态评估。

nlpodyssey/spago

AMD64 符号 `DivAVX32`，80 条指令。上游文件 `mat/internal/matfuncs/div_amd64.s`。

projects/nlpodyssey/spago/src/mat/internal/matfuncs/div_amd64.go:10,16、第 23 行，Div32 调用同一函数变量 div32，包初始化时按 CPU 特性选择同签名实现。

## `DivSSE32`

[第一轮切片、配置及关联测试](../../archive/amd64/DivSSE32/v_99f296210feef15e/) · [来源元数据](../../archive/amd64/DivSSE32/v_99f296210feef15e/meta.json)

原始签名 `func([]float32,[]float32,[]float32)()`，归档平台 `linux`。后续建议为优先静态评估。

nlpodyssey/spago

AMD64 符号 `DivSSE32`，98 条指令。上游文件 `mat/internal/matfuncs/div_amd64.s`。

projects/nlpodyssey/spago/src/mat/internal/matfuncs/div_amd64.go:10,16、第 23 行，Div32 调用同一函数变量 div32，包初始化时按 CPU 特性选择同签名实现。
