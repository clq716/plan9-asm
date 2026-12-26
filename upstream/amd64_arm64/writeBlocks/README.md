# `writeBlocks`

[第二轮首页](../../README.md) · [完整索引](../../index.csv) · [另一分类中的同名目录](../../amd64/writeBlocks/README.md)

分类 `amd64_arm64`，共 2 个实现，0 个关联原始直接测试或基准。见[跨项目去重记录](../../../reports/cross-project-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_compress_and_3_more`](linux_compress_and_3_more/) | `xxhash` | [writeBlocks_amd64.s](linux_compress_and_3_more/writeBlocks_amd64.s) | [writeBlocks_arm64.s](linux_compress_and_3_more/writeBlocks_arm64.s) | 未标注 | 否 | 仅源码 |
| [`linux_xxhash_and_5_more`](linux_xxhash_and_5_more/) | `xxhash` | [writeBlocks_amd64.s](linux_xxhash_and_5_more/body/writeBlocks_amd64.s) · [入口](linux_xxhash_and_5_more/writeBlocks_amd64.s) | [writeBlocks_arm64.s](linux_xxhash_and_5_more/writeBlocks_arm64.s) | 未标注 | 否 | 仅源码 |

共用正文的版本保留各自汇编入口。头文件按入口目录查找。复制时保留整个函数目录及其相对路径。

## `linux_compress_and_3_more` · `writeBlocks`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/writeBlocks/v_98c27671b8b6bf42/) · [来源元数据](../../archive/amd64_arm64/writeBlocks/v_98c27671b8b6bf42/meta.json)

原始签名 `func(*Digest,[]byte)(int)`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core, klauspost/compress, podman-container-tools/buildah, skycoin/skycoin

AMD64 符号 `writeBlocks`，41 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/internal/xxhash/xxhash_amd64.s`、`zstd/internal/xxhash/xxhash_amd64.s`。

ARM64 符号 `writeBlocks`，28 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/internal/xxhash/xxhash_arm64.s`、`zstd/internal/xxhash/xxhash_arm64.s`。

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 Psiphon-Labs/psiphon-tunnel-core, klauspost/compress, moby/buildkit, neuvector/neuvector, podman-container-tools/buildah, skycoin/skycoin, u-root/u-root。
- ARM64 项目包括 Psiphon-Labs/psiphon-tunnel-core, klauspost/compress, moby/buildkit, neuvector/neuvector, podman-container-tools/buildah, skycoin/skycoin, u-root/u-root。

## `linux_xxhash_and_5_more` · `writeBlocks`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/writeBlocks/v_bb74082a42763e94/) · [来源元数据](../../archive/amd64_arm64/writeBlocks/v_bb74082a42763e94/meta.json)

原始签名 `func(*Digest,[]byte)(int)`，归档平台 `linux`。后续建议为优先静态评估。

ccfos/huatuo, cespare/xxhash, cloudflare/cfssl, moby/buildkit, neuvector/neuvector, podman-container-tools/buildah

AMD64 符号 `writeBlocks`，41 条指令。上游文件 `vendor/github.com/cespare/xxhash/v2/xxhash_amd64.s`、`xxhash_amd64.s`。

ARM64 符号 `writeBlocks`，28 条指令。上游文件 `vendor/github.com/cespare/xxhash/v2/xxhash_arm64.s`、`xxhash_arm64.s`。

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 ccfos/huatuo, cespare/xxhash, cloudflare/cfssl, moby/buildkit, neuvector/neuvector, podman-container-tools/buildah。
- ARM64 项目包括 ccfos/huatuo, cespare/xxhash, cloudflare/cfssl, moby/buildkit, neuvector/neuvector, podman-container-tools/buildah。
