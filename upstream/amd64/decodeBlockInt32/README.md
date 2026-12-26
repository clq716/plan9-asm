# `decodeBlockInt32`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，2 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `delta` | [decodeBlockInt32AVX2_amd64.s](decodeBlockInt32AVX2_amd64.s) | 无 | AVX2 | 是 | 函数组 |
| [`当前目录`](./) | `delta` | [decodeBlockInt32Default_amd64.s](decodeBlockInt32Default_amd64.s) | 无 | Default | 是 | 函数组 |

## `decodeBlockInt32AVX2`

[第一轮切片、配置及关联测试](../../archive/amd64/decodeBlockInt32AVX2/v_ddc93cbda943593f/) · [来源元数据](../../archive/amd64/decodeBlockInt32AVX2/v_ddc93cbda943593f/meta.json)

原始签名 `func([]int32,int32,int32)(int32)`，归档平台 `linux`。后续建议为优先静态评估。

parquet-go/parquet-go

AMD64 符号 `decodeBlockInt32AVX2`，44 条指令。上游文件 `encoding/delta/binary_packed_amd64.s`。

projects/parquet-go/parquet-go/src/encoding/delta/binary_packed_amd64.go:203,204,206，decodeBlockInt32 以相同实参调用同签名实现，按 HasAVX2 选择实现。

## `decodeBlockInt32Default`

[第一轮切片、配置及关联测试](../../archive/amd64/decodeBlockInt32Default/v_e723e743cf0accce/) · [来源元数据](../../archive/amd64/decodeBlockInt32Default/v_e723e743cf0accce/meta.json)

原始签名 `func([]int32,int32,int32)(int32)`，归档平台 `linux`。后续建议为优先静态评估。

parquet-go/parquet-go

AMD64 符号 `decodeBlockInt32Default`，15 条指令。上游文件 `encoding/delta/binary_packed_amd64.s`。

projects/parquet-go/parquet-go/src/encoding/delta/binary_packed_amd64.go:203,204,206，decodeBlockInt32 以相同实参调用同签名实现，按 HasAVX2 选择实现。
