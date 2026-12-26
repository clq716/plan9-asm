# `encodeInt32IndexEqual8Contiguous`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `rle` | [encodeInt32IndexEqual8ContiguousAVX2_amd64.s](encodeInt32IndexEqual8ContiguousAVX2_amd64.s) | 无 | AVX2 | 否 | 仅源码 |
| [`当前目录`](./) | `rle` | [encodeInt32IndexEqual8ContiguousSSE_amd64.s](encodeInt32IndexEqual8ContiguousSSE_amd64.s) | 无 | SSE | 否 | 仅源码 |

## `encodeInt32IndexEqual8ContiguousAVX2`

[第一轮切片、配置及关联测试](../../archive/amd64/encodeInt32IndexEqual8ContiguousAVX2/v_417d3740700e5da7/) · [来源元数据](../../archive/amd64/encodeInt32IndexEqual8ContiguousAVX2/v_417d3740700e5da7/meta.json)

原始签名 `func([][8]int32)(int)`，归档平台 `linux`。后续建议为优先静态评估。

parquet-go/parquet-go

AMD64 符号 `encodeInt32IndexEqual8ContiguousAVX2`，18 条指令。上游文件 `encoding/rle/rle_amd64.s`。

projects/parquet-go/parquet-go/src/encoding/rle/rle_amd64.go:10,18,19,22，init 按 HasAVX2 将同签名函数赋给 encodeInt32IndexEqual8Contiguous。

## `encodeInt32IndexEqual8ContiguousSSE`

[第一轮切片、配置及关联测试](../../archive/amd64/encodeInt32IndexEqual8ContiguousSSE/v_867524d335f96495/) · [来源元数据](../../archive/amd64/encodeInt32IndexEqual8ContiguousSSE/v_867524d335f96495/meta.json)

原始签名 `func([][8]int32)(int)`，归档平台 `linux`。后续建议为优先静态评估。

parquet-go/parquet-go

AMD64 符号 `encodeInt32IndexEqual8ContiguousSSE`，21 条指令。上游文件 `encoding/rle/rle_amd64.s`。

projects/parquet-go/parquet-go/src/encoding/rle/rle_amd64.go:10,18,19,22，init 按 HasAVX2 将同签名函数赋给 encodeInt32IndexEqual8Contiguous。
