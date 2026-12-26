# `v2Sqrt`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 1 个实现，1 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `cryptonight` | [v2Sqrt_amd64.s](v2Sqrt_amd64.s) | 无 | 未标注 | 是 | [测试与基准](function_test.go) |

## `v2Sqrt`

[第一轮切片、配置及关联测试](../../archive/amd64/v2Sqrt/v_cdcd569ec023b147/) · [来源元数据](../../archive/amd64/v2Sqrt/v_cdcd569ec023b147/meta.json)

原始签名 `func(uint64)(uint64)`，归档平台 `linux`。后续建议为优先静态评估。

Ptkatz/OrcaC2

AMD64 符号 `v2Sqrt`，26 条指令。上游文件 `Orca_Puppet/pkg/go-engine/crypto/cryptonight/arith_amd64.s`、`Orca_Server/pkg/go-engine/crypto/cryptonight/arith_amd64.s`。

## 功能测试和性能基准

本次补充的实现适用于 linux。进入当前函数目录后，可分别执行以下两条命令。仅完成静态整理，未编译或运行。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

- `当前目录` [用例](function_test.go)，来源 [arith_test.go](../../../../go-asm-corpus-extracted/projects/Ptkatz/OrcaC2/src/Orca_Puppet/pkg/go-engine/crypto/cryptonight/arith_test.go)。保留上游固定答案和整数边界两侧断言，将超过 35 亿次的遍历改为 18 个确定性边界采样。
