# `writeBlocks`

[第二轮首页](../../README.md) · [完整索引](../../index.csv) · [另一分类中的同名目录](../../amd64_arm64/writeBlocks/README.md)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_goku_lite_and_ehoney`](linux_goku_lite_and_ehoney/) | `xxhash` | [writeBlocks_amd64.s](linux_goku_lite_and_ehoney/writeBlocks_amd64.s) | 无 | 未标注 | 否 | 仅源码 |
| [`linux_psiphon_tunnel_core`](linux_psiphon_tunnel_core/) | `xxhash` | [writeBlocks_amd64.s](linux_psiphon_tunnel_core/writeBlocks_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

## `linux_goku_lite_and_ehoney` · `writeBlocks`

[第一轮切片、配置及关联测试](../../archive/amd64/writeBlocks/v_6150b31116ba6a9b/) · [来源元数据](../../archive/amd64/writeBlocks/v_6150b31116ba6a9b/meta.json)

原始签名 `func(*Digest,[]byte)(int)`，归档平台 `linux`。后续建议为优先静态评估。

eolinker/goku_lite, seccome/Ehoney

AMD64 符号 `writeBlocks`，44 条指令。上游文件 `pkg/mod/github.com/cespare/xxhash/v2@v2.1.1/xxhash_amd64.s`、`vendor/github.com/cespare/xxhash/v2/xxhash_amd64.s`。

## `linux_psiphon_tunnel_core` · `writeBlocks`

[第一轮切片、配置及关联测试](../../archive/amd64/writeBlocks/v_f7dd98ccc7d2b33a/) · [来源元数据](../../archive/amd64/writeBlocks/v_f7dd98ccc7d2b33a/meta.json)

原始签名 `func(*xxh,[]byte)([]byte)`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core

AMD64 符号 `writeBlocks`，49 条指令。上游文件 `vendor/github.com/cespare/xxhash/xxhash_amd64.s`。
