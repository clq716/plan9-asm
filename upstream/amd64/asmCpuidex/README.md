# `asmCpuidex`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 1 个实现，0 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_huatuo_and_psiphon_tunnel_core`](linux_huatuo_and_psiphon_tunnel_core/) | `cpuid` | [asmCpuidex_amd64.s](linux_huatuo_and_psiphon_tunnel_core/asmCpuidex_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

## `linux_huatuo_and_psiphon_tunnel_core` · `asmCpuidex`

[第一轮切片、配置及关联测试](../../archive/amd64/asmCpuidex/v_58b9875dbfba994a/) · [来源元数据](../../archive/amd64/asmCpuidex/v_58b9875dbfba994a/meta.json)

原始签名 `func(uint32,uint32)(uint32,uint32,uint32,uint32)`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core, ccfos/huatuo

AMD64 符号 `asmCpuidex`，8 条指令。上游文件 `vendor/github.com/klauspost/cpuid/v2/cpuid_amd64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，Golangltd/codeclass，原包 `cpuid`，原实现 `v_7a4087edc7c46674`。
- 仅 AMD64，klauspost/cpuid，原包 `cpuid`，原实现 `v_7e7e39492f086020`。
