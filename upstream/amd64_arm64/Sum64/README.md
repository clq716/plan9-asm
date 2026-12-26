# `Sum64`

[第二轮首页](../../README.md) · [完整索引](../../index.csv) · [另一分类中的同名目录](../../amd64/Sum64/README.md)

分类 `amd64_arm64`，共 1 个实现，1 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_xxhash_and_5_more`](linux_xxhash_and_5_more/) | `xxhash` | [Sum64_amd64.s](linux_xxhash_and_5_more/Sum64_amd64.s) | [Sum64_arm64.s](linux_xxhash_and_5_more/Sum64_arm64.s) | 未标注 | 是 | [测试与基准](linux_xxhash_and_5_more/function_test.go) |

## `linux_xxhash_and_5_more` · `Sum64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/Sum64/v_f043370235664ee1/) · [来源元数据](../../archive/amd64_arm64/Sum64/v_f043370235664ee1/meta.json)

原始签名 `func([]byte)(uint64)`，归档平台 `linux`。后续建议为优先静态评估。

ccfos/huatuo, cespare/xxhash, cloudflare/cfssl, moby/buildkit, neuvector/neuvector, podman-container-tools/buildah

AMD64 符号 `Sum64`，124 条指令。上游文件 `vendor/github.com/cespare/xxhash/v2/xxhash_amd64.s`、`xxhash_amd64.s`。

ARM64 符号 `Sum64`，110 条指令。上游文件 `vendor/github.com/cespare/xxhash/v2/xxhash_arm64.s`、`xxhash_arm64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- AMD64 与 ARM64，Psiphon-Labs/psiphon-tunnel-core, klauspost/compress, podman-container-tools/buildah, skycoin/skycoin，原包 `xxhash`，原实现 `v_c4acabf9698741ce`。
- AMD64 与 ARM64，ccfos/huatuo, moby/buildkit, neuvector/neuvector, u-root/u-root，原包 `xxhash`，原实现 `v_ccdfbd4330ca0b51`。

## 功能测试和性能基准

本次补充的实现适用于 linux。进入当前函数目录后，可分别执行以下两条命令。验证范围见语料首页。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

[分版本入口](versions_test.go) 仅运行当前系统对应的已接入版本。每个版本在独立模块内计时。要单独运行一个版本，可进入下方测试文件所在目录。

- `linux_xxhash_and_5_more` [用例](linux_xxhash_and_5_more/function_test.go)，来源 [xxhash_test.go](../../../../go-asm-corpus-extracted/projects/cespare/xxhash/src/xxhash_test.go)。提取上游无种子已知答案，补齐独立多尺寸基准和汇编引用的常量。
