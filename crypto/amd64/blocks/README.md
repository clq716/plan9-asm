# `blocks`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 6 个实现，0 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_psiphon_tunnel_core_siphash`](linux_psiphon_tunnel_core_siphash/) | `siphash` | [blocks_amd64.s](linux_psiphon_tunnel_core_siphash/blocks_amd64.s) | 无 | 未标注 | 否 | 仅源码 |
| [`linux_dcrd_compress`](linux_dcrd_compress/) | `compress` | [blocksAVX_amd64.s](linux_dcrd_compress/blocksAVX_amd64.s) | 无 | AVX | 否 | 仅源码 |
| [`linux_iox_hardware`](linux_iox_hardware/) | `hardware` | [blocksAVX2_amd64.s](linux_iox_hardware/blocksAVX2_amd64.s) | 无 | AVX2 | 否 | 仅源码 |
| [`linux_dcrd_compress`](linux_dcrd_compress/) | `compress` | [blocksSSE2_amd64.s](linux_dcrd_compress/blocksSSE2_amd64.s) | 无 | SSE2 | 否 | 仅源码 |
| [`linux_dcrd_compress`](linux_dcrd_compress/) | `compress` | [blocksSSE41_amd64.s](linux_dcrd_compress/blocksSSE41_amd64.s) | 无 | SSE41 | 否 | 仅源码 |
| [`linux_iox_hardware`](linux_iox_hardware/) | `hardware` | [blocksSSSE3_amd64.s](linux_iox_hardware/blocksSSSE3_amd64.s) | 无 | SSSE3 | 否 | 仅源码 |

## `linux_psiphon_tunnel_core_siphash` · `blocks`

[第一轮切片、配置及关联测试](../../archive/amd64/blocks/v_32bf4ee23f301bda/) · [来源元数据](../../archive/amd64/blocks/v_32bf4ee23f301bda/meta.json)

原始签名 `func(*digest,[]uint8)()`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core

AMD64 符号 `blocks`，49 条指令。上游文件 `vendor/github.com/dchest/siphash/blocks_amd64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，piotrnar/gocoin，原包 `siphash`，原实现 `v_42be9d4141bc7bfc`。

## `linux_dcrd_compress` · `blocksAVX`

[第一轮切片、配置及关联测试](../../archive/amd64/blocksAVX/v_0b2b669aba9dbb1c/) · [来源元数据](../../archive/amd64/blocksAVX/v_0b2b669aba9dbb1c/meta.json)

原始签名 `func(*State,[]byte,uint64)()`，归档平台 `linux`。后续建议为优先静态评估。

decred/dcrd

AMD64 符号 `blocksAVX`，1010 条指令。上游文件 `crypto/blake256/internal/compress/blocks_amd64.s`。

projects/decred/dcrd/src/crypto/blake256/internal/compress/blocks_amd64.go:26，同一来源包、同一组 Go 声明和相同签名，按指令集版本并列展示。

## `linux_iox_hardware` · `blocksAVX2`

[第一轮切片、配置及关联测试](../../archive/amd64/blocksAVX2/v_e1503fd384ec3c2d/) · [来源元数据](../../archive/amd64/blocksAVX2/v_e1503fd384ec3c2d/meta.json)

原始签名 `func(*[api.StateSize]uint32,[]byte,[]byte)() api=iox/crypto/chacha20/internal/api`，归档平台 `linux`。后续建议为优先静态评估。

EddieIvan01/iox

AMD64 符号 `blocksAVX2`，867 条指令。上游文件 `crypto/chacha20/internal/hardware/impl_amd64.s`。

projects/EddieIvan01/iox/src/crypto/chacha20/internal/hardware/impl_amd64.go:27，同一来源包、同一组 Go 声明和相同签名，按指令集版本并列展示。

## `linux_dcrd_compress` · `blocksSSE2`

[第一轮切片、配置及关联测试](../../archive/amd64/blocksSSE2/v_e896801ececb1d8a/) · [来源元数据](../../archive/amd64/blocksSSE2/v_e896801ececb1d8a/meta.json)

原始签名 `func(*State,[]byte,uint64)()`，归档平台 `linux`。后续建议为优先静态评估。

decred/dcrd

AMD64 符号 `blocksSSE2`，1449 条指令。上游文件 `crypto/blake256/internal/compress/blocks_amd64.s`。

projects/decred/dcrd/src/crypto/blake256/internal/compress/blocks_amd64.go:12，同一来源包、同一组 Go 声明和相同签名，按指令集版本并列展示。

## `linux_dcrd_compress` · `blocksSSE41`

[第一轮切片、配置及关联测试](../../archive/amd64/blocksSSE41/v_ad031bb3494687cb/) · [来源元数据](../../archive/amd64/blocksSSE41/v_ad031bb3494687cb/meta.json)

原始签名 `func(*State,[]byte,uint64)()`，归档平台 `linux`。后续建议为优先静态评估。

decred/dcrd

AMD64 符号 `blocksSSE41`，1066 条指令。上游文件 `crypto/blake256/internal/compress/blocks_amd64.s`。

projects/decred/dcrd/src/crypto/blake256/internal/compress/blocks_amd64.go:19，同一来源包、同一组 Go 声明和相同签名，按指令集版本并列展示。

## `linux_iox_hardware` · `blocksSSSE3`

[第一轮切片、配置及关联测试](../../archive/amd64/blocksSSSE3/v_55e552ff4b7f2a64/) · [来源元数据](../../archive/amd64/blocksSSSE3/v_55e552ff4b7f2a64/meta.json)

原始签名 `func(*[api.StateSize]uint32,[]byte,[]byte)() api=iox/crypto/chacha20/internal/api`，归档平台 `linux`。后续建议为优先静态评估。

EddieIvan01/iox

AMD64 符号 `blocksSSSE3`，537 条指令。上游文件 `crypto/chacha20/internal/hardware/impl_amd64.s`。

projects/EddieIvan01/iox/src/crypto/chacha20/internal/hardware/impl_amd64.go:33，同一来源包、同一组 Go 声明和相同签名，按指令集版本并列展示。
