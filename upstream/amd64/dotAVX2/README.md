# `dotAVX2`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_sourcegraph_public_snapshot_embeddings`](linux_sourcegraph_public_snapshot_embeddings/) | `embeddings` | [dotAVX2_amd64.s](linux_sourcegraph_public_snapshot_embeddings/dotAVX2_amd64.s) | 无 | 未标注 | 否 | 仅源码 |
| [`linux_semantic_router_vecmath`](linux_semantic_router_vecmath/) | `vecmath` | [dotAVX2_amd64.s](linux_semantic_router_vecmath/dotAVX2_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

## `linux_sourcegraph_public_snapshot_embeddings` · `dotAVX2`

[第一轮切片、配置及关联测试](../../archive/amd64/dotAVX2/v_200d7293b3f12cf7/) · [来源元数据](../../archive/amd64/dotAVX2/v_200d7293b3f12cf7/meta.json)

原始签名 `func([]int8,[]int8)(int32)`，归档平台 `linux`。后续建议为优先静态评估。

sourcegraph/sourcegraph-public-snapshot

AMD64 符号 `dotAVX2`，25 条指令。上游文件 `internal/embeddings/dot_amd64.s`。

## `linux_semantic_router_vecmath` · `dotAVX2`

[第一轮切片、配置及关联测试](../../archive/amd64/dotAVX2/v_44d1ef64dbd6da31/) · [来源元数据](../../archive/amd64/dotAVX2/v_44d1ef64dbd6da31/meta.json)

原始签名 `func([]float32,[]float32)(float32)`，归档平台 `linux`。后续建议为优先静态评估。

vllm-project/semantic-router

AMD64 符号 `dotAVX2`，48 条指令。上游文件 `src/semantic-router/pkg/embedding/vecmath/vecmath_amd64.s`。
