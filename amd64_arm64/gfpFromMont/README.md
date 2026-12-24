# `gfpFromMont`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，1 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `bn256` | [gfpFromMont_amd64.s](gfpFromMont_amd64.s) | [gfpFromMont_arm64.s](gfpFromMont_arm64.s) | 未标注 | 是 | 独立版本 |

## `gfpFromMont`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/gfpFromMont/v_fdf9d70ecfe716ed/) · [来源元数据](../../archive/amd64_arm64/gfpFromMont/v_fdf9d70ecfe716ed/meta.json)

原始签名 `func(*gfP,*gfP)()`，归档平台 `linux`。后续建议为优先静态评估。

emmansun/gmsm

AMD64 符号 `gfpFromMont`，140 条指令。上游文件 `internal/sm9/bn256/gfp_cmn_amd64.s`。

ARM64 符号 `gfpFromMont`，90 条指令。上游文件 `internal/sm9/bn256/gfp_arm64.s`。
