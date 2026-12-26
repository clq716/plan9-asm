# `galMulSliceXor`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `reedsolomon` | [galMulAVX2Xor_amd64.s](galMulAVX2Xor_amd64.s) | 无 | AVX2 | 否 | 仅源码 |
| [`当前目录`](./) | `reedsolomon` | [galMulSSSE3Xor_amd64.s](galMulSSSE3Xor_amd64.s) | 无 | SSSE3 | 否 | 仅源码 |

## `galMulAVX2Xor`

[第一轮切片、配置及关联测试](../../archive/amd64/galMulAVX2Xor/v_396a2ae88521c70a/) · [来源元数据](../../archive/amd64/galMulAVX2Xor/v_396a2ae88521c70a/meta.json)

原始签名 `func([]byte,[]byte,[]byte,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

Golangltd/codeclass

AMD64 符号 `galMulAVX2Xor`，31 条指令。上游文件 `Go语言贪吃蛇/最新课节--课程代码/vender/src/github.com/klauspost/reedsolomon/galois_amd64.s`、`第一季 从零开始写游戏服务器 第二期/最新课节--课程代码/vender/src/github.com/klauspost/reedsolomon/galois_amd64.s`。

projects/Golangltd/codeclass/src/Go语言贪吃蛇/最新课节--课程代码/vender/src/github.com/klauspost/reedsolomon/galois_amd64.go:62,63,65,66，galMulSliceXor 以相同实参调用同签名实现，按 avx2 和 ssse3 选择，覆盖与异或累加单独归组。

## `galMulSSSE3Xor`

[第一轮切片、配置及关联测试](../../archive/amd64/galMulSSSE3Xor/v_ff6c38c9f7001465/) · [来源元数据](../../archive/amd64/galMulSSSE3Xor/v_ff6c38c9f7001465/meta.json)

原始签名 `func([]byte,[]byte,[]byte,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

Golangltd/codeclass

AMD64 符号 `galMulSSSE3Xor`，57 条指令。上游文件 `Go语言贪吃蛇/最新课节--课程代码/vender/src/github.com/klauspost/reedsolomon/galois_amd64.s`、`第一季 从零开始写游戏服务器 第二期/最新课节--课程代码/vender/src/github.com/klauspost/reedsolomon/galois_amd64.s`。

projects/Golangltd/codeclass/src/Go语言贪吃蛇/最新课节--课程代码/vender/src/github.com/klauspost/reedsolomon/galois_amd64.go:62,63,65,66，galMulSliceXor 以相同实参调用同签名实现，按 avx2 和 ssse3 选择，覆盖与异或累加单独归组。
