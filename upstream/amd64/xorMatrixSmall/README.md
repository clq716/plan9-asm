# `xorMatrixSmall`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `xor` | [matrixAVX2small_amd64.s](matrixAVX2small_amd64.s) | 无 | AVX2 | 否 | 仅源码 |
| [`当前目录`](./) | `xor` | [matrixSSE2small_amd64.s](matrixSSE2small_amd64.s) | 无 | SSE2 | 否 | 仅源码 |

## `matrixAVX2small`

[第一轮切片、配置及关联测试](../../archive/amd64/matrixAVX2small/v_f3b02cd157e53d54/) · [来源元数据](../../archive/amd64/matrixAVX2small/v_f3b02cd157e53d54/meta.json)

原始签名 `func([]byte,[][]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

Golangltd/codeclass

AMD64 符号 `matrixAVX2small`，80 条指令。上游文件 `Go语言贪吃蛇/最新课节--课程代码/vender/src/github.com/templexxx/xor/avx2_amd64.s`、`第一季 从零开始写游戏服务器 第二期/最新课节--课程代码/vender/src/github.com/templexxx/xor/avx2_amd64.s`。

projects/Golangltd/codeclass/src/Go语言贪吃蛇/最新课节--课程代码/vender/src/github.com/templexxx/xor/xor_amd64.go:10,53,66,67,75,76，xorMatrix 根据 CPU 选择同一操作的 Small 路径。

## `matrixSSE2small`

[第一轮切片、配置及关联测试](../../archive/amd64/matrixSSE2small/v_f496dec19f2c8e35/) · [来源元数据](../../archive/amd64/matrixSSE2small/v_f496dec19f2c8e35/meta.json)

原始签名 `func([]byte,[][]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

Golangltd/codeclass

AMD64 符号 `matrixSSE2small`，79 条指令。上游文件 `Go语言贪吃蛇/最新课节--课程代码/vender/src/github.com/templexxx/xor/sse2_amd64.s`、`第一季 从零开始写游戏服务器 第二期/最新课节--课程代码/vender/src/github.com/templexxx/xor/sse2_amd64.s`。

projects/Golangltd/codeclass/src/Go语言贪吃蛇/最新课节--课程代码/vender/src/github.com/templexxx/xor/xor_amd64.go:10,53,66,67,75,76，xorMatrix 根据 CPU 选择同一操作的 Small 路径。
