# `fSSE4`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 1 个实现，1 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_bor_and_4_more`](linux_bor_and_4_more/) | `blake2b` | [fSSE4_amd64.s](linux_bor_and_4_more/fSSE4_amd64.s) | 无 | 未标注 | 是 | [测试与基准](linux_bor_and_4_more/function_test.go) |

## `linux_bor_and_4_more` · `fSSE4`

[第一轮切片、配置及关联测试](../../archive/amd64/fSSE4/v_f7c9dac32557c149/) · [来源元数据](../../archive/amd64/fSSE4/v_f7c9dac32557c149/meta.json)

原始签名 `func(*[8]uint64,*[16]uint64,uint64,uint64,uint64,uint64)()`，归档平台 `linux`。后续建议为优先静态评估。

0xPolygon/bor, Consensys-inc-archive/quorum, celo-org/celo-blockchain, ethereum/go-ethereum, okx/go-wallet-sdk

AMD64 符号 `fSSE4`，1206 条指令。上游文件 `crypto/blake2b/blake2b_amd64.s`、`crypto/go-ethereum/crypto/blake2b/blake2b_amd64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，bnb-chain/bsc，原包 `blake2b`，原实现 `v_aa5f524b4285d469`。
- 仅 AMD64，erigontech/erigon，原包 `blake2b`，原实现 `v_055cd51559236b4f`。
- 仅 AMD64，dominant-strategies/go-quai, microsoft/Forerunner，原包 `blake2b`，原实现 `v_bc8ed0a1b3f5b653`。

## 功能测试和性能基准

本次补充的实现适用于 linux。进入当前函数目录后，可分别执行以下两条命令。验证范围见语料首页。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

[分版本入口](versions_test.go) 仅运行当前系统对应的已接入版本。每个版本在独立模块内计时。要单独运行一个版本，可进入下方测试文件所在目录。

- `linux_bor_and_4_more` [用例](linux_bor_and_4_more/function_test.go)，来源 [blake2b_f_test.go](../../../../go-asm-corpus-extracted/projects/0xPolygon/bor/src/crypto/blake2b/blake2b_f_test.go)。沿用上游 TestF 已知答案，直接调用 fSSE4 并补齐基准。要求 SSSE3 和 SSE4.1。
