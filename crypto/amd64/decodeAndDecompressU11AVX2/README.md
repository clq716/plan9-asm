# `decodeAndDecompressU11AVX2`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 1 个实现，1 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `mlkem` | [decodeAndDecompressU11AVX2_amd64.s](decodeAndDecompressU11AVX2_amd64.s) | 无 | 未标注 | 是 | [测试与基准](function_test.go) |

## `decodeAndDecompressU11AVX2`

[第一轮切片、配置及关联测试](../../archive/amd64/decodeAndDecompressU11AVX2/v_9de3b76bd21e28fe/) · [来源元数据](../../archive/amd64/decodeAndDecompressU11AVX2/v_9de3b76bd21e28fe/meta.json)

原始签名 `func([]ringElement,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

emmansun/gmsm

AMD64 符号 `decodeAndDecompressU11AVX2`，52 条指令。上游文件 `mlkem/field_amd64.s`。

## 功能测试和性能基准

本次补充的实现适用于 linux。进入当前函数目录后，可分别执行以下两条命令。仅完成静态整理，未编译或运行。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

- `当前目录` [用例](function_test.go)，来源 [field_amd64_test.go](../../../../go-asm-corpus-extracted/projects/emmansun/gmsm/src/mlkem/field_amd64_test.go)、[field_arm64_test.go](../../../../go-asm-corpus-extracted/projects/emmansun/gmsm/src/mlkem/field_arm64_test.go)。复用上游跨架构测试数据和 Go 参考，改接 AVX2 汇编，提取上游 AVX2 基准。需 Linux/AMD64 和 AVX2。
