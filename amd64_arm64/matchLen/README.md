# `matchLen`

[第二轮首页](../../README.md) · [完整索引](../../index.csv) · [另一分类中的同名目录](../../amd64/matchLen/README.md)

分类 `amd64_arm64`，共 1 个实现，1 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `s2` | [matchLen_amd64.s](matchLen_amd64.s) | [matchLen_arm64.s](matchLen_arm64.s) | 未标注 | 是 | 函数组 |

## `matchLen`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/matchLen/v_df8fbe45f92281bf/) · [来源元数据](../../archive/amd64_arm64/matchLen/v_df8fbe45f92281bf/meta.json)

原始签名 `func([]byte,[]byte)(int)`，归档平台 `linux`。后续建议为优先静态评估。

klauspost/compress

AMD64 符号 `matchLen`，53 条指令。上游文件 `s2/encodeblock_amd64.s`。

ARM64 符号 `matchLen`，83 条指令。上游文件 `s2/encodeblock_arm64.s`。
