# `combinedBoundsInt64`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `parquet` | [combinedBoundsInt64_amd64.s](combinedBoundsInt64_amd64.s) | 无 | Default | 否 | 仅源码 |
| [`当前目录`](./) | `parquet` | [combinedBoundsInt64AVX512_amd64.s](combinedBoundsInt64AVX512_amd64.s) | 无 | AVX512 | 否 | 仅源码 |

## `combinedBoundsInt64`

[第一轮切片、配置及关联测试](../../archive/amd64/combinedBoundsInt64/v_48afab931e5a0b7b/) · [来源元数据](../../archive/amd64/combinedBoundsInt64/v_48afab931e5a0b7b/meta.json)

原始签名 `func([]int64)(int64,int64)`，归档平台 `linux`。后续建议为优先静态评估。

parquet-go/parquet-go

AMD64 符号 `combinedBoundsInt64`，61 条指令。上游文件 `page_bounds_amd64.s`。

projects/parquet-go/parquet-go/src/page_bounds_amd64.go:52，同一个 Go 调用点根据向量能力选用不同版本。

## `combinedBoundsInt64AVX512`

[第一轮切片、配置及关联测试](../../archive/amd64/combinedBoundsInt64AVX512/v_d66fc7160b0249a0/) · [来源元数据](../../archive/amd64/combinedBoundsInt64AVX512/v_d66fc7160b0249a0/meta.json)

原始签名 `func([]int64)(int64,int64)`，归档平台 `linux`。后续建议为优先静态评估。

parquet-go/parquet-go

AMD64 符号 `combinedBoundsInt64AVX512`，61 条指令。上游文件 `page_bounds_amd64.s`。

projects/parquet-go/parquet-go/src/page_bounds_amd64.go:55，同一个 Go 调用点根据向量能力选用不同版本。
