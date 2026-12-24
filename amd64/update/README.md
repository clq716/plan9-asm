# `update`

[第二轮首页](../../README.md) · [完整索引](../../index.csv) · [另一分类中的同名目录](../../amd64_arm64/update/README.md)

分类 `amd64`，共 1 个实现，0 个关联原始直接测试或基准。见[跨项目去重记录](../../reports/cross-project-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_crypto_and_7_more`](linux_crypto_and_7_more/) | `poly1305` | [update_amd64.s](linux_crypto_and_7_more/update_amd64.s) | 无 | 未标注 | 否 | [测试与基准](linux_crypto_and_7_more/function_test.go) |

## `linux_crypto_and_7_more` · `update`

[第一轮切片、配置及关联测试](../../archive/amd64/update/v_e950cbad1e3d444e/) · [来源元数据](../../archive/amd64/update/v_e950cbad1e3d444e/meta.json)

原始签名 `func(*macState,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core, akira-init1/ChannelTerm, golang/crypto, golang/go, moby/buildkit, podman-container-tools/buildah, t8y2/motty, u-root/u-root

AMD64 符号 `update`，77 条指令。上游文件 `internal/poly1305/sum_amd64.s`、`src/vendor/golang.org/x/crypto/internal/poly1305/sum_amd64.s`、`third_party/golang.org/x/crypto/internal/poly1305/sum_amd64.s`、`third_party/xcrypto/internal/poly1305/sum_amd64.s`、`vendor/golang.org/x/crypto/internal/poly1305/sum_amd64.s`。

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 Psiphon-Labs/psiphon-tunnel-core, akira-init1/ChannelTerm, bytedance/tango, cloudflare/cfssl, cloudflare/go, eolinker/goku_lite, golang/crypto, golang/go, moby/buildkit, podman-container-tools/buildah, seccome/Ehoney, t8y2/motty, u-root/u-root。

## 功能测试和性能基准

在当前目录运行，单独测试某个版本时可进入表中用例文件所在的目录。

~~~bash
go test -v
go test -run '^$' -bench=. -benchmem
~~~

## 同名实现补充用例

[Linux 验证记录](../../reports/linux-only-20261222/README.md) · [按实现查看结果](../../reports/linux-only-20261222/index.html)

- [`linux_crypto_and_7_more`](linux_crypto_and_7_more/function_test.go)　复用上游 72 组 Poly1305 测试向量和原始初值，检查对齐与非对齐更新后的标签，并以 updateGeneric 核对 16 字节分块边界。基准只计时 update。 Linux AMD64 功能通过并已产出基准。
