# `decomposeSubToR0Gamma32AVX2`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 1 个实现，1 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `mldsa` | [decomposeSubToR0Gamma32AVX2_amd64.s](decomposeSubToR0Gamma32AVX2_amd64.s) | 无 | 未标注 | 是 | [测试与基准](function_test.go) |

## `decomposeSubToR0Gamma32AVX2`

[第一轮切片、配置及关联测试](../../archive/amd64/decomposeSubToR0Gamma32AVX2/v_fbd321b63f380826/) · [来源元数据](../../archive/amd64/decomposeSubToR0Gamma32AVX2/v_fbd321b63f380826/meta.json)

原始签名 `func(*fieldElement,*fieldElement,*int32)()`，归档平台 `linux`。后续建议为优先静态评估。

emmansun/gmsm

AMD64 符号 `decomposeSubToR0Gamma32AVX2`，39 条指令。上游文件 `mldsa/field_amd64.s`。

## 功能测试和性能基准

本次补充的实现适用于 linux。进入当前函数目录后，可分别执行以下两条命令。仅完成静态整理，未编译或运行。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

- `当前目录` [用例](function_test.go)，来源 [field_amd64_test.go](../../../../go-asm-corpus-extracted/projects/emmansun/gmsm/src/mldsa/field_amd64_test.go)、[field_bench_amd64_test.go](../../../../go-asm-corpus-extracted/projects/emmansun/gmsm/src/mldsa/field_bench_amd64_test.go)。移植上游 AVX2 正确性用例和 Go 参考，提取上游 AVX2 基准。需 Linux/AMD64 和 AVX2。
