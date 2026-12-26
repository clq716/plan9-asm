# `convertGray`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `imagecodec` | [convertGray_amd64.s](convertGray_amd64.s) | [convertGray_arm64.s](convertGray_arm64.s) | 未标注 | 否 | 仅源码 |

## `convertGray`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/convertGray/v_dc71d3a1b56bce5e/) · [来源元数据](../../archive/amd64_arm64/convertGray/v_dc71d3a1b56bce5e/meta.json)

原始签名 `func(*float64,*byte,int)()`，归档平台 `linux`。后续建议为优先静态评估。

Mag1cFall/AIStudio2API

AMD64 符号 `convertGray`，16 条指令。上游文件 `internal/imagecodec/kernels_amd64.s`。

ARM64 符号 `convertGray`，14 条指令。上游文件 `internal/imagecodec/kernels_arm64.s`。
