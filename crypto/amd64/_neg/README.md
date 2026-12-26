# `_neg`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。见[跨项目去重记录](../../../reports/cross-project-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_celo_blockchain_bls12377`](linux_celo_blockchain_bls12377/) | `bls12377` | [_neg_amd64.s](linux_celo_blockchain_bls12377/_neg_amd64.s) | 无 | 未标注 | 否 | 仅源码 |
| [`linux_quorum_and_go_wallet_sdk_bls12381`](linux_quorum_and_go_wallet_sdk_bls12381/) | `bls12381` | [_neg_amd64.s](linux_quorum_and_go_wallet_sdk_bls12381/body/_neg_amd64.s) · [入口](linux_quorum_and_go_wallet_sdk_bls12381/_neg_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

共用正文的版本保留各自汇编入口。头文件按入口目录查找。复制时保留整个函数目录及其相对路径。

## `linux_quorum_and_go_wallet_sdk_bls12381` · `_neg`

[第一轮切片、配置及关联测试](../../archive/amd64/_neg/v_2f03f2645d0f4fea/) · [来源元数据](../../archive/amd64/_neg/v_2f03f2645d0f4fea/meta.json)

原始签名 `func(*fe,*fe)()`，归档平台 `linux`。后续建议为优先静态评估。

Consensys-inc-archive/quorum, okx/go-wallet-sdk

AMD64 符号 `_neg`，21 条指令。上游文件 `crypto/bls12381/arithmetic_x86.s`、`crypto/go-ethereum/crypto/bls12381/arithmetic_x86.s`。

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 Consensys-inc-archive/quorum, celo-org/celo-blockchain, okx/go-wallet-sdk。

## `linux_celo_blockchain_bls12377` · `_neg`

[第一轮切片、配置及关联测试](../../archive/amd64/_neg/v_bd834081c95d668a/) · [来源元数据](../../archive/amd64/_neg/v_bd834081c95d668a/meta.json)

原始签名 `func(*fe,*fe)()`，归档平台 `linux`。后续建议为优先静态评估。

celo-org/celo-blockchain

AMD64 符号 `_neg`，21 条指令。上游文件 `crypto/bls12377/arithmetic_x86.s`。
