# `gfpSqr`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，1 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `bn256` | [gfpSqr_amd64.s](gfpSqr_amd64.s) | [gfpSqr_arm64.s](gfpSqr_arm64.s) | 未标注 | 是 | 独立版本 |

## `gfpSqr`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/gfpSqr/v_a20d54e4b25656df/) · [来源元数据](../../archive/amd64_arm64/gfpSqr/v_a20d54e4b25656df/meta.json)

原始签名 `func(*gfP,*gfP,int)()`，归档平台 `linux`。后续建议为优先静态评估。

emmansun/gmsm

AMD64 符号 `gfpSqr`，346 条指令。上游文件 `internal/sm9/bn256/gfp_amd64.s`。

ARM64 符号 `gfpSqr`，144 条指令。上游文件 `internal/sm9/bn256/gfp_arm64.s`。
