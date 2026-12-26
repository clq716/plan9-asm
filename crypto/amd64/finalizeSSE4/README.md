# `finalizeSSE4`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 1 个实现，0 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_highwayhash`](linux_highwayhash/) | `highwayhash` | [finalizeSSE4_amd64.s](linux_highwayhash/finalizeSSE4_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

## `linux_highwayhash` · `finalizeSSE4`

[第一轮切片、配置及关联测试](../../archive/amd64/finalizeSSE4/v_f0435c61dbbeaf85/) · [来源元数据](../../archive/amd64/finalizeSSE4/v_f0435c61dbbeaf85/meta.json)

原始签名 `func([]byte,*[16]uint64)()`，归档平台 `linux`。后续建议为优先静态评估。

minio/highwayhash

AMD64 符号 `finalizeSSE4`，460 条指令。上游文件 `highwayhash_amd64.s`。

原始平台条件见 `// +build amd64 !gccgo !appengine !nacl；// +build amd64,!gccgo,!appengine,!nacl,!noasm；//go:build amd64 && !gccgo && !appengine && !nacl && !noasm`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，vitessio/vitess，原包 `highway`，原实现 `v_8b7a9ac4c466a65f`。
