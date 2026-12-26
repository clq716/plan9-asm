# `matchLen`

[第二轮首页](../../README.md) · [完整索引](../../index.csv) · [另一分类中的同名目录](../../amd64_arm64/matchLen/README.md)

分类 `amd64`，共 1 个实现，0 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_buildah_and_2_more`](linux_buildah_and_2_more/) | `zstd` | [matchLen_amd64.s](linux_buildah_and_2_more/matchLen_amd64.s) | 无 | 未标注 | 否 | [测试与基准](linux_buildah_and_2_more/function_test.go) |

## `linux_buildah_and_2_more` · `matchLen`

[第一轮切片、配置及关联测试](../../archive/amd64/matchLen/v_53585a5bef28d6c8/) · [来源元数据](../../archive/amd64/matchLen/v_53585a5bef28d6c8/meta.json)

原始签名 `func([]byte,[]byte)(int)`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core, podman-container-tools/buildah, skycoin/skycoin

AMD64 符号 `matchLen`，39 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/matchlen_amd64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，moby/buildkit, neuvector/neuvector, u-root/u-root，原包 `zstd`，原实现 `v_be1b5b1fe3ba66fe`。
- 仅 AMD64，ccfos/huatuo，原包 `zstd`，原实现 `v_8b5b8777f7c3c7d2`。

## 功能测试和性能基准

在当前目录运行，单独测试某个版本时可进入表中用例文件所在的目录。

~~~bash
go test -v
go test -run '^$' -bench=. -benchmem
~~~

## 同名实现补充用例

[Linux 验证记录](../../../reports/linux-only-20261222/README.md) · [按实现查看结果](../../../reports/linux-only-20261222/index.html)

- [`linux_buildah_and_2_more`](linux_buildah_and_2_more/function_test.go)　使用非空首切片和等长或更长的第二切片，检查每个可能的首次差异位置、非对齐偏移、相同切片及多种尾长。 Linux AMD64 功能通过并已产出基准。
