# `polySubAssignAVX2`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，2 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_gmsm_mlkem`](linux_gmsm_mlkem/) | `mlkem` | [polySubAssignAVX2_amd64.s](linux_gmsm_mlkem/polySubAssignAVX2_amd64.s) | 无 | 未标注 | 是 | [测试与基准](linux_gmsm_mlkem/function_test.go) |
| [`linux_gmsm_mldsa`](linux_gmsm_mldsa/) | `mldsa` | [polySubAssignAVX2_amd64.s](linux_gmsm_mldsa/polySubAssignAVX2_amd64.s) | 无 | 未标注 | 是 | [测试与基准](linux_gmsm_mldsa/function_test.go) |

## `linux_gmsm_mlkem` · `polySubAssignAVX2`

[第一轮切片、配置及关联测试](../../archive/amd64/polySubAssignAVX2/v_1d18519b17ea0a0b/) · [来源元数据](../../archive/amd64/polySubAssignAVX2/v_1d18519b17ea0a0b/meta.json)

原始签名 `func(*ringElement,*ringElement)()`，归档平台 `linux`。后续建议为优先静态评估。

emmansun/gmsm

AMD64 符号 `polySubAssignAVX2`，26 条指令。上游文件 `mlkem/field_amd64.s`。

## `linux_gmsm_mldsa` · `polySubAssignAVX2`

[第一轮切片、配置及关联测试](../../archive/amd64/polySubAssignAVX2/v_8415be79c3a96c54/) · [来源元数据](../../archive/amd64/polySubAssignAVX2/v_8415be79c3a96c54/meta.json)

原始签名 `func(*fieldElement,*fieldElement)()`，归档平台 `linux`。后续建议为优先静态评估。

emmansun/gmsm

AMD64 符号 `polySubAssignAVX2`，18 条指令。上游文件 `mldsa/field_amd64.s`。

## 功能测试和性能基准

本次补充的实现适用于 linux。进入当前函数目录后，可分别执行以下两条命令。仅完成静态整理，未编译或运行。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

[分版本入口](versions_test.go) 仅运行当前系统对应的已接入版本。每个版本在独立模块内计时。要单独运行一个版本，可进入下方测试文件所在目录。

- `linux_gmsm_mldsa` [用例](linux_gmsm_mldsa/function_test.go)，来源 [field_amd64_test.go](../../../../go-asm-corpus-extracted/projects/emmansun/gmsm/src/mldsa/field_amd64_test.go)、[field_bench_amd64_test.go](../../../../go-asm-corpus-extracted/projects/emmansun/gmsm/src/mldsa/field_bench_amd64_test.go)。移植上游 AVX2 正确性用例和 Go 参考，提取上游 AVX2 基准。需 Linux/AMD64 和 AVX2。

- `linux_gmsm_mlkem` [用例](linux_gmsm_mlkem/function_test.go)，来源 [field_amd64_test.go](../../../../go-asm-corpus-extracted/projects/emmansun/gmsm/src/mlkem/field_amd64_test.go)。移植上游 AVX2 正确性用例和 Go 参考，提取上游 AVX2 基准。需 Linux/AMD64 和 AVX2。
