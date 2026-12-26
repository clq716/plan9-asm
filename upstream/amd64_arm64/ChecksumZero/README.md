# `ChecksumZero`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，1 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `xxh32` | [ChecksumZero_amd64.s](ChecksumZero_amd64.s) | [ChecksumZero_arm64.s](ChecksumZero_arm64.s) | 未标注 | 是 | [测试与基准](function_test.go) |

## `ChecksumZero`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/ChecksumZero/v_dc482fc5a4ae8260/) · [来源元数据](../../archive/amd64_arm64/ChecksumZero/v_dc482fc5a4ae8260/meta.json)

原始签名 `func([]byte)(uint32)`，归档平台 `linux`。后续建议为优先静态评估。

pierrec/lz4

AMD64 符号 `ChecksumZero`，80 条指令。上游文件 `internal/xxh32/xxh32zero_amd64.s`。

ARM64 符号 `ChecksumZero`，67 条指令。上游文件 `internal/xxh32/xxh32zero_arm64.s`。

## 功能测试和性能基准

本次补充的实现适用于 linux。进入当前函数目录后，可分别执行以下两条命令。仅完成静态整理，未编译或运行。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

- `当前目录` [用例](function_test.go)，来源 [xxh32zero_diff_test.go](../../../../go-asm-corpus-extracted/projects/pierrec/lz4/src/internal/xxh32/xxh32zero_diff_test.go)。提取 TestChecksumZeroVsGo 和原始纯 Go 对照，基准直接处理 64 KiB 数据。
