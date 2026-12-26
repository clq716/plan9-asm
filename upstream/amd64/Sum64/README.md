# `Sum64`

[第二轮首页](../../README.md) · [完整索引](../../index.csv) · [另一分类中的同名目录](../../amd64_arm64/Sum64/README.md)

分类 `amd64`，共 4 个实现，2 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_parquet_go`](linux_parquet_go/) | `xxhash` | [Sum64_amd64.s](linux_parquet_go/Sum64_amd64.s) | 无 | 未标注 | 是 | [测试与基准](linux_parquet_go/function_test.go) |
| [`linux_goku_lite_and_2_more`](linux_goku_lite_and_2_more/) | `xxhash` | [Sum64_amd64.s](linux_goku_lite_and_2_more/Sum64_amd64.s) | 无 | 未标注 | 是 | [测试与基准](linux_goku_lite_and_2_more/function_test.go) |
| [`当前目录`](./) | `matfuncs` | [SumAVX64_amd64.s](SumAVX64_amd64.s) | 无 | AVX | 否 | 函数组 |
| [`当前目录`](./) | `matfuncs` | [SumSSE64_amd64.s](SumSSE64_amd64.s) | 无 | SSE | 否 | 函数组 |

## `linux_parquet_go` · `Sum64`

[第一轮切片、配置及关联测试](../../archive/amd64/Sum64/v_31628e7ddc08ad2e/) · [来源元数据](../../archive/amd64/Sum64/v_31628e7ddc08ad2e/meta.json)

原始签名 `func([]byte)(uint64)`，归档平台 `linux`。后续建议为优先静态评估。

parquet-go/parquet-go

AMD64 符号 `Sum64`，127 条指令。上游文件 `bloom/xxhash/xxhash_amd64.s`。

## `linux_goku_lite_and_2_more` · `Sum64`

[第一轮切片、配置及关联测试](../../archive/amd64/Sum64/v_65144a45bd9084e1/) · [来源元数据](../../archive/amd64/Sum64/v_65144a45bd9084e1/meta.json)

原始签名 `func([]byte)(uint64)`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core, eolinker/goku_lite, seccome/Ehoney

AMD64 符号 `Sum64`，127 条指令。上游文件 `pkg/mod/github.com/cespare/xxhash/v2@v2.1.1/xxhash_amd64.s`、`vendor/github.com/cespare/xxhash/v2/xxhash_amd64.s`、`vendor/github.com/cespare/xxhash/xxhash_amd64.s`。

## `SumAVX64`

[第一轮切片、配置及关联测试](../../archive/amd64/SumAVX64/v_f1a58410bc35536e/) · [来源元数据](../../archive/amd64/SumAVX64/v_f1a58410bc35536e/meta.json)

原始签名 `func([]float64)(float64)`，归档平台 `linux`。后续建议为优先静态评估。

nlpodyssey/spago

AMD64 符号 `SumAVX64`，65 条指令。上游文件 `mat/internal/matfuncs/sum_amd64.s`。

projects/nlpodyssey/spago/src/mat/internal/matfuncs/sum_amd64.go:11,17、第 28 行，Sum64 调用同一函数变量 sum64，包初始化时按 CPU 特性选择同签名实现。

## `SumSSE64`

[第一轮切片、配置及关联测试](../../archive/amd64/SumSSE64/v_d811366931b1bca1/) · [来源元数据](../../archive/amd64/SumSSE64/v_d811366931b1bca1/meta.json)

原始签名 `func([]float64)(float64)`，归档平台 `linux`。后续建议为优先静态评估。

nlpodyssey/spago

AMD64 符号 `SumSSE64`，70 条指令。上游文件 `mat/internal/matfuncs/sum_amd64.s`。

projects/nlpodyssey/spago/src/mat/internal/matfuncs/sum_amd64.go:11,17、第 28 行，Sum64 调用同一函数变量 sum64，包初始化时按 CPU 特性选择同签名实现。

## 功能测试和性能基准

本次补充的实现适用于 linux。进入当前函数目录后，可分别执行以下两条命令。仅完成静态整理，未编译或运行。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

[分版本入口](versions_test.go) 仅运行当前系统对应的已接入版本。每个版本在独立模块内计时。要单独运行一个版本，可进入下方测试文件所在目录。

当前目录中原有的 SSE、AVX 测试也会执行。

- `linux_goku_lite_and_2_more` [用例](linux_goku_lite_and_2_more/function_test.go)，来源 `xxhash_test.go`。提取上游无种子已知答案，补齐独立多尺寸基准和汇编引用的常量。

- `linux_parquet_go` [用例](linux_parquet_go/function_test.go)，来源 [xxhash_test.go](../../../../go-asm-corpus-extracted/projects/parquet-go/parquet-go/src/bloom/xxhash/xxhash_test.go)。提取上游无种子已知答案，补齐独立多尺寸基准。
