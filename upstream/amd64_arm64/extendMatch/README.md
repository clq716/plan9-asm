# `extendMatch`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，1 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `snappy` | [extendMatch_amd64.s](extendMatch_amd64.s) | [extendMatch_arm64.s](extendMatch_arm64.s) | 未标注 | 是 | 函数组 |

## `extendMatch`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/extendMatch/v_e4b21ce970881a36/) · [来源元数据](../../archive/amd64_arm64/extendMatch/v_e4b21ce970881a36/meta.json)

原始签名 `func([]byte,int,int)(int)`，归档平台 `linux`。后续建议为优先静态评估。

ccfos/huatuo, golang/snappy

AMD64 符号 `extendMatch`，37 条指令。上游文件 `encode_amd64.s`、`vendor/github.com/golang/snappy/encode_amd64.s`。

ARM64 符号 `extendMatch`，37 条指令。上游文件 `encode_arm64.s`、`vendor/github.com/golang/snappy/encode_arm64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，Golangltd/codeclass, piotrnar/gocoin，原包 `snappy`，原实现 `v_39f907b52fa8f234`。
