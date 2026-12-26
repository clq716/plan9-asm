# `__sparseDot32Scalar_AVX`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 1 个实现，1 个关联原始直接测试或基准。构建标签修复后，1 个实现均在 shanghai 上通过功能测试并产出基准。见[正式复测结果](../../../reports/build-tags-20261222-1429/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `calc` | [__sparseDot32Scalar_AVX_amd64.s](__sparseDot32Scalar_AVX_amd64.s) | 无 | 未标注 | 是 | 函数组 |

## `__sparseDot32Scalar_AVX`

[第一轮切片、配置及关联测试](../../archive/amd64/__sparseDot32Scalar_AVX/v_e07fd130259263b0/) · [来源元数据](../../archive/amd64/__sparseDot32Scalar_AVX/v_e07fd130259263b0/meta.json)

原始签名 `func(*float32,int,*int32,*float32,int)(float32)`，归档平台 `linux`。后续建议为优先静态评估。

monetr/monetr

AMD64 符号 `__sparseDot32Scalar_AVX`，31 条指令。上游文件 `server/internal/calc/sparse_amd64.s`。

原名以下划线开头，沿用的 Go 入口通过 `load__sparseDot32Scalar_AVX_amd64.s` 引入该文件。
