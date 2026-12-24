# `blockAVX2`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_gmsm_sm3`](linux_gmsm_sm3/) | `sm3` | [blockAVX2_amd64.s](linux_gmsm_sm3/blockAVX2_amd64.s) | 无 | 未标注 | 否 | 仅源码 |
| [`linux_golang_go_and_2_more_sha512`](linux_golang_go_and_2_more_sha512/) | `sha512` | [blockAVX2_amd64.s](linux_golang_go_and_2_more_sha512/blockAVX2_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

## `linux_gmsm_sm3` · `blockAVX2`

[第一轮切片、配置及关联测试](../../archive/amd64/blockAVX2/v_078d7bd73e381e7d/) · [来源元数据](../../archive/amd64/blockAVX2/v_078d7bd73e381e7d/meta.json)

原始签名 `func(*digest,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

emmansun/gmsm

AMD64 符号 `blockAVX2`，3969 条指令。上游文件 `internal/sm3/sm3block_avx2_amd64.s`。

## `linux_golang_go_and_2_more_sha512` · `blockAVX2`

[第一轮切片、配置及关联测试](../../archive/amd64/blockAVX2/v_bc15118365195f99/) · [来源元数据](../../archive/amd64/blockAVX2/v_bc15118365195f99/meta.json)

原始签名 `func(*Digest,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core, bytedance/tango, golang/go

AMD64 符号 `blockAVX2`，875 条指令。上游文件 `src/crypto/internal/fips140/sha512/sha512block_amd64.s`、`vendor/github.com/Psiphon-Labs/psiphon-tls/internal/fips140/sha512/sha512block_amd64.s`。
