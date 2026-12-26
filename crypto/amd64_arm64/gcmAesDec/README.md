# `gcmAesDec`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 2 个实现，0 个关联原始直接测试或基准。见[跨项目去重记录](../../../reports/cross-project-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_ehoney_aes`](linux_ehoney_aes/) | `aes` | [gcmAesDec_amd64.s](linux_ehoney_aes/gcmAesDec_amd64.s) | [gcmAesDec_arm64.s](linux_ehoney_aes/gcmAesDec_arm64.s) | 未标注 | 否 | 仅源码 |
| [`linux_golang_go_gcm`](linux_golang_go_gcm/) | `gcm` | [gcmAesDec_amd64.s](linux_golang_go_gcm/gcmAesDec_amd64.s) | [gcmAesDec_arm64.s](linux_golang_go_gcm/gcmAesDec_arm64.s) | 未标注 | 否 | 仅源码 |

## `linux_golang_go_gcm` · `gcmAesDec`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/gcmAesDec/v_b0cdf35004c726d6/) · [来源元数据](../../archive/amd64_arm64/gcmAesDec/v_b0cdf35004c726d6/meta.json)

原始签名 `func(*[256]byte,[]byte,[]byte,*[16]byte,*[16]byte,[]uint32)()`，归档平台 `linux`。后续建议为优先静态评估。

golang/go

AMD64 符号 `gcmAesDec`，547 条指令。上游文件 `src/crypto/internal/fips140/aes/gcm/gcm_amd64.s`。

ARM64 符号 `gcmAesDec`，681 条指令。上游文件 `src/crypto/internal/fips140/aes/gcm/gcm_arm64.s`。

## `linux_ehoney_aes` · `gcmAesDec`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/gcmAesDec/v_be57ebf14487a097/) · [来源元数据](../../archive/amd64_arm64/gcmAesDec/v_be57ebf14487a097/meta.json)

原始签名 `func(*[256]byte,[]byte,[]byte,*[16]byte,*[16]byte,[]uint32)()`，归档平台 `linux`。后续建议为优先静态评估。

seccome/Ehoney

AMD64 符号 `gcmAesDec`，545 条指令。上游文件 `tool/go/src/crypto/aes/gcm_amd64.s`。

ARM64 符号 `gcmAesDec`，553 条指令。上游文件 `tool/go/src/crypto/aes/gcm_arm64.s`。

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 Psiphon-Labs/psiphon-tunnel-core, bytedance/tango, mit-pdos/biscuit, seccome/Ehoney, zboya/golang_runtime_reading。
- ARM64 项目包括 Psiphon-Labs/psiphon-tunnel-core, bytedance/tango, seccome/Ehoney。
