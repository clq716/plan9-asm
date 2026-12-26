# `gfP12MovCond`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，1 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `bn256` | [gfP12MovCond_amd64.s](gfP12MovCond_amd64.s) | [gfP12MovCond_arm64.s](gfP12MovCond_arm64.s) | 未标注 | 是 | [测试与基准](function_test.go) |

## `gfP12MovCond`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/gfP12MovCond/v_2989fda04a1878cb/) · [来源元数据](../../archive/amd64_arm64/gfP12MovCond/v_2989fda04a1878cb/meta.json)

原始签名 `func(*gfP12,*gfP12,*gfP12,int)()`，归档平台 `linux`。后续建议为优先静态评估。

emmansun/gmsm

AMD64 符号 `gfP12MovCond`，231 条指令。上游文件 `internal/sm9/bn256/select_amd64.s`。

ARM64 符号 `gfP12MovCond`，50 条指令。上游文件 `internal/sm9/bn256/select_arm64.s`。

## 功能测试和性能基准

本次补充的实现适用于 linux。进入当前函数目录后，可分别执行以下两条命令。仅完成静态整理，未编译或运行。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

- `当前目录` [用例](function_test.go)，来源 [diff_test.go](../../../../go-asm-corpus-extracted/projects/emmansun/gmsm/src/internal/sm9/bn256/diff_test.go)。移植 TestDiffSelectCopy，检查两种选择条件和同址写回。
