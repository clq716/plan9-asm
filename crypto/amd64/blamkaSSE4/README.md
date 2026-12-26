# `blamkaSSE4`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 1 个实现，0 个关联原始直接测试或基准。见[跨项目去重记录](../../../reports/cross-project-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_crypto_and_5_more`](linux_crypto_and_5_more/) | `argon2` | [blamkaSSE4_amd64.s](linux_crypto_and_5_more/blamkaSSE4_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

## `linux_crypto_and_5_more` · `blamkaSSE4`

[第一轮切片、配置及关联测试](../../archive/amd64/blamkaSSE4/v_9bef046efc77787f/) · [来源元数据](../../archive/amd64/blamkaSSE4/v_9bef046efc77787f/meta.json)

原始签名 `func(*block)()`，归档平台 `linux`。后续建议为优先静态评估。

golang/crypto, moby/buildkit, occupysaas/zeroauthy, podman-container-tools/buildah, status-im/status-go, t8y2/motty

AMD64 符号 `blamkaSSE4`，2724 条指令。上游文件 `argon2/blamka_amd64.s`、`internal/crypto/argon2/blamka_amd64.s`、`internal/third_party/argon2/blamka_amd64.s`、`third_party/golang.org/x/crypto/argon2/blamka_amd64.s`、`vendor/golang.org/x/crypto/argon2/blamka_amd64.s`。

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 eolinker/goku_lite, golang/crypto, moby/buildkit, occupysaas/zeroauthy, podman-container-tools/buildah, status-im/status-go, t8y2/motty。
