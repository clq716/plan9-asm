# `emitCopy`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 2 个实现，2 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_snappy_and_huatuo`](linux_snappy_and_huatuo/) | `snappy` | [emitCopy_amd64.s](linux_snappy_and_huatuo/emitCopy_amd64.s) | [emitCopy_arm64.s](linux_snappy_and_huatuo/emitCopy_arm64.s) | 未标注 | 是 | 函数组 |
| [`linux_compress_s2`](linux_compress_s2/) | `s2` | [emitCopy_amd64.s](linux_compress_s2/emitCopy_amd64.s) | [emitCopy_arm64.s](linux_compress_s2/emitCopy_arm64.s) | 未标注 | 是 | 函数组 |

## `linux_snappy_and_huatuo` · `emitCopy`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/emitCopy/v_b361f743d0e14bf6/) · [来源元数据](../../archive/amd64_arm64/emitCopy/v_b361f743d0e14bf6/meta.json)

原始签名 `func([]byte,int,int)(int)`，归档平台 `linux`。后续建议为优先静态评估。

ccfos/huatuo, golang/snappy

AMD64 符号 `emitCopy`，42 条指令。上游文件 `encode_amd64.s`、`vendor/github.com/golang/snappy/encode_amd64.s`。

ARM64 符号 `emitCopy`，46 条指令。上游文件 `encode_arm64.s`、`vendor/github.com/golang/snappy/encode_arm64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，Golangltd/codeclass, piotrnar/gocoin，原包 `snappy`，原实现 `v_dc7b3d2db741c4cb`。

## `linux_compress_s2` · `emitCopy`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/emitCopy/v_cd17d297ba76460f/) · [来源元数据](../../archive/amd64_arm64/emitCopy/v_cd17d297ba76460f/meta.json)

原始签名 `func([]byte,int,int)(int)`，归档平台 `linux`。后续建议为优先静态评估。

klauspost/compress

AMD64 符号 `emitCopy`，239 条指令。上游文件 `s2/encodeblock_amd64.s`。

ARM64 符号 `emitCopy`，285 条指令。上游文件 `s2/encodeblock_arm64.s`。
