# `accumBlocks`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 3 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `xxh3` | [accumBlocksAVX2_amd64.s](accumBlocksAVX2_amd64.s) | 无 | AVX2 | 否 | 仅源码 |
| [`当前目录`](./) | `xxh3` | [accumBlocksAVX512_amd64.s](accumBlocksAVX512_amd64.s) | 无 | AVX512 | 否 | 仅源码 |
| [`当前目录`](./) | `xxh3` | [accumBlocksSSE_amd64.s](accumBlocksSSE_amd64.s) | 无 | SSE2 | 否 | 仅源码 |

## `accumBlocksAVX2`

[第一轮切片、配置及关联测试](../../archive/amd64/accumBlocksAVX2/v_b137c33de93076d9/) · [来源元数据](../../archive/amd64/accumBlocksAVX2/v_b137c33de93076d9/meta.json)

原始签名 `func(*[8]u64,unsafe.Pointer,unsafe.Pointer,u64)() unsafe=unsafe`，归档平台 `linux`。后续建议为优先静态评估。

zeebo/xxh3

AMD64 符号 `accumBlocksAVX2`，275 条指令。上游文件 `accum_vector_avx_amd64.s`。

projects/zeebo/xxh3/src/hasher.go:180,181,183,185,187，accumBlocks 的同一组 CPU 分支使用相同参数，另有 accumBlocksNEON 源码对应（accum_stubs_arm64.go:23、accum_vector_neon_arm64.s:295）。

## `accumBlocksAVX512`

[第一轮切片、配置及关联测试](../../archive/amd64/accumBlocksAVX512/v_d99183a62b0fe206/) · [来源元数据](../../archive/amd64/accumBlocksAVX512/v_d99183a62b0fe206/meta.json)

原始签名 `func(*[8]u64,unsafe.Pointer,unsafe.Pointer,u64)() unsafe=unsafe`，归档平台 `linux`。后续建议为优先静态评估。

zeebo/xxh3

AMD64 符号 `accumBlocksAVX512`，164 条指令。上游文件 `accum_vector_avx512_amd64.s`。

projects/zeebo/xxh3/src/hasher.go:180,181,183,185,187，accumBlocks 的同一组 CPU 分支使用相同参数，另有 accumBlocksNEON 源码对应（accum_stubs_arm64.go:23、accum_vector_neon_arm64.s:295）。

## `accumBlocksSSE`

[第一轮切片、配置及关联测试](../../archive/amd64/accumBlocksSSE/v_62e12d4e281ba041/) · [来源元数据](../../archive/amd64/accumBlocksSSE/v_62e12d4e281ba041/meta.json)

原始签名 `func(*[8]u64,unsafe.Pointer,unsafe.Pointer,u64)() unsafe=unsafe`，归档平台 `linux`。后续建议为优先静态评估。

zeebo/xxh3

AMD64 符号 `accumBlocksSSE`，569 条指令。上游文件 `accum_vector_sse_amd64.s`。

projects/zeebo/xxh3/src/hasher.go:180,181,183,185,187，accumBlocks 的同一组 CPU 分支使用相同参数，另有 accumBlocksNEON 源码对应（accum_stubs_arm64.go:23、accum_vector_neon_arm64.s:295）。
