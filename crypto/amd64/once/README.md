# `once`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 1 个实现，0 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_psiphon_tunnel_core`](linux_psiphon_tunnel_core/) | `siphash` | [once_amd64.s](linux_psiphon_tunnel_core/once_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

## `linux_psiphon_tunnel_core` · `once`

[第一轮切片、配置及关联测试](../../archive/amd64/once/v_dade136163db5186/) · [来源元数据](../../archive/amd64/once/v_dade136163db5186/meta.json)

原始签名 `func(*digest)()`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core

AMD64 符号 `once`，41 条指令。上游文件 `vendor/github.com/dchest/siphash/blocks_amd64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，piotrnar/gocoin，原包 `siphash`，原实现 `v_25c7e51c4c0f8761`。
