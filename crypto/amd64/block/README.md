# `block`

[第二轮首页](../../README.md) · [完整索引](../../index.csv) · [另一分类中的同名目录](../../amd64_arm64/block/README.md)

分类 `amd64`，共 13 个实现，5 个关联原始直接测试或基准。见[跨项目去重记录](../../../reports/cross-project-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_biscuit_and_2_more_sha256`](linux_biscuit_and_2_more_sha256/) | `sha256` | [block_amd64.s](linux_biscuit_and_2_more_sha256/block_amd64.s) | 无 | 未标注 | 是 | [测试与基准](linux_biscuit_and_2_more_sha256/function_test.go) |
| [`linux_biscuit_and_2_more_sha512`](linux_biscuit_and_2_more_sha512/) | `sha512` | [blockAMD64_amd64.s](linux_biscuit_and_2_more_sha512/blockAMD64_amd64.s) | 无 | AMD64 | 否 | 仅源码 |
| [`linux_biscuit_and_2_more_sha512`](linux_biscuit_and_2_more_sha512/) | `sha512` | [blockAVX2_amd64.s](linux_biscuit_and_2_more_sha512/blockAVX2_amd64.s) | 无 | AVX2 | 否 | 仅源码 |
| [`linux_biscuit_and_golang_runtime_reading_md5`](linux_biscuit_and_golang_runtime_reading_md5/) | `md5` | [block_amd64.s](linux_biscuit_and_golang_runtime_reading_md5/block_amd64.s) | 无 | 未标注 | 是 | [测试与基准](linux_biscuit_and_golang_runtime_reading_md5/function_test.go) |
| [`linux_cfssl_sha1`](linux_cfssl_sha1/) | `sha1` | [block_amd64.s](linux_cfssl_sha1/block_amd64.s) | 无 | 未标注 | 是 | [测试与基准](linux_cfssl_sha1/function_test.go) |
| [`linux_cfssl_sha256`](linux_cfssl_sha256/) | `sha256` | [block_amd64.s](linux_cfssl_sha256/block_amd64.s) | 无 | 未标注 | 否 | [测试与基准](linux_cfssl_sha256/function_test.go) |
| [`linux_cfssl_sha512`](linux_cfssl_sha512/) | `sha512` | [block_amd64.s](linux_cfssl_sha512/block_amd64.s) | 无 | 未标注 | 否 | [测试与基准](linux_cfssl_sha512/function_test.go) |
| [`linux_cloudflare_go_notsha256`](linux_cloudflare_go_notsha256/) | `notsha256` | [block_amd64.s](linux_cloudflare_go_notsha256/block_amd64.s) | 无 | 未标注 | 是 | [测试与基准](linux_cloudflare_go_notsha256/function_test.go) |
| [`linux_cloudflare_go_sha256`](linux_cloudflare_go_sha256/) | `sha256` | [block_amd64.s](linux_cloudflare_go_sha256/block_amd64.s) | 无 | 未标注 | 是 | [测试与基准](linux_cloudflare_go_sha256/function_test.go) |
| [`linux_golang_go_and_2_more_sha256`](linux_golang_go_and_2_more_sha256/) | `sha256` | [blockAVX2_amd64.s](linux_golang_go_and_2_more_sha256/blockAVX2_amd64.s) | 无 | AVX2 | 否 | 仅源码 |
| [`linux_golang_go_and_2_more_sha256`](linux_golang_go_and_2_more_sha256/) | `sha256` | [blockSHANI_amd64.s](linux_golang_go_and_2_more_sha256/blockSHANI_amd64.s) | 无 | SHANI | 否 | 仅源码 |
| [`linux_golang_go_and_tango_sha1`](linux_golang_go_and_tango_sha1/) | `sha1` | [blockAVX2_amd64.s](linux_golang_go_and_tango_sha1/blockAVX2_amd64.s) | 无 | AVX2 | 否 | 仅源码 |
| [`linux_golang_go_and_tango_sha1`](linux_golang_go_and_tango_sha1/) | `sha1` | [blockSHANI_amd64.s](linux_golang_go_and_tango_sha1/blockSHANI_amd64.s) | 无 | SHANI | 否 | 仅源码 |

## `linux_cfssl_sha512` · `block`

[第一轮切片、配置及关联测试](../../archive/amd64/block/v_1615c5606b5fb72f/) · [来源元数据](../../archive/amd64/block/v_1615c5606b5fb72f/meta.json)

原始签名 `func(*digest,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

cloudflare/cfssl

AMD64 符号 `block`，4487 条指令。上游文件 `scan/crypto/sha512/sha512block_amd64.s`。

## `linux_cloudflare_go_sha256` · `block`

[第一轮切片、配置及关联测试](../../archive/amd64/block/v_368d62b291895f71/) · [来源元数据](../../archive/amd64/block/v_368d62b291895f71/meta.json)

原始签名 `func(*digest,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

cloudflare/go

AMD64 符号 `block`，4763 条指令。上游文件 `src/crypto/sha256/sha256block_amd64.s`。

## `linux_cloudflare_go_notsha256` · `block`

[第一轮切片、配置及关联测试](../../archive/amd64/block/v_4e79e5119b8dc232/) · [来源元数据](../../archive/amd64/block/v_4e79e5119b8dc232/meta.json)

原始签名 `func(*digest,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

cloudflare/go

AMD64 符号 `block`，3479 条指令。上游文件 `src/cmd/internal/notsha256/sha256block_amd64.s`。

## `linux_cfssl_sha256` · `block`

[第一轮切片、配置及关联测试](../../archive/amd64/block/v_82e9fe286b6969c4/) · [来源元数据](../../archive/amd64/block/v_82e9fe286b6969c4/meta.json)

原始签名 `func(*digest,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

cloudflare/cfssl

AMD64 符号 `block`，3479 条指令。上游文件 `scan/crypto/sha256/sha256block_amd64.s`。

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 cloudflare/cfssl, mit-dci/lit。

## `linux_cfssl_sha1` · `block`

[第一轮切片、配置及关联测试](../../archive/amd64/block/v_90aa0301e5be467a/) · [来源元数据](../../archive/amd64/block/v_90aa0301e5be467a/meta.json)

原始签名 `func(*digest,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

cloudflare/cfssl

AMD64 符号 `block`，1265 条指令。上游文件 `scan/crypto/sha1/sha1block_amd64.s`。

## `linux_biscuit_and_2_more_sha256` · `block`

[第一轮切片、配置及关联测试](../../archive/amd64/block/v_a711110f99fa4ee8/) · [来源元数据](../../archive/amd64/block/v_a711110f99fa4ee8/meta.json)

原始签名 `func(*digest,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

mit-pdos/biscuit, seccome/Ehoney, zboya/golang_runtime_reading

AMD64 符号 `block`，4581 条指令。上游文件 `src/crypto/sha256/sha256block_amd64.s`、`tool/go/src/crypto/sha256/sha256block_amd64.s`。

## `linux_biscuit_and_golang_runtime_reading_md5` · `block`

[第一轮切片、配置及关联测试](../../archive/amd64/block/v_c609e9c6728da7e1/) · [来源元数据](../../archive/amd64/block/v_c609e9c6728da7e1/meta.json)

原始签名 `func(*digest,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

mit-pdos/biscuit, zboya/golang_runtime_reading

AMD64 符号 `block`，630 条指令。上游文件 `src/crypto/md5/md5block_amd64.s`。

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 cloudflare/cfssl, mit-pdos/biscuit, zboya/golang_runtime_reading。

## `linux_biscuit_and_2_more_sha512` · `blockAMD64`

[第一轮切片、配置及关联测试](../../archive/amd64/blockAMD64/v_64ef379b788bd728/) · [来源元数据](../../archive/amd64/blockAMD64/v_64ef379b788bd728/meta.json)

原始签名 `func(*digest,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

mit-pdos/biscuit, seccome/Ehoney, zboya/golang_runtime_reading

AMD64 符号 `blockAMD64`，4487 条指令。上游文件 `src/crypto/sha512/sha512block_amd64.s`、`tool/go/src/crypto/sha512/sha512block_amd64.s`。

projects/mit-pdos/biscuit/src/src/crypto/sha512/sha512block_amd64.go:15，同一来源包、同一组 Go 声明和相同签名，按指令集版本并列展示。

## `linux_biscuit_and_2_more_sha512` · `blockAVX2`

[第一轮切片、配置及关联测试](../../archive/amd64/blockAVX2/v_28292831d2077124/) · [来源元数据](../../archive/amd64/blockAVX2/v_28292831d2077124/meta.json)

原始签名 `func(*digest,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

mit-pdos/biscuit, seccome/Ehoney, zboya/golang_runtime_reading

AMD64 符号 `blockAVX2`，875 条指令。上游文件 `src/crypto/sha512/sha512block_amd64.s`、`tool/go/src/crypto/sha512/sha512block_amd64.s`。

projects/mit-pdos/biscuit/src/src/crypto/sha512/sha512block_amd64.go:12，同一来源包、同一组 Go 声明和相同签名，按指令集版本并列展示。

## `linux_golang_go_and_2_more_sha256` · `blockAVX2`

[第一轮切片、配置及关联测试](../../archive/amd64/blockAVX2/v_9e39aa9061168949/) · [来源元数据](../../archive/amd64/blockAVX2/v_9e39aa9061168949/meta.json)

原始签名 `func(*Digest,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core, bytedance/tango, golang/go

AMD64 符号 `blockAVX2`，1100 条指令。上游文件 `src/crypto/internal/fips140/sha256/sha256block_amd64.s`、`vendor/github.com/Psiphon-Labs/psiphon-tls/internal/fips140/sha256/sha256block_amd64.s`。

projects/Psiphon-Labs/psiphon-tunnel-core/src/vendor/github.com/Psiphon-Labs/psiphon-tls/internal/fips140/sha256/sha256block_amd64.go:23，同一来源包、同一组 Go 声明和相同签名，按指令集版本并列展示。

## `linux_golang_go_and_tango_sha1` · `blockAVX2`

[第一轮切片、配置及关联测试](../../archive/amd64/blockAVX2/v_cfce721ce1067bac/) · [来源元数据](../../archive/amd64/blockAVX2/v_cfce721ce1067bac/meta.json)

原始签名 `func(*digest,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

bytedance/tango, golang/go

AMD64 符号 `blockAVX2`，1722 条指令。上游文件 `src/crypto/sha1/sha1block_amd64.s`。

projects/bytedance/tango/src/src/crypto/sha1/sha1block_amd64.go:15，同一来源包、同一组 Go 声明和相同签名，按指令集版本并列展示。

## `linux_golang_go_and_2_more_sha256` · `blockSHANI`

[第一轮切片、配置及关联测试](../../archive/amd64/blockSHANI/v_6a0a2c4e75011ee0/) · [来源元数据](../../archive/amd64/blockSHANI/v_6a0a2c4e75011ee0/meta.json)

原始签名 `func(*Digest,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core, bytedance/tango, golang/go

AMD64 符号 `blockSHANI`，180 条指令。上游文件 `src/crypto/internal/fips140/sha256/sha256block_amd64.s`、`vendor/github.com/Psiphon-Labs/psiphon-tls/internal/fips140/sha256/sha256block_amd64.s`。

projects/Psiphon-Labs/psiphon-tunnel-core/src/vendor/github.com/Psiphon-Labs/psiphon-tls/internal/fips140/sha256/sha256block_amd64.go:26，同一来源包、同一组 Go 声明和相同签名，按指令集版本并列展示。

## `linux_golang_go_and_tango_sha1` · `blockSHANI`

[第一轮切片、配置及关联测试](../../archive/amd64/blockSHANI/v_7b3dff4098e307ec/) · [来源元数据](../../archive/amd64/blockSHANI/v_7b3dff4098e307ec/meta.json)

原始签名 `func(*digest,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

bytedance/tango, golang/go

AMD64 符号 `blockSHANI`，142 条指令。上游文件 `src/crypto/sha1/sha1block_amd64.s`。

projects/bytedance/tango/src/src/crypto/sha1/sha1block_amd64.go:18，同一来源包、同一组 Go 声明和相同签名，按指令集版本并列展示。

## 功能测试和性能基准

进入当前函数目录后可运行以下命令。各版本的平台和验证结果见本页及语料首页。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

[分版本入口](versions_test.go) 仅运行当前系统对应的已接入版本。每个版本在独立模块内计时。要单独运行一个版本，可进入下方测试文件所在目录。

- `linux_biscuit_and_2_more_sha256` [用例](linux_biscuit_and_2_more_sha256/function_test.go)，来源 [sha256_test.go](../../../../go-asm-corpus-extracted/projects/mit-pdos/biscuit/src/src/crypto/sha256/sha256_test.go)。移植 TestBlockGeneric 和原同包纯 Go 对照，保留 20 块输入并补充 1、2、3 块，基准仅调用汇编。

- `linux_biscuit_and_golang_runtime_reading_md5` [用例](linux_biscuit_and_golang_runtime_reading_md5/function_test.go)，来源 [md5_test.go](../../../../go-asm-corpus-extracted/projects/mit-pdos/biscuit/src/src/crypto/md5/md5_test.go)。移植 TestBlockGeneric 和原同包纯 Go 对照，保留 20 块输入并补充 1、2、3 块，基准仅调用汇编。

- `linux_cfssl_sha1` [用例](linux_cfssl_sha1/function_test.go)，来源 [sha1_test.go](../../../../go-asm-corpus-extracted/projects/cloudflare/cfssl/src/scan/crypto/sha1/sha1_test.go)。移植 TestBlockGeneric 和原同包纯 Go 对照，保留 20 块输入并补充 1、2、3 块，基准仅调用汇编。

- `linux_cloudflare_go_notsha256` [用例](linux_cloudflare_go_notsha256/function_test.go)，来源 [sha256_test.go](../../../../go-asm-corpus-extracted/projects/cloudflare/go/src/src/cmd/internal/notsha256/sha256_test.go)。移植 TestBlockGeneric 和原同包纯 Go 对照，保留 20 块输入并补充 1、2、3 块，基准仅调用汇编。

- `linux_cloudflare_go_sha256` [用例](linux_cloudflare_go_sha256/function_test.go)，来源 [sha256_test.go](../../../../go-asm-corpus-extracted/projects/cloudflare/go/src/src/crypto/sha256/sha256_test.go)。移植 TestBlockGeneric 和原同包纯 Go 对照，保留 20 块输入并补充 1、2、3 块，基准仅调用汇编。

## 同名实现补充用例

[Linux 验证记录](../../../reports/linux-only-20261222/README.md) · [按实现查看结果](../../../reports/linux-only-20261222/index.html)

- [`linux_cfssl_sha256`](linux_cfssl_sha256/function_test.go)　提取原项目 sha256 分块实现和摘要状态，核对空输入、整块、块尾和非对齐输入的完整状态。基准连续处理 20 块。 Linux AMD64 功能通过并已产出基准。
- [`linux_cfssl_sha512`](linux_cfssl_sha512/function_test.go)　提取原项目 sha512 分块实现和摘要状态，核对空输入、整块、块尾和非对齐输入的完整状态。基准连续处理 20 块。 Linux AMD64 功能通过并已产出基准。
- 这里新增的是两个 `block` 实现。表内 `blockAMD64`、`blockAVX2` 和 `blockSHANI` 属于其他原函数名，仍缺用例。
