# `mul`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 3 个实现，0 个关联原始直接测试或基准。见[跨项目去重记录](../../../reports/cross-project-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_codeclass_and_2_more_curve25519`](linux_codeclass_and_2_more_curve25519/) | `curve25519` | [mul_amd64.s](linux_codeclass_and_2_more_curve25519/mul_amd64.s) | 无 | 未标注 | 否 | 仅源码 |
| [`linux_quorum_and_go_wallet_sdk_bls12381`](linux_quorum_and_go_wallet_sdk_bls12381/) | `bls12381` | [mulADX_amd64.s](linux_quorum_and_go_wallet_sdk_bls12381/body/mulADX_amd64.s) · [入口](linux_quorum_and_go_wallet_sdk_bls12381/mulADX_amd64.s) | 无 | ADX | 否 | 仅源码 |
| [`linux_quorum_and_go_wallet_sdk_bls12381`](linux_quorum_and_go_wallet_sdk_bls12381/) | `bls12381` | [mulNoADX_amd64.s](linux_quorum_and_go_wallet_sdk_bls12381/body/mulNoADX_amd64.s) · [入口](linux_quorum_and_go_wallet_sdk_bls12381/mulNoADX_amd64.s) | 无 | NOADX | 否 | 仅源码 |

共用正文的版本保留各自汇编入口。头文件按入口目录查找。复制时保留整个函数目录及其相对路径。

## `linux_codeclass_and_2_more_curve25519` · `mul`

[第一轮切片、配置及关联测试](../../archive/amd64/mul/v_d23f35c38874413a/) · [来源元数据](../../archive/amd64/mul/v_d23f35c38874413a/meta.json)

原始签名 `func(*[5]uint64,*[5]uint64,*[5]uint64)()`，归档平台 `linux`。后续建议为优先静态评估。

Golangltd/codeclass, mit-pdos/biscuit, zboya/golang_runtime_reading

AMD64 符号 `mul`，155 条指令。上游文件 `interface{}/src/golang.org/x/crypto/curve25519/mul_amd64.s`、`src/vendor/golang_org/x/crypto/curve25519/mul_amd64.s`。

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 BytomDAO/bytom, Golangltd/codeclass, eolinker/goku_lite, kubernetes-retired/contrib, mit-pdos/biscuit, seccome/Ehoney, zboya/golang_runtime_reading。

## `linux_quorum_and_go_wallet_sdk_bls12381` · `mulADX`

[第一轮切片、配置及关联测试](../../archive/amd64/mulADX/v_a962bc2902f29c77/) · [来源元数据](../../archive/amd64/mulADX/v_a962bc2902f29c77/meta.json)

原始签名 `func(*fe,*fe,*fe)()`，归档平台 `linux`。后续建议为优先静态评估。

Consensys-inc-archive/quorum, okx/go-wallet-sdk

AMD64 符号 `mulADX`，300 条指令。上游文件 `crypto/bls12381/arithmetic_x86.s`、`crypto/go-ethereum/crypto/bls12381/arithmetic_x86.s`。

projects/Consensys-inc-archive/quorum/src/crypto/bls12381/arithmetic_decl.go:84，同一来源包、同一组 Go 声明和相同签名，按指令集版本并列展示。

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 Consensys-inc-archive/quorum, celo-org/celo-blockchain, okx/go-wallet-sdk。

## `linux_quorum_and_go_wallet_sdk_bls12381` · `mulNoADX`

[第一轮切片、配置及关联测试](../../archive/amd64/mulNoADX/v_1d5612ff47a53560/) · [来源元数据](../../archive/amd64/mulNoADX/v_1d5612ff47a53560/meta.json)

原始签名 `func(*fe,*fe,*fe)()`，归档平台 `linux`。后续建议为优先静态评估。

Consensys-inc-archive/quorum, okx/go-wallet-sdk

AMD64 符号 `mulNoADX`，521 条指令。上游文件 `crypto/bls12381/arithmetic_x86.s`、`crypto/go-ethereum/crypto/bls12381/arithmetic_x86.s`。

projects/Consensys-inc-archive/quorum/src/crypto/bls12381/arithmetic_decl.go:81，同一来源包、同一组 Go 声明和相同签名，按指令集版本并列展示。

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 Consensys-inc-archive/quorum, celo-org/celo-blockchain, okx/go-wallet-sdk。
