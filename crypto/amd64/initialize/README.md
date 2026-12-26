# `initialize`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_highwayhash`](linux_highwayhash/) | `highwayhash` | [initializeAVX2_amd64.s](linux_highwayhash/initializeAVX2_amd64.s) | 无 | AVX2 | 否 | 仅源码 |
| [`linux_highwayhash`](linux_highwayhash/) | `highwayhash` | [initializeSSE4_amd64.s](linux_highwayhash/initializeSSE4_amd64.s) | 无 | SSE4 | 否 | 仅源码 |

## `linux_highwayhash` · `initializeAVX2`

[第一轮切片、配置及关联测试](../../archive/amd64/initializeAVX2/v_2465cb864eeae0ad/) · [来源元数据](../../archive/amd64/initializeAVX2/v_2465cb864eeae0ad/meta.json)

原始签名 `func(*[16]uint64,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

minio/highwayhash

AMD64 符号 `initializeAVX2`，15 条指令。上游文件 `highwayhashAVX2_amd64.s`。

projects/minio/highwayhash/src/highwayhash_amd64.go:25，同一来源包、同一组 Go 声明和相同签名，按指令集版本并列展示。

原始平台条件见 `// +build amd64,!gccgo,!appengine,!nacl,!noasm；//go:build amd64 && !gccgo && !appengine && !nacl && !noasm`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，vitessio/vitess，原包 `highway`，原实现 `v_9e36d071810b59af`。

## `linux_highwayhash` · `initializeSSE4`

[第一轮切片、配置及关联测试](../../archive/amd64/initializeSSE4/v_b37ccdc46a2f8401/) · [来源元数据](../../archive/amd64/initializeSSE4/v_b37ccdc46a2f8401/meta.json)

原始签名 `func(*[16]uint64,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

minio/highwayhash

AMD64 符号 `initializeSSE4`，24 条指令。上游文件 `highwayhash_amd64.s`。

projects/minio/highwayhash/src/highwayhash_amd64.go:22，同一来源包、同一组 Go 声明和相同签名，按指令集版本并列展示。

原始平台条件见 `// +build amd64 !gccgo !appengine !nacl；// +build amd64,!gccgo,!appengine,!nacl,!noasm；//go:build amd64 && !gccgo && !appengine && !nacl && !noasm`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，vitessio/vitess，原包 `highway`，原实现 `v_3193e1c90f2444b6`。
