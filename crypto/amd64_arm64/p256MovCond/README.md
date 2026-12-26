# `p256MovCond`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 4 个实现，0 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_gmsm_sm2ec`](linux_gmsm_sm2ec/) | `sm2ec` | [p256MovCond_amd64.s](linux_gmsm_sm2ec/p256MovCond_amd64.s) | [p256MovCond_arm64.s](linux_gmsm_sm2ec/p256MovCond_arm64.s) | 未标注 | 否 | 仅源码 |
| [`linux_ehoney_elliptic`](linux_ehoney_elliptic/) | `elliptic` | [p256MovCond_amd64.s](linux_ehoney_elliptic/p256MovCond_amd64.s) | [p256MovCond_arm64.s](linux_ehoney_elliptic/p256MovCond_arm64.s) | 未标注 | 否 | 仅源码 |
| [`linux_cloudflare_go_nistec`](linux_cloudflare_go_nistec/) | `nistec` | [p256MovCond_amd64.s](linux_cloudflare_go_nistec/p256MovCond_amd64.s) | [p256MovCond_arm64.s](linux_cloudflare_go_nistec/p256MovCond_arm64.s) | 未标注 | 否 | 仅源码 |
| [`linux_tango_nistec`](linux_tango_nistec/) | `nistec` | [p256MovCond_amd64.s](linux_tango_nistec/p256MovCond_amd64.s) | [p256MovCond_arm64.s](linux_cloudflare_go_nistec/p256MovCond_arm64.s) · [入口](linux_tango_nistec/p256MovCond_arm64.s) | 未标注 | 否 | 仅源码 |

表中正文可由多个版本共用。“入口”链接指向保留本版本构建条件的汇编文件。头文件按各自入口所在目录查找。

## `linux_gmsm_sm2ec` · `p256MovCond`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/p256MovCond/v_5f63a616465eb021/) · [来源元数据](../../archive/amd64_arm64/p256MovCond/v_5f63a616465eb021/meta.json)

原始签名 `func(*SM2P256Point,*SM2P256Point,*SM2P256Point,int)()`，归档平台 `linux`。后续建议为优先静态评估。

emmansun/gmsm

AMD64 符号 `p256MovCond`，69 条指令。上游文件 `internal/sm2ec/p256_common_amd64.s`。

ARM64 符号 `p256MovCond`，20 条指令。上游文件 `internal/sm2ec/p256_asm_arm64.s`。

## `linux_ehoney_elliptic` · `p256MovCond`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/p256MovCond/v_6ad131b97e249f76/) · [来源元数据](../../archive/amd64_arm64/p256MovCond/v_6ad131b97e249f76/meta.json)

原始签名 `func([]uint64,[]uint64,[]uint64,int)()`，归档平台 `linux`。后续建议为优先静态评估。

seccome/Ehoney

AMD64 符号 `p256MovCond`，50 条指令。上游文件 `tool/go/src/crypto/elliptic/p256_asm_amd64.s`。

ARM64 符号 `p256MovCond`，36 条指令。上游文件 `tool/go/src/crypto/elliptic/p256_asm_arm64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，mit-pdos/biscuit, zboya/golang_runtime_reading，原包 `elliptic`，原实现 `v_d83cc052c5be3901`。

## `linux_cloudflare_go_nistec` · `p256MovCond`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/p256MovCond/v_e2fd382dc4f96db9/) · [来源元数据](../../archive/amd64_arm64/p256MovCond/v_e2fd382dc4f96db9/meta.json)

原始签名 `func(*P256Point,*P256Point,*P256Point,int)()`，归档平台 `linux`。后续建议为优先静态评估。

cloudflare/go

AMD64 符号 `p256MovCond`，50 条指令。上游文件 `src/crypto/internal/nistec/p256_asm_amd64.s`。

ARM64 符号 `p256MovCond`，36 条指令。上游文件 `src/crypto/internal/nistec/p256_asm_arm64.s`。

## `linux_tango_nistec` · `p256MovCond`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/p256MovCond/v_e53e5dd5552a85d2/) · [来源元数据](../../archive/amd64_arm64/p256MovCond/v_e53e5dd5552a85d2/meta.json)

原始签名 `func(*P256Point,*P256Point,*P256Point,int)()`，归档平台 `linux`。后续建议为优先静态评估。

bytedance/tango

AMD64 符号 `p256MovCond`，50 条指令。上游文件 `src/crypto/internal/fips140/nistec/p256_asm_amd64.s`。

ARM64 符号 `p256MovCond`，36 条指令。上游文件 `src/crypto/internal/fips140/nistec/p256_asm_arm64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- AMD64 与 ARM64，golang/go，原包 `nistec`，原实现 `v_7be3545e0297b963`。
