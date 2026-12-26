# `Lookup`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，1 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_asm`](linux_asm/) | `keyset` | [Lookup_amd64.s](linux_asm/Lookup_amd64.s) | [Lookup_arm64.s](linux_asm/Lookup_arm64.s) | 未标注 | 是 | 函数组 |

## `linux_asm` · `Lookup`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/Lookup/v_974f47cb4f54b1c3/) · [来源元数据](../../archive/amd64_arm64/Lookup/v_974f47cb4f54b1c3/meta.json)

原始签名 `func([]byte,[]byte)(int)`，归档平台 `linux`。后续建议为优先静态评估。

segmentio/asm

AMD64 符号 `Lookup`，66 条指令。上游文件 `keyset/keyset_amd64.s`。

ARM64 符号 `Lookup`，48 条指令。上游文件 `keyset/keyset_arm64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- AMD64 与 ARM64，ccfos/huatuo，原包 `keyset`，原实现 `v_695bf3dc8643d5ef`。
