# `mix32`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `guard` | [mix32_amd64.s](mix32_amd64.s) | [mix32_arm64.s](mix32_arm64.s) | 未标注 | 否 | 函数组 |

## `mix32`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/mix32/v_f9d5af45c744aac9/) · [来源元数据](../../archive/amd64_arm64/mix32/v_f9d5af45c744aac9/meta.json)

原始签名 `func(*float32,*float32,*float32,int)()`，归档平台 `linux`。后续建议为优先静态评估。

yetone/magpie

AMD64 符号 `mix32`，53 条指令。上游文件 `internal/pii/guard/kernel_amd64.s`。

ARM64 符号 `mix32`，24 条指令。上游文件 `internal/pii/guard/kernel_arm64.s`。
