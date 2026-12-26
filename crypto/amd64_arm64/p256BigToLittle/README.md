# `p256BigToLittle`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 3 个实现，1 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_gmsm_sm2ec`](linux_gmsm_sm2ec/) | `sm2ec` | [p256BigToLittle_amd64.s](linux_gmsm_sm2ec/p256BigToLittle_amd64.s) | [p256BigToLittle_arm64.s](linux_gmsm_sm2ec/p256BigToLittle_arm64.s) | 未标注 | 是 | [测试与基准](linux_gmsm_sm2ec/function_test.go) |
| [`linux_cloudflare_go_nistec`](linux_cloudflare_go_nistec/) | `nistec` | [p256BigToLittle_amd64.s](linux_cloudflare_go_nistec/p256BigToLittle_amd64.s) | [p256BigToLittle_arm64.s](linux_cloudflare_go_nistec/p256BigToLittle_arm64.s) | 未标注 | 否 | [测试与基准](linux_cloudflare_go_nistec/function_test.go) |
| [`linux_ehoney_elliptic`](linux_ehoney_elliptic/) | `elliptic` | [p256BigToLittle_amd64.s](linux_ehoney_elliptic/p256BigToLittle_amd64.s) | [p256BigToLittle_arm64.s](linux_ehoney_elliptic/p256BigToLittle_arm64.s) | 未标注 | 否 | [测试与基准](linux_ehoney_elliptic/function_test.go) |

## `linux_gmsm_sm2ec` · `p256BigToLittle`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/p256BigToLittle/v_9c9e4b8a2ae44fb5/) · [来源元数据](../../archive/amd64_arm64/p256BigToLittle/v_9c9e4b8a2ae44fb5/meta.json)

原始签名 `func(*p256Element,*[32]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

emmansun/gmsm

AMD64 符号 `p256BigToLittle`，15 条指令。上游文件 `internal/sm2ec/p256_common_amd64.s`。

ARM64 符号 `p256BigToLittle`，9 条指令。上游文件 `internal/sm2ec/p256_asm_arm64.s`。

## `linux_cloudflare_go_nistec` · `p256BigToLittle`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/p256BigToLittle/v_b8a6aaa9d7f0cf3c/) · [来源元数据](../../archive/amd64_arm64/p256BigToLittle/v_b8a6aaa9d7f0cf3c/meta.json)

原始签名 `func(*p256Element,*[32]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

cloudflare/go

AMD64 符号 `p256BigToLittle`，15 条指令。上游文件 `src/crypto/internal/nistec/p256_asm_amd64.s`。

ARM64 符号 `p256BigToLittle`，11 条指令。上游文件 `src/crypto/internal/nistec/p256_asm_arm64.s`。

## `linux_ehoney_elliptic` · `p256BigToLittle`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/p256BigToLittle/v_b8e3ad22690d0051/) · [来源元数据](../../archive/amd64_arm64/p256BigToLittle/v_b8e3ad22690d0051/meta.json)

原始签名 `func([]uint64,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

seccome/Ehoney

AMD64 符号 `p256BigToLittle`，15 条指令。上游文件 `tool/go/src/crypto/elliptic/p256_asm_amd64.s`。

ARM64 符号 `p256BigToLittle`，11 条指令。上游文件 `tool/go/src/crypto/elliptic/p256_asm_arm64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，mit-pdos/biscuit, zboya/golang_runtime_reading，原包 `elliptic`，原实现 `v_c271ab224e3ec026`。

## 功能测试和性能基准

进入当前函数目录后可运行以下命令。各版本的平台和验证结果见本页及语料首页。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

[分版本入口](versions_test.go) 仅运行当前系统对应的已接入版本。每个版本在独立模块内计时。要单独运行一个版本，可进入下方测试文件所在目录。

- `linux_gmsm_sm2ec` [用例](linux_gmsm_sm2ec/function_test.go)，来源 [adx_vectors_test.go](../../../../go-asm-corpus-extracted/projects/emmansun/gmsm/src/internal/sm2ec/adx_vectors_test.go)。提取原测试的 32 字节输入转换步骤，使用标准库独立核对字节序，另补基准。

## 同名实现补充用例

[Linux 验证记录](../../../reports/linux-only-20261222/README.md) · [按实现查看结果](../../../reports/linux-only-20261222/index.html)

- [`linux_cloudflare_go_nistec`](linux_cloudflare_go_nistec/function_test.go)　数组指针接口。用 encoding/binary 核对 32 字节输入的字序、零值、全一、顺序字节和固定种子样本，并检查输入不变。 Linux 双架构 功能通过并已产出基准。
- [`linux_ehoney_elliptic`](linux_ehoney_elliptic/function_test.go)　切片接口。用 encoding/binary 核对 32 字节输入的字序、零值、全一、顺序字节和固定种子样本，并检查输入不变。 Linux 双架构 功能通过并已产出基准。
