# `MultiSum64Uint128`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 1 个实现，1 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `xxhash` | [MultiSum64Uint128_amd64.s](MultiSum64Uint128_amd64.s) | 无 | 未标注 | 是 | [测试与基准](function_test.go) |

## `MultiSum64Uint128`

[第一轮切片、配置及关联测试](../../archive/amd64/MultiSum64Uint128/v_03e3f540abb7f351/) · [来源元数据](../../archive/amd64/MultiSum64Uint128/v_03e3f540abb7f351/meta.json)

原始签名 `func([]uint64,[][16]byte)(int)`，归档平台 `linux`。后续建议为优先静态评估。

parquet-go/parquet-go

AMD64 符号 `MultiSum64Uint128`，139 条指令。上游文件 `bloom/xxhash/sum64uint_amd64.s`。

## 功能测试和性能基准

本次补充的实现适用于 linux。进入当前函数目录后，可分别执行以下两条命令。仅完成静态整理，未编译或运行。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

- `当前目录` [用例](function_test.go)，来源 [sum64uint_test.go](../../../../go-asm-corpus-extracted/projects/parquet-go/parquet-go/src/bloom/xxhash/sum64uint_test.go)。提取上游逐元素对照和 4 KiB 基准，引入同项目纯 Go 对照，补充固定边界。按 CPU 标志开启 AVX-512 分支。
