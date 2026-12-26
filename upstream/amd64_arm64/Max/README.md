# `Max`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，1 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `math` | [Max_amd64.s](Max_amd64.s) | [Max_arm64.s](Max_arm64.s) | 未标注 | 是 | 函数组 |

## `Max`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/Max/v_9dd7c7ab8c5530f1/) · [来源元数据](../../archive/amd64_arm64/Max/v_9dd7c7ab8c5530f1/meta.json)

原始签名 `func(float64,float64)(float64)`，归档平台 `linux`。后续建议为优先静态评估。

mit-pdos/biscuit, seccome/Ehoney, zboya/golang_runtime_reading

AMD64 符号 `Max`，34 条指令。上游文件 `src/math/dim_amd64.s`、`tool/go/src/math/dim_amd64.s`。

ARM64 符号 `Max`，14 条指令。上游文件 `src/math/dim_arm64.s`、`tool/go/src/math/dim_arm64.s`。
