# `encryptBlockAsm`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 2 个实现，0 个关联原始直接测试或基准。见[跨项目去重记录](../../../reports/cross-project-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_ehoney`](linux_ehoney/) | `aes` | [encryptBlockAsm_amd64.s](linux_ehoney/encryptBlockAsm_amd64.s) | [encryptBlockAsm_arm64.s](linux_ehoney/encryptBlockAsm_arm64.s) | 未标注 | 否 | 仅源码 |
| [`linux_tango_and_psiphon_tunnel_core`](linux_tango_and_psiphon_tunnel_core/) | `aes` | [encryptBlockAsm_amd64.s](linux_tango_and_psiphon_tunnel_core/encryptBlockAsm_amd64.s) | [encryptBlockAsm_arm64.s](linux_ehoney/encryptBlockAsm_arm64.s) · [入口](linux_tango_and_psiphon_tunnel_core/encryptBlockAsm_arm64.s) | 未标注 | 否 | 仅源码 |

共用正文的版本保留各自汇编入口。头文件按入口目录查找。复制时保留整个函数目录及其相对路径。

## `linux_ehoney` · `encryptBlockAsm`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/encryptBlockAsm/v_764c4aacf7872bad/) · [来源元数据](../../archive/amd64_arm64/encryptBlockAsm/v_764c4aacf7872bad/meta.json)

原始签名 `func(int,*uint32,*byte,*byte)()`，归档平台 `linux`。后续建议为优先静态评估。

seccome/Ehoney

AMD64 符号 `encryptBlockAsm`，43 条指令。上游文件 `tool/go/src/crypto/aes/asm_amd64.s`。

ARM64 符号 `encryptBlockAsm`，43 条指令。上游文件 `tool/go/src/crypto/aes/asm_arm64.s`。

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 cloudflare/go, mit-pdos/biscuit, seccome/Ehoney, zboya/golang_runtime_reading。
- ARM64 项目包括 cloudflare/go, mit-pdos/biscuit, seccome/Ehoney。

## `linux_tango_and_psiphon_tunnel_core` · `encryptBlockAsm`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/encryptBlockAsm/v_cff9a2b9ae796a60/) · [来源元数据](../../archive/amd64_arm64/encryptBlockAsm/v_cff9a2b9ae796a60/meta.json)

原始签名 `func(int,*uint32,*byte,*byte)()`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core, bytedance/tango

AMD64 符号 `encryptBlockAsm`，43 条指令。上游文件 `src/crypto/internal/fips140/aes/aes_amd64.s`、`vendor/github.com/Psiphon-Labs/psiphon-tls/internal/fips140/aes/aes_amd64.s`。

ARM64 符号 `encryptBlockAsm`，43 条指令。上游文件 `src/crypto/internal/fips140/aes/aes_arm64.s`、`vendor/github.com/Psiphon-Labs/psiphon-tls/internal/fips140/aes/aes_arm64.s`。

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 Psiphon-Labs/psiphon-tunnel-core, bytedance/tango, golang/go。
- ARM64 项目包括 Psiphon-Labs/psiphon-tunnel-core, bytedance/tango, golang/go。
