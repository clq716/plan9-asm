# `gfpSub`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 3 个实现，3 个关联原始直接测试或基准。见[跨项目去重记录](../../../reports/cross-project-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_bor_and_go_ethereum_bn256`](linux_bor_and_go_ethereum_bn256/) | `bn256` | [gfpSub_amd64.s](linux_gmsm_bn256/body/gfpSub_amd64.s) · [入口](linux_bor_and_go_ethereum_bn256/gfpSub_amd64.s) | [gfpSub_arm64.s](linux_quorum_and_go_wallet_sdk_bn256/body/gfpSub_arm64.s) · [入口](linux_bor_and_go_ethereum_bn256/gfpSub_arm64.s) | 未标注 | 是 | [测试与基准](linux_bor_and_go_ethereum_bn256/function_test.go) |
| [`linux_gmsm_bn256`](linux_gmsm_bn256/) | `bn256` | [gfpSub_amd64.s](linux_gmsm_bn256/body/gfpSub_amd64.s) · [入口](linux_gmsm_bn256/gfpSub_amd64.s) | [gfpSub_arm64.s](linux_gmsm_bn256/gfpSub_arm64.s) | 未标注 | 是 | [测试与基准](linux_gmsm_bn256/function_test.go) |
| [`linux_quorum_and_go_wallet_sdk_bn256`](linux_quorum_and_go_wallet_sdk_bn256/) | `bn256` | [gfpSub_amd64.s](linux_quorum_and_go_wallet_sdk_bn256/body/gfpSub_amd64.s) · [入口](linux_quorum_and_go_wallet_sdk_bn256/gfpSub_amd64.s) | [gfpSub_arm64.s](linux_quorum_and_go_wallet_sdk_bn256/body/gfpSub_arm64.s) · [入口](linux_quorum_and_go_wallet_sdk_bn256/gfpSub_arm64.s) | 未标注 | 是 | [测试与基准](linux_quorum_and_go_wallet_sdk_bn256/function_test.go) |

共用正文的版本保留各自汇编入口。头文件按入口目录查找。复制时保留整个函数目录及其相对路径。

下列来源的独立测试使用不同的 Go 参考实现，复用表中汇编正文，不单独计入实现数。

- [linux_bn256](testdata/linux_bn256/function_test.go) 使用 `linux_bor_and_go_ethereum_bn256` 的汇编。
- [linux_kyber_bn256](testdata/linux_kyber_bn256/function_test.go) 使用 `linux_quorum_and_go_wallet_sdk_bn256` 的汇编。

## `linux_quorum_and_go_wallet_sdk_bn256` · `gfpSub`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/gfpSub/v_8d91ada129256153/) · [来源元数据](../../archive/amd64_arm64/gfpSub/v_8d91ada129256153/meta.json)

原始签名 `func(*gfP,*gfP,*gfP)()`，归档平台 `linux`。后续建议为优先静态评估。

Consensys-inc-archive/quorum, okx/go-wallet-sdk

AMD64 符号 `gfpSub`，29 条指令。上游文件 `crypto/bn256/cloudflare/gfp_amd64.s`、`crypto/go-ethereum/crypto/bn256/cloudflare/gfp_amd64.s`。

ARM64 符号 `gfpSub`，32 条指令。上游文件 `crypto/bn256/cloudflare/gfp_arm64.s`、`crypto/go-ethereum/crypto/bn256/cloudflare/gfp_arm64.s`。

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 Consensys-inc-archive/quorum, celo-org/celo-blockchain, dedis/kyber, microsoft/Forerunner, okx/go-wallet-sdk。
- ARM64 项目包括 Consensys-inc-archive/quorum, celo-org/celo-blockchain, dedis/kyber, microsoft/Forerunner, okx/go-wallet-sdk。

## `linux_bor_and_go_ethereum_bn256` · `gfpSub`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/gfpSub/v_9cb4f3ab61d19de1/) · [来源元数据](../../archive/amd64_arm64/gfpSub/v_9cb4f3ab61d19de1/meta.json)

原始签名 `func(*gfP,*gfP,*gfP)()`，归档平台 `linux`。后续建议为优先静态评估。

0xPolygon/bor, ethereum/go-ethereum

AMD64 符号 `gfpSub`，29 条指令。上游文件 `crypto/bn256/cloudflare/gfp_amd64.s`。

ARM64 符号 `gfpSub`，32 条指令。上游文件 `crypto/bn256/cloudflare/gfp_arm64.s`。

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 0xPolygon/bor, bnb-chain/bsc, cloudflare/bn256, dedis/kyber, ethereum/go-ethereum。
- ARM64 项目包括 0xPolygon/bor, bnb-chain/bsc, cloudflare/bn256, dedis/kyber, ethereum/go-ethereum。

## `linux_gmsm_bn256` · `gfpSub`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/gfpSub/v_bc5fc310da2f3f91/) · [来源元数据](../../archive/amd64_arm64/gfpSub/v_bc5fc310da2f3f91/meta.json)

原始签名 `func(*gfP,*gfP,*gfP)()`，归档平台 `linux`。后续建议为优先静态评估。

emmansun/gmsm

AMD64 符号 `gfpSub`，29 条指令。上游文件 `internal/sm9/bn256/gfp_cmn_amd64.s`。

ARM64 符号 `gfpSub`，32 条指令。上游文件 `internal/sm9/bn256/gfp_arm64.s`。
