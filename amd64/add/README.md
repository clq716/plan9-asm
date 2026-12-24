# `add`

[第二轮首页](../../README.md) · [完整索引](../../index.csv) · [另一分类中的同名目录](../../amd64_arm64/add/README.md)

分类 `amd64`，共 3 个实现，2 个关联原始直接测试或基准。见[跨项目去重记录](../../reports/cross-project-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_celo_blockchain_bls12377`](linux_celo_blockchain_bls12377/) | `bls12377` | [add_amd64.s](linux_celo_blockchain_bls12377/add_amd64.s) | 无 | 未标注 | 是 | [测试与基准](linux_celo_blockchain_bls12377/function_test.go) |
| [`linux_quorum_and_go_wallet_sdk_bls12381`](linux_quorum_and_go_wallet_sdk_bls12381/) | `bls12381` | [add_amd64.s](linux_quorum_and_go_wallet_sdk_bls12381/body/add_amd64.s) · [入口](linux_quorum_and_go_wallet_sdk_bls12381/add_amd64.s) | 无 | 未标注 | 是 | [测试与基准](linux_quorum_and_go_wallet_sdk_bls12381/function_test.go) |
| [`linux_scion_hub`](linux_scion_hub/) | `hub` | [add_amd64.s](linux_scion_hub/add_amd64.s) | 无 | 未标注 | 否 | [测试与基准](linux_scion_hub/function_test.go) |

共用正文的版本保留各自汇编入口。头文件按入口目录查找。复制时保留整个函数目录及其相对路径。

下列来源的独立测试使用不同的 Go 参考实现，复用表中汇编正文，不单独计入实现数。

- [linux_celo_blockchain_bls12381](testdata/linux_celo_blockchain_bls12381/function_test.go) 使用 `linux_quorum_and_go_wallet_sdk_bls12381` 的汇编。

## `linux_scion_hub` · `add`

[第一轮切片、配置及关联测试](../../archive/amd64/add/v_0c32cb14d1aeef1d/) · [来源元数据](../../archive/amd64/add/v_0c32cb14d1aeef1d/meta.json)

原始签名 `func(int,int)(int)`，归档平台 `linux`。后续建议为优先静态评估。

GoogleCloudPlatform/scion

AMD64 符号 `add`，4 条指令。上游文件 `hack/pkgmove/testdata/asm/in/hub/add_amd64.s`。

## `linux_quorum_and_go_wallet_sdk_bls12381` · `add`

[第一轮切片、配置及关联测试](../../archive/amd64/add/v_2cd7f40ae7446633/) · [来源元数据](../../archive/amd64/add/v_2cd7f40ae7446633/meta.json)

原始签名 `func(*fe,*fe,*fe)()`，归档平台 `linux`。后续建议为优先静态评估。

Consensys-inc-archive/quorum, okx/go-wallet-sdk

AMD64 符号 `add`，46 条指令。上游文件 `crypto/bls12381/arithmetic_x86.s`、`crypto/go-ethereum/crypto/bls12381/arithmetic_x86.s`。

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 Consensys-inc-archive/quorum, celo-org/celo-blockchain, okx/go-wallet-sdk。

## `linux_celo_blockchain_bls12377` · `add`

[第一轮切片、配置及关联测试](../../archive/amd64/add/v_bfdbdde7c83237af/) · [来源元数据](../../archive/amd64/add/v_bfdbdde7c83237af/meta.json)

原始签名 `func(*fe,*fe,*fe)()`，归档平台 `linux`。后续建议为优先静态评估。

celo-org/celo-blockchain

AMD64 符号 `add`，46 条指令。上游文件 `crypto/bls12377/arithmetic_x86.s`。

## 功能测试和性能基准

进入当前函数目录后可运行以下命令。各版本的平台和验证结果见本页及语料首页。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

[分版本入口](versions_test.go) 仅运行当前系统对应的已接入版本。每个版本在独立模块内计时。要单独运行一个版本，可进入下方测试文件所在目录。

- `linux_quorum_and_go_wallet_sdk_bls12381` [用例](linux_quorum_and_go_wallet_sdk_bls12381/function_test.go)，来源 [fp_test.go](../../../go-asm-corpus-extracted/projects/Consensys-inc-archive/quorum/src/crypto/bls12381/fp_test.go)。移植 TestFpAdditionCrossAgainstBigInt 的大整数对照。默认构建通过 include 载入原汇编，原有标签仍可用。

## 同名实现补充用例

[Linux 验证记录](../../reports/linux-only-20261222/README.md) · [按实现查看结果](../../reports/linux-only-20261222/index.html)

- [`linux_scion_hub`](linux_scion_hub/function_test.go)　与 Go 同类型运算对照，覆盖异号、不对称操作数、零和有符号溢出，基准固定一个操作数。 Linux AMD64 功能通过并已产出基准。
