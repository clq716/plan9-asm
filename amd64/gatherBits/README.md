# `gatherBits`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `sparse` | [gatherBitsAVX2_amd64.s](gatherBitsAVX2_amd64.s) | 无 | AVX2 | 否 | 函数组 |
| [`当前目录`](./) | `sparse` | [gatherBitsDefault_amd64.s](gatherBitsDefault_amd64.s) | 无 | Default | 否 | 函数组 |

## `gatherBitsAVX2`

[第一轮切片、配置及关联测试](../../archive/amd64/gatherBitsAVX2/v_d0bfbba63b71fa7a/) · [来源元数据](../../archive/amd64/gatherBitsAVX2/v_d0bfbba63b71fa7a/meta.json)

原始签名 `func([]byte,Uint8Array)()`，归档平台 `linux`。后续建议为优先静态评估。

parquet-go/parquet-go

AMD64 符号 `gatherBitsAVX2`，21 条指令。上游文件 `sparse/gather_amd64.s`。

projects/parquet-go/parquet-go/src/sparse/gather_amd64.go:20,21,23，gatherBits 以相同实参调用同签名实现，AVX2 需要满足 src.off >= 4，否则同一位收集任务使用默认实现。

## `gatherBitsDefault`

[第一轮切片、配置及关联测试](../../archive/amd64/gatherBitsDefault/v_f619f3ae92a7a464/) · [来源元数据](../../archive/amd64/gatherBitsDefault/v_f619f3ae92a7a464/meta.json)

原始签名 `func([]byte,Uint8Array)()`，归档平台 `linux`。后续建议为优先静态评估。

parquet-go/parquet-go

AMD64 符号 `gatherBitsDefault`，45 条指令。上游文件 `sparse/gather_scalar_amd64.s`。

projects/parquet-go/parquet-go/src/sparse/gather_amd64.go:20,21,23，gatherBits 以相同实参调用同签名实现，AVX2 需要满足 src.off >= 4，否则同一位收集任务使用默认实现。
