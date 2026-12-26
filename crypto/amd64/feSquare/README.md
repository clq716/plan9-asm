# `feSquare`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，2 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_tango_and_psiphon_tunnel_core`](linux_tango_and_psiphon_tunnel_core/) | `field` | [feSquare_amd64.s](linux_tango_and_psiphon_tunnel_core/feSquare_amd64.s) | 无 | 未标注 | 是 | 独立版本 |
| [`linux_cloudflare_go_and_cfssl`](linux_cloudflare_go_and_cfssl/) | `field` | [feSquare_amd64.s](linux_cloudflare_go_and_cfssl/feSquare_amd64.s) | 无 | 未标注 | 是 | [测试与基准](linux_cloudflare_go_and_cfssl/function_test.go) |

## `linux_tango_and_psiphon_tunnel_core` · `feSquare`

[第一轮切片、配置及关联测试](../../archive/amd64/feSquare/v_88ab9be2bff61e54/) · [来源元数据](../../archive/amd64/feSquare/v_88ab9be2bff61e54/meta.json)

原始签名 `func(*Element,*Element)()`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core, bytedance/tango

AMD64 符号 `feSquare`，128 条指令。上游文件 `src/crypto/internal/fips140/edwards25519/field/fe_amd64.s`、`vendor/filippo.io/edwards25519/field/fe_amd64.s`。

## `linux_cloudflare_go_and_cfssl` · `feSquare`

[第一轮切片、配置及关联测试](../../archive/amd64/feSquare/v_9f0928e16817e378/) · [来源元数据](../../archive/amd64/feSquare/v_9f0928e16817e378/meta.json)

原始签名 `func(*Element,*Element)()`，归档平台 `linux`。后续建议为优先静态评估。

cloudflare/cfssl, cloudflare/go

AMD64 符号 `feSquare`，118 条指令。上游文件 `src/crypto/internal/edwards25519/field/fe_amd64.s`、`vendor/golang.org/x/crypto/curve25519/internal/field/fe_amd64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，cloudflare/cfssl，原包 `field`，原实现 `v_51b398f992d88e64`。

## 功能测试和性能基准

本次补充的实现适用于 linux。进入当前函数目录后，可分别执行以下两条命令。验证范围见语料首页。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

[分版本入口](versions_test.go) 仅运行当前系统对应的已接入版本。每个版本在独立模块内计时。要单独运行一个版本，可进入下方测试文件所在目录。

- `linux_cloudflare_go_and_cfssl` [用例](linux_cloudflare_go_and_cfssl/function_test.go)，来源 [fe_test.go](../../../../go-asm-corpus-extracted/projects/cloudflare/go/src/src/crypto/internal/edwards25519/field/fe_test.go)。从同一实现的 cloudflare/go 来源移植 TestFeSquare，保留原地操作、通用 Go 实现对照和结果范围检查。
