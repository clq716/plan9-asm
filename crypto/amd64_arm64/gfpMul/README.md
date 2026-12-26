# `gfpMul`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 6 个实现，5 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_quorum_and_go_wallet_sdk_bn256`](linux_quorum_and_go_wallet_sdk_bn256/) | `bn256` | [gfpMul_amd64.s](linux_quorum_and_go_wallet_sdk_bn256/body/gfpMul_amd64.s) · [入口](linux_quorum_and_go_wallet_sdk_bn256/gfpMul_amd64.s) | [gfpMul_arm64.s](linux_quorum_and_go_wallet_sdk_bn256/body/gfpMul_arm64.s) · [入口](linux_quorum_and_go_wallet_sdk_bn256/gfpMul_arm64.s) | 未标注 | 是 | 独立版本 |
| [`linux_gmsm_bn256`](linux_gmsm_bn256/) | `bn256` | [gfpMul_amd64.s](linux_gmsm_bn256/gfpMul_amd64.s) | [gfpMul_arm64.s](linux_gmsm_bn256/gfpMul_arm64.s) | 未标注 | 是 | 独立版本 |
| [`linux_kyber_bn254`](linux_kyber_bn254/) | `bn254` | [gfpMul_amd64.s](linux_bor_and_go_ethereum_bn256/body/gfpMul_amd64.s) · [入口](linux_kyber_bn254/gfpMul_amd64.s) | [gfpMul_arm64.s](linux_quorum_and_go_wallet_sdk_bn256/body/gfpMul_arm64.s) · [入口](linux_kyber_bn254/gfpMul_arm64.s) | 未标注 | 否 | [测试与基准](linux_kyber_bn254/function_test.go) |
| [`linux_bn256`](linux_bn256/) | `bn256` | [gfpMul_amd64.s](linux_bor_and_go_ethereum_bn256/body/gfpMul_amd64.s) · [入口](linux_bn256/gfpMul_amd64.s) | [gfpMul_arm64.s](linux_bn256/gfpMul_arm64.s) | 未标注 | 是 | 独立版本 |
| [`linux_kyber_bn256`](linux_kyber_bn256/) | `bn256` | [gfpMul_amd64.s](linux_quorum_and_go_wallet_sdk_bn256/body/gfpMul_amd64.s) · [入口](linux_kyber_bn256/gfpMul_amd64.s) | [gfpMul_arm64.s](linux_kyber_bn256/gfpMul_arm64.s) | 未标注 | 是 | 独立版本 |
| [`linux_bor_and_go_ethereum_bn256`](linux_bor_and_go_ethereum_bn256/) | `bn256` | [gfpMul_amd64.s](linux_bor_and_go_ethereum_bn256/body/gfpMul_amd64.s) · [入口](linux_bor_and_go_ethereum_bn256/gfpMul_amd64.s) | [gfpMul_arm64.s](linux_bor_and_go_ethereum_bn256/gfpMul_arm64.s) | 未标注 | 是 | 独立版本 |

表中正文可由多个版本共用。“入口”链接指向保留本版本构建条件的汇编文件。头文件按各自入口所在目录查找。

## `linux_quorum_and_go_wallet_sdk_bn256` · `gfpMul`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/gfpMul/v_67e842cd2736695b/) · [来源元数据](../../archive/amd64_arm64/gfpMul/v_67e842cd2736695b/meta.json)

原始签名 `func(*gfP,*gfP,*gfP)()`，归档平台 `linux`。后续建议为优先静态评估。

Consensys-inc-archive/quorum, okx/go-wallet-sdk

AMD64 符号 `gfpMul`，489 条指令。上游文件 `crypto/bn256/cloudflare/gfp_amd64.s`、`crypto/go-ethereum/crypto/bn256/cloudflare/gfp_amd64.s`。

