# `blocksAmd64SSE2`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_codeclass`](linux_codeclass/) | `chacha20` | [blocksAmd64SSE2_amd64.s](linux_codeclass/blocksAmd64SSE2_amd64.s) | 无 | 未标注 | 否 | 仅源码 |
| [`linux_psiphon_tunnel_core`](linux_psiphon_tunnel_core/) | `chacha20` | [blocksAmd64SSE2_amd64.s](linux_psiphon_tunnel_core/blocksAmd64SSE2_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

## `linux_codeclass` · `blocksAmd64SSE2`

[第一轮切片、配置及关联测试](../../archive/amd64/blocksAmd64SSE2/v_81246739424a5016/) · [来源元数据](../../archive/amd64/blocksAmd64SSE2/v_81246739424a5016/meta.json)

原始签名 `func(*uint32,*byte,*byte,uint)()`，归档平台 `linux`。后续建议为优先静态评估。

Golangltd/codeclass

AMD64 符号 `blocksAmd64SSE2`，587 条指令。上游文件 `interface{}/src/github.com/Yawning/chacha20/chacha20_amd64.s`。

## `linux_psiphon_tunnel_core` · `blocksAmd64SSE2`

[第一轮切片、配置及关联测试](../../archive/amd64/blocksAmd64SSE2/v_ffd433f54f972c4a/) · [来源元数据](../../archive/amd64/blocksAmd64SSE2/v_ffd433f54f972c4a/meta.json)

原始签名 `func(*uint32,*byte,*byte,uint)()`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core

AMD64 符号 `blocksAmd64SSE2`，587 条指令。上游文件 `psiphon/common/crypto/Yawning/chacha20/chacha20_amd64.s`。
