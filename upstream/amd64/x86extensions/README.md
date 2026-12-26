# `x86extensions`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 1 个实现，0 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_compress_and_3_more`](linux_compress_and_3_more/) | `cpuinfo` | [x86extensions_amd64.s](linux_compress_and_3_more/x86extensions_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

## `linux_compress_and_3_more` · `x86extensions`

[第一轮切片、配置及关联测试](../../archive/amd64/x86extensions/v_804882a3fbb2c182/) · [来源元数据](../../archive/amd64/x86extensions/v_804882a3fbb2c182/meta.json)

原始签名 `func()(bool,bool)`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core, klauspost/compress, podman-container-tools/buildah, skycoin/skycoin

AMD64 符号 `x86extensions`，18 条指令。上游文件 `internal/cpuinfo/cpuinfo_amd64.s`、`vendor/github.com/klauspost/compress/internal/cpuinfo/cpuinfo_amd64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，moby/buildkit, neuvector/neuvector, u-root/u-root，原包 `cpuinfo`，原实现 `v_8a3eabe2f8290faa`。
- 仅 AMD64，ccfos/huatuo，原包 `cpuinfo`，原实现 `v_2a9708c0ca426ad0`。