ARM64 符号 `gfpMul`，196 条指令。上游文件 `crypto/bn256/cloudflare/gfp_arm64.s`、`crypto/go-ethereum/crypto/bn256/cloudflare/gfp_arm64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- AMD64 与 ARM64，celo-org/celo-blockchain，原包 `bn256`，原实现 `v_9681ef06c2b50ab6`。
- AMD64 与 ARM64，microsoft/Forerunner，原包 `bn256`，原实现 `v_7e7d84386f06f2d8`。

## `linux_gmsm_bn256` · `gfpMul`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/gfpMul/v_6cbc538adfb119e7/) · [来源元数据](../../archive/amd64_arm64/gfpMul/v_6cbc538adfb119e7/meta.json)

原始签名 `func(*gfP,*gfP,*gfP)()`，归档平台 `linux`。后续建议为优先静态评估。

emmansun/gmsm

AMD64 符号 `gfpMul`，386 条指令。上游文件 `internal/sm9/bn256/gfp_cmn_amd64.s`。

ARM64 符号 `gfpMul`，162 条指令。上游文件 `internal/sm9/bn256/gfp_arm64.s`。

## `linux_kyber_bn254` · `gfpMul`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/gfpMul/v_ac463d9bf916dfe0/) · [来源元数据](../../archive/amd64_arm64/gfpMul/v_ac463d9bf916dfe0/meta.json)

原始签名 `func(*gfP,*gfP,*gfP)()`，归档平台 `linux`。后续建议为优先静态评估。

dedis/kyber

AMD64 符号 `gfpMul`，489 条指令。上游文件 `pairing/bn254/gfp_amd64.s`。

ARM64 符号 `gfpMul`，196 条指令。上游文件 `pairing/bn254/gfp_arm64.s`。

## `linux_bn256` · `gfpMul`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/gfpMul/v_baa31132d9bb2c1a/) · [来源元数据](../../archive/amd64_arm64/gfpMul/v_baa31132d9bb2c1a/meta.json)

原始签名 `func(*gfP,*gfP,*gfP)()`，归档平台 `linux`。后续建议为优先静态评估。

cloudflare/bn256

AMD64 符号 `gfpMul`，489 条指令。上游文件 `gfp_amd64.s`。

ARM64 符号 `gfpMul`，197 条指令。上游文件 `gfp_arm64.s`。

## `linux_kyber_bn256` · `gfpMul`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/gfpMul/v_c7224cf0004b612c/) · [来源元数据](../../archive/amd64_arm64/gfpMul/v_c7224cf0004b612c/meta.json)

原始签名 `func(*gfP,*gfP,*gfP)()`，归档平台 `linux`。后续建议为优先静态评估。

dedis/kyber

AMD64 符号 `gfpMul`，489 条指令。上游文件 `pairing/bn256/gfp_amd64.s`。

ARM64 符号 `gfpMul`，197 条指令。上游文件 `pairing/bn256/gfp_arm64.s`。

## `linux_bor_and_go_ethereum_bn256` · `gfpMul`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/gfpMul/v_ca1d5f7093b855db/) · [来源元数据](../../archive/amd64_arm64/gfpMul/v_ca1d5f7093b855db/meta.json)

原始签名 `func(*gfP,*gfP,*gfP)()`，归档平台 `linux`。后续建议为优先静态评估。

0xPolygon/bor, ethereum/go-ethereum

AMD64 符号 `gfpMul`，489 条指令。上游文件 `crypto/bn256/cloudflare/gfp_amd64.s`。

ARM64 符号 `gfpMul`，196 条指令。上游文件 `crypto/bn256/cloudflare/gfp_arm64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- AMD64 与 ARM64，bnb-chain/bsc，原包 `bn256`，原实现 `v_f40d9c40c9d476f3`。

## 功能测试和性能基准

在当前目录运行，单独测试某个版本时可进入表中用例文件所在的目录。

~~~bash
go test -v
go test -run '^$' -bench=. -benchmem
~~~

## 同名实现补充用例

[Linux 验证记录](../../../reports/linux-only-20261222/README.md) · [按实现查看结果](../../../reports/linux-only-20261222/index.html)

- [`linux_kyber_bn254`](linux_kyber_bn254/function_test.go)　沿用 kyber BN254 的类型、常量和纯 Go 参考，比较零值、边界、多字输入及原地写回。AMD64 检查 CPU 支持后额外核对 BMI2 分支。基准使用当前平台的可用汇编分支。 Linux 双架构 功能通过并已产出基准。
