# `cipherBlocks`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `ws` | [cipherBlocksAVX2_amd64.s](cipherBlocksAVX2_amd64.s) | 无 | AVX2 | 否 | 仅源码 |
| [`当前目录`](./) | `ws` | [cipherBlocksSSE2_amd64.s](cipherBlocksSSE2_amd64.s) | 无 | SSE2 | 否 | 仅源码 |

## `cipherBlocksAVX2`

[第一轮切片、配置及关联测试](../../archive/amd64/cipherBlocksAVX2/v_cf1c333fd3c51ae3/) · [来源元数据](../../archive/amd64/cipherBlocksAVX2/v_cf1c333fd3c51ae3/meta.json)

原始签名 `func([]byte,uint32)()`，归档平台 `linux`。后续建议为优先静态评估。

gobwas/ws

AMD64 符号 `cipherBlocksAVX2`，27 条指令。上游文件 `cipher_amd64.s`。

projects/gobwas/ws/src/cipher_amd64.go:11,12,14，cipherBlocks 以相同实参调用同签名实现，由 useAVX2 选择指令集。

## `cipherBlocksSSE2`

[第一轮切片、配置及关联测试](../../archive/amd64/cipherBlocksSSE2/v_5572cf7c170cdec9/) · [来源元数据](../../archive/amd64/cipherBlocksSSE2/v_5572cf7c170cdec9/meta.json)

原始签名 `func([]byte,uint32)()`，归档平台 `linux`。后续建议为优先静态评估。

gobwas/ws

AMD64 符号 `cipherBlocksSSE2`，32 条指令。上游文件 `cipher_amd64.s`。

projects/gobwas/ws/src/cipher_amd64.go:11,12,14，cipherBlocks 以相同实参调用同签名实现，由 useAVX2 选择指令集。
