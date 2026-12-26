# `accum`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 5 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`xxh3`](xxh3/) | `xxh3` | [accumAVX2_amd64.s](xxh3/accumAVX2_amd64.s) | 无 | AVX2 | 否 | 仅源码 |
| [`xxhash3`](xxhash3/) | `xxhash3` | [accumAVX2_amd64.s](xxhash3/accumAVX2_amd64.s) | 无 | AVX2 | 否 | 仅源码 |
| [`xxh3`](xxh3/) | `xxh3` | [accumAVX512_amd64.s](xxh3/accumAVX512_amd64.s) | 无 | AVX512 | 否 | 仅源码 |
| [`xxh3`](xxh3/) | `xxh3` | [accumSSE_amd64.s](xxh3/accumSSE_amd64.s) | 无 | SSE2 | 否 | 仅源码 |
| [`xxhash3`](xxhash3/) | `xxhash3` | [accumSSE2_amd64.s](xxhash3/accumSSE2_amd64.s) | 无 | SSE2 | 否 | 仅源码 |

## `xxh3` · `accumAVX2`

[第一轮切片、配置及关联测试](../../archive/amd64/accumAVX2/v_101bc04ee7b5e52b/) · [来源元数据](../../archive/amd64/accumAVX2/v_101bc04ee7b5e52b/meta.json)

原始签名 `func(*[8]u64,unsafe.Pointer,unsafe.Pointer,u64)() unsafe=unsafe`，归档平台 `linux`。后续建议为优先静态评估。

zeebo/xxh3

AMD64 符号 `accumAVX2`，320 条指令。上游文件 `accum_vector_avx_amd64.s`。

projects/zeebo/xxh3/src/hasher.go:217,218,220,222,224，Sum64 的同一组 CPU 分支使用相同参数，另有 accumNEON 源码对应（accum_stubs_arm64.go:15、accum_vector_neon_arm64.s:209），此处 AVX512 还检查长度和块计数。

## `xxhash3` · `accumAVX2`

[第一轮切片、配置及关联测试](../../archive/amd64/accumAVX2/v_22faa096dfebee36/) · [来源元数据](../../archive/amd64/accumAVX2/v_22faa096dfebee36/meta.json)

原始签名 `func(*[8]uint64,unsafe.Pointer,unsafe.Pointer,uintptr)() unsafe=unsafe`，归档平台 `linux`。后续建议为优先静态评估。

bytedance/gopkg

AMD64 符号 `accumAVX2`，330 条指令。上游文件 `util/xxhash3/avx2_amd64.s`。

projects/bytedance/gopkg/src/util/xxhash3/accum_amd64.go:23,24,25,26，accum 以相同实参调用同签名实现，由 avx2 和 sse2 分流，保留所在包和 uintptr 参数类型。

## `xxh3` · `accumAVX512`

[第一轮切片、配置及关联测试](../../archive/amd64/accumAVX512/v_d6261928f2685b3b/) · [来源元数据](../../archive/amd64/accumAVX512/v_d6261928f2685b3b/meta.json)

原始签名 `func(*[8]u64,unsafe.Pointer,unsafe.Pointer,u64)() unsafe=unsafe`，归档平台 `linux`。后续建议为优先静态评估。

zeebo/xxh3

AMD64 符号 `accumAVX512`，357 条指令。上游文件 `accum_vector_avx512_amd64.s`。

projects/zeebo/xxh3/src/hasher.go:217,218,220,222,224，Sum64 的同一组 CPU 分支使用相同参数，另有 accumNEON 源码对应（accum_stubs_arm64.go:15、accum_vector_neon_arm64.s:209），此处 AVX512 还检查长度和块计数。

## `xxh3` · `accumSSE`

[第一轮切片、配置及关联测试](../../archive/amd64/accumSSE/v_12bffa8b0288ad51/) · [来源元数据](../../archive/amd64/accumSSE/v_12bffa8b0288ad51/meta.json)

原始签名 `func(*[8]u64,unsafe.Pointer,unsafe.Pointer,u64)() unsafe=unsafe`，归档平台 `linux`。后续建议为优先静态评估。

zeebo/xxh3

AMD64 符号 `accumSSE`，646 条指令。上游文件 `accum_vector_sse_amd64.s`。

projects/zeebo/xxh3/src/hasher.go:217,218,220,222,224，Sum64 的同一组 CPU 分支使用相同参数，另有 accumNEON 源码对应（accum_stubs_arm64.go:15、accum_vector_neon_arm64.s:209），此处 AVX512 还检查长度和块计数。

## `xxhash3` · `accumSSE2`

[第一轮切片、配置及关联测试](../../archive/amd64/accumSSE2/v_b652cf607c3f61d8/) · [来源元数据](../../archive/amd64/accumSSE2/v_b652cf607c3f61d8/meta.json)

原始签名 `func(*[8]uint64,unsafe.Pointer,unsafe.Pointer,uintptr)() unsafe=unsafe`，归档平台 `linux`。后续建议为优先静态评估。

bytedance/gopkg

AMD64 符号 `accumSSE2`，642 条指令。上游文件 `util/xxhash3/sse2_amd64.s`。

projects/bytedance/gopkg/src/util/xxhash3/accum_amd64.go:23,24,25,26，accum 以相同实参调用同签名实现，由 avx2 和 sse2 分流，保留所在包和 uintptr 参数类型。
