# `buildDtable_asm`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 3 个实现，0 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_buildah_and_2_more`](linux_buildah_and_2_more/) | `zstd` | [buildDtable_asm_amd64.s](linux_buildah_and_2_more/buildDtable_asm_amd64.s) | [buildDtable_asm_arm64.s](linux_buildah_and_2_more/buildDtable_asm_arm64.s) | 未标注 | 否 | 仅源码 |
| [`linux_buildkit_and_2_more`](linux_buildkit_and_2_more/) | `zstd` | [buildDtable_asm_amd64.s](linux_buildkit_and_2_more/buildDtable_asm_amd64.s) | [buildDtable_asm_arm64.s](linux_buildkit_and_2_more/buildDtable_asm_arm64.s) | 未标注 | 否 | 仅源码 |
| [`linux_compress`](linux_compress/) | `zstd` | [buildDtable_asm_amd64.s](linux_compress/buildDtable_asm_amd64.s) | [buildDtable_asm_arm64.s](linux_compress/buildDtable_asm_arm64.s) | 未标注 | 否 | 仅源码 |

## `linux_buildah_and_2_more` · `buildDtable_asm`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/buildDtable_asm/v_0fec5206bdc4f419/) · [来源元数据](../../archive/amd64_arm64/buildDtable_asm/v_0fec5206bdc4f419/meta.json)

原始签名 `func(*fseDecoder,*buildDtableAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core, podman-container-tools/buildah, skycoin/skycoin

AMD64 符号 `buildDtable_asm`，91 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/fse_decoder_amd64.s`。

ARM64 符号 `buildDtable_asm`，106 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/fse_decoder_arm64.s`。

## `linux_buildkit_and_2_more` · `buildDtable_asm`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/buildDtable_asm/v_82893dbc2b805b41/) · [来源元数据](../../archive/amd64_arm64/buildDtable_asm/v_82893dbc2b805b41/meta.json)

原始签名 `func(*fseDecoder,*buildDtableAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

moby/buildkit, neuvector/neuvector, u-root/u-root

AMD64 符号 `buildDtable_asm`，85 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/fse_decoder_amd64.s`。

ARM64 符号 `buildDtable_asm`，102 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/fse_decoder_arm64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，ccfos/huatuo，原包 `zstd`，原实现 `v_40ceb9c913e7ed48`。

## `linux_compress` · `buildDtable_asm`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/buildDtable_asm/v_da949723c9d6cec5/) · [来源元数据](../../archive/amd64_arm64/buildDtable_asm/v_da949723c9d6cec5/meta.json)

原始签名 `func(*fseDecoder,*buildDtableAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

klauspost/compress

AMD64 符号 `buildDtable_asm`，82 条指令。上游文件 `zstd/fse_decoder_amd64.s`。

ARM64 符号 `buildDtable_asm`，94 条指令。上游文件 `zstd/fse_decoder_arm64.s`。
