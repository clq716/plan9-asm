# `Hash64`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 1 个实现，1 个关联原始直接测试或基准。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_parquet_go_aeshash`](linux_parquet_go_aeshash/) | `aeshash` | [Hash64_amd64.s](linux_parquet_go_aeshash/Hash64_amd64.s) | 无 | 未标注 | 是 | [测试与基准](linux_parquet_go_aeshash/function_test.go) |

## `linux_parquet_go_aeshash` · `Hash64`

[第一轮切片、配置及关联测试](../../archive/amd64/Hash64/v_03b9d2e33e8f1073/) · [来源元数据](../../archive/amd64/Hash64/v_03b9d2e33e8f1073/meta.json)

原始签名 `func(uint64,uintptr)(uintptr)`，归档平台 `linux`。后续建议为优先静态评估。

parquet-go/parquet-go

AMD64 符号 `Hash64`，12 条指令。上游文件 `hashprobe/aeshash/aeshash_amd64.s`。

## 功能测试和性能基准

进入当前函数目录后可运行以下命令。各版本的平台和验证结果见本页及语料首页。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

[分版本入口](versions_test.go) 仅运行当前系统对应的已接入版本。每个版本在独立模块内计时。要单独运行一个版本，可进入下方测试文件所在目录。

- `linux_parquet_go_aeshash` [用例](linux_parquet_go_aeshash/function_test.go)，来源 [aeshash_test.go](../../../../go-asm-corpus-extracted/projects/parquet-go/parquet-go/src/hashprobe/aeshash/aeshash_test.go)。沿用上游固定种子和已知结果，补齐单值汇编基准。要求 AES、SSSE3、SSE4.1。
