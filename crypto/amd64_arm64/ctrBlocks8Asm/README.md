# `ctrBlocks8Asm`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，0 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_tango_and_psiphon_tunnel_core`](linux_tango_and_psiphon_tunnel_core/) | `aes` | [ctrBlocks8Asm_amd64.s](linux_tango_and_psiphon_tunnel_core/ctrBlocks8Asm_amd64.s) | [ctrBlocks8Asm_arm64.s](linux_tango_and_psiphon_tunnel_core/ctrBlocks8Asm_arm64.s) | 未标注 | 否 | 仅源码 |

## `linux_tango_and_psiphon_tunnel_core` · `ctrBlocks8Asm`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/ctrBlocks8Asm/v_ac15995f9444a59a/) · [来源元数据](../../archive/amd64_arm64/ctrBlocks8Asm/v_ac15995f9444a59a/meta.json)

原始签名 `func(int,*[60]uint32,*[8 * BlockSize]byte,*[8 * BlockSize]byte,uint64,uint64)()`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core, bytedance/tango

AMD64 符号 `ctrBlocks8Asm`，234 条指令。上游文件 `src/crypto/internal/fips140/aes/ctr_amd64.s`、`vendor/github.com/Psiphon-Labs/psiphon-tls/internal/fips140/aes/ctr_amd64.s`。

ARM64 符号 `ctrBlocks8Asm`，297 条指令。上游文件 `src/crypto/internal/fips140/aes/ctr_arm64.s`、`vendor/github.com/Psiphon-Labs/psiphon-tls/internal/fips140/aes/ctr_arm64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- AMD64 与 ARM64，golang/go，原包 `aes`，原实现 `v_8797bc573052afc2`。
