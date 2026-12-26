# `gcmAesFinish`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 2 个实现，0 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_tango_and_psiphon_tunnel_core_gcm`](linux_tango_and_psiphon_tunnel_core_gcm/) | `gcm` | [gcmAesFinish_amd64.s](linux_tango_and_psiphon_tunnel_core_gcm/gcmAesFinish_amd64.s) | [gcmAesFinish_arm64.s](linux_ehoney_aes/gcmAesFinish_arm64.s) · [入口](linux_tango_and_psiphon_tunnel_core_gcm/gcmAesFinish_arm64.s) | 未标注 | 否 | 仅源码 |
| [`linux_ehoney_aes`](linux_ehoney_aes/) | `aes` | [gcmAesFinish_amd64.s](linux_ehoney_aes/gcmAesFinish_amd64.s) | [gcmAesFinish_arm64.s](linux_ehoney_aes/gcmAesFinish_arm64.s) | 未标注 | 否 | 仅源码 |

表中正文可由多个版本共用。“入口”链接指向保留本版本构建条件的汇编文件。头文件按各自入口所在目录查找。

## `linux_tango_and_psiphon_tunnel_core_gcm` · `gcmAesFinish`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/gcmAesFinish/v_6052a30acdba327b/) · [来源元数据](../../archive/amd64_arm64/gcmAesFinish/v_6052a30acdba327b/meta.json)

原始签名 `func(*[256]byte,*[16]byte,*[16]byte,uint64,uint64)()`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core, bytedance/tango

AMD64 符号 `gcmAesFinish`，42 条指令。上游文件 `src/crypto/internal/fips140/aes/gcm/gcm_amd64.s`、`vendor/github.com/Psiphon-Labs/psiphon-tls/internal/fips140/aes/gcm/gcm_amd64.s`。

ARM64 符号 `gcmAesFinish`，42 条指令。上游文件 `src/crypto/internal/fips140/aes/gcm/gcm_arm64.s`、`vendor/github.com/Psiphon-Labs/psiphon-tls/internal/fips140/aes/gcm/gcm_arm64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- AMD64 与 ARM64，golang/go，原包 `gcm`，原实现 `v_50aa24aec6e9bb79`。

## `linux_ehoney_aes` · `gcmAesFinish`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/gcmAesFinish/v_6223fd83eb63500f/) · [来源元数据](../../archive/amd64_arm64/gcmAesFinish/v_6223fd83eb63500f/meta.json)

原始签名 `func(*[256]byte,*[16]byte,*[16]byte,uint64,uint64)()`，归档平台 `linux`。后续建议为优先静态评估。

seccome/Ehoney

AMD64 符号 `gcmAesFinish`，42 条指令。上游文件 `tool/go/src/crypto/aes/gcm_amd64.s`。

ARM64 符号 `gcmAesFinish`，42 条指令。上游文件 `tool/go/src/crypto/aes/gcm_arm64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，mit-pdos/biscuit, zboya/golang_runtime_reading，原包 `aes`，原实现 `v_d9817b83414f9f95`。
