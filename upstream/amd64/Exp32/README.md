# `Exp32`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `matfuncs` | [ExpAVX32_amd64.s](ExpAVX32_amd64.s) | 无 | AVX | 否 | 函数组 |
| [`当前目录`](./) | `matfuncs` | [ExpSSE32_amd64.s](ExpSSE32_amd64.s) | 无 | SSE | 否 | 函数组 |

## `ExpAVX32`

[第一轮切片、配置及关联测试](../../archive/amd64/ExpAVX32/v_25dbad8350af1fad/) · [来源元数据](../../archive/amd64/ExpAVX32/v_25dbad8350af1fad/meta.json)

原始签名 `func([]float32,[]float32)()`，归档平台 `linux`。后续建议为优先静态评估。

nlpodyssey/spago

AMD64 符号 `ExpAVX32`，48 条指令。上游文件 `mat/internal/matfuncs/exp_amd64.s`。

projects/nlpodyssey/spago/src/mat/internal/matfuncs/exp_amd64.go:15,19,33，Exp32 以相同实参调用同签名实现，hasAVX2 决定向量分支，每次分别处理 8 或 4 个元素。

## `ExpSSE32`

[第一轮切片、配置及关联测试](../../archive/amd64/ExpSSE32/v_ba9eca6cbec51939/) · [来源元数据](../../archive/amd64/ExpSSE32/v_ba9eca6cbec51939/meta.json)

原始签名 `func([]float32,[]float32)()`，归档平台 `linux`。后续建议为优先静态评估。

nlpodyssey/spago

AMD64 符号 `ExpSSE32`，43 条指令。上游文件 `mat/internal/matfuncs/exp_amd64.s`。

projects/nlpodyssey/spago/src/mat/internal/matfuncs/exp_amd64.go:15,19,33，Exp32 以相同实参调用同签名实现，hasAVX2 决定向量分支，每次分别处理 8 或 4 个元素。
