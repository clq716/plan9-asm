# `Hash32`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 1 个实现，1 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `aeshash` | [Hash32_amd64.s](Hash32_amd64.s) | 无 | 未标注 | 是 | [测试与基准](function_test.go) |

## `Hash32`

[第一轮切片、配置及关联测试](../../archive/amd64/Hash32/v_2094ec0041d3a8ef/) · [来源元数据](../../archive/amd64/Hash32/v_2094ec0041d3a8ef/meta.json)

原始签名 `func(uint32,uintptr)(uintptr)`，归档平台 `linux`。后续建议为优先静态评估。

parquet-go/parquet-go

AMD64 符号 `Hash32`，12 条指令。上游文件 `hashprobe/aeshash/aeshash_amd64.s`。

## 功能测试和性能基准

本次补充的实现适用于 linux。进入当前函数目录后，可分别执行以下两条命令。仅完成静态整理，未编译或运行。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

- `当前目录` [用例](function_test.go)，来源 [aeshash_test.go](../../../../go-asm-corpus-extracted/projects/parquet-go/parquet-go/src/hashprobe/aeshash/aeshash_test.go)。沿用上游固定种子和已知结果，补齐单值汇编基准。要求 AES、SSSE3、SSE4.1。
