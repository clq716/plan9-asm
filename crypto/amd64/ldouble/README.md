# `ldouble`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 1 个实现，1 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `bls12381` | [ldouble_amd64.s](ldouble_amd64.s) | 无 | 未标注 | 是 | [测试与基准](function_test.go) |

## `ldouble`

[第一轮切片、配置及关联测试](../../archive/amd64/ldouble/v_d02782d0aef101b0/) · [来源元数据](../../archive/amd64/ldouble/v_d02782d0aef101b0/meta.json)

原始签名 `func(*fe,*fe)()`，归档平台 `linux`。后续建议为优先静态评估。

Consensys-inc-archive/quorum, okx/go-wallet-sdk

AMD64 符号 `ldouble`，21 条指令。上游文件 `crypto/bls12381/arithmetic_x86.s`、`crypto/go-ethereum/crypto/bls12381/arithmetic_x86.s`。

## 功能测试和性能基准

本次补充的实现适用于 linux。进入当前函数目录后，可分别执行以下两条命令。仅完成静态整理，未编译或运行。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

- `当前目录` [用例](function_test.go)，来源 [fp_test.go](../../../../go-asm-corpus-extracted/projects/Consensys-inc-archive/quorum/src/crypto/bls12381/fp_test.go)。移植 TestFpLazyOperations 的无约减运算，使用固定宽度大整数核对。默认构建通过 include 载入原汇编，原有标签仍可用。
