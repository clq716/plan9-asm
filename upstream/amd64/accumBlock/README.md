# `accumBlock`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 3 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `xxh3` | [accumBlockAVX2_amd64.s](accumBlockAVX2_amd64.s) | 无 | AVX2 | 否 | 仅源码 |
| [`当前目录`](./) | `xxh3` | [accumBlockAVX512_amd64.s](accumBlockAVX512_amd64.s) | 无 | AVX512 | 否 | 仅源码 |
| [`当前目录`](./) | `xxh3` | [accumBlockSSE_amd64.s](accumBlockSSE_amd64.s) | 无 | SSE2 | 否 | 仅源码 |

## `accumBlockAVX2`

[第一轮切片、配置及关联测试](../../archive/amd64/accumBlockAVX2/v_7fb30cf51463739d/) · [来源元数据](../../archive/amd64/accumBlockAVX2/v_7fb30cf51463739d/meta.json)

原始签名 `func(*[8]u64,unsafe.Pointer,unsafe.Pointer)() unsafe=unsafe`，归档平台 `linux`。后续建议为优先静态评估。

zeebo/xxh3

AMD64 符号 `accumBlockAVX2`，250 条指令。上游文件 `accum_vector_avx_amd64.s`。

projects/zeebo/xxh3/src/hasher.go:125,126,128,130,132，updateString 的同一组 CPU 分支使用相同参数，另有 accumBlockNEON 源码对应（accum_stubs_arm64.go:18、accum_vector_neon_arm64.s:275）。

## `accumBlockAVX512`

[第一轮切片、配置及关联测试](../../archive/amd64/accumBlockAVX512/v_b9f5cc6ebe365d07/) · [来源元数据](../../archive/amd64/accumBlockAVX512/v_b9f5cc6ebe365d07/meta.json)

原始签名 `func(*[8]u64,unsafe.Pointer,unsafe.Pointer)() unsafe=unsafe`，归档平台 `linux`。后续建议为优先静态评估。

zeebo/xxh3

AMD64 符号 `accumBlockAVX512`，144 条指令。上游文件 `accum_vector_avx512_amd64.s`。

projects/zeebo/xxh3/src/hasher.go:125,126,128,130,132，updateString 的同一组 CPU 分支使用相同参数，另有 accumBlockNEON 源码对应（accum_stubs_arm64.go:18、accum_vector_neon_arm64.s:275）。

## `accumBlockSSE`

[第一轮切片、配置及关联测试](../../archive/amd64/accumBlockSSE/v_30dfc9f2761723c3/) · [来源元数据](../../archive/amd64/accumBlockSSE/v_30dfc9f2761723c3/meta.json)

原始签名 `func(*[8]u64,unsafe.Pointer,unsafe.Pointer)() unsafe=unsafe`，归档平台 `linux`。后续建议为优先静态评估。

zeebo/xxh3

AMD64 符号 `accumBlockSSE`，565 条指令。上游文件 `accum_vector_sse_amd64.s`。

projects/zeebo/xxh3/src/hasher.go:125,126,128,130,132，updateString 的同一组 CPU 分支使用相同参数，另有 accumBlockNEON 源码对应（accum_stubs_arm64.go:18、accum_vector_neon_arm64.s:275）。
