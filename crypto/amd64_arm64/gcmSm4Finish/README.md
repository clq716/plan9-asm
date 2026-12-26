# `gcmSm4Finish`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，1 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `sm4` | [gcmSm4Finish_amd64.s](gcmSm4Finish_amd64.s) | [gcmSm4Finish_arm64.s](gcmSm4Finish_arm64.s) | 未标注 | 是 | [测试与基准](function_test.go) |

## `gcmSm4Finish`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/gcmSm4Finish/v_812d249512264c45/) · [来源元数据](../../archive/amd64_arm64/gcmSm4Finish/v_812d249512264c45/meta.json)

原始签名 `func(*[256]byte,*[16]byte,*[16]byte,uint64,uint64)()`，归档平台 `linux`。后续建议为优先静态评估。

emmansun/gmsm

AMD64 符号 `gcmSm4Finish`，42 条指令。上游文件 `internal/sm4/gcm_amd64.s`。

ARM64 符号 `gcmSm4Finish`，42 条指令。上游文件 `internal/sm4/gcm_arm64.s`。

## 功能测试和性能基准

本次补充的实现适用于 linux。进入当前函数目录后，可分别执行以下两条命令。仅完成静态整理，未编译或运行。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

- `当前目录` [用例](function_test.go)，来源 [sm4_gcm_asm_test.go](../../../../go-asm-corpus-extracted/projects/emmansun/gmsm/src/internal/sm4/sm4_gcm_asm_test.go)。移植与上游已知乘积表同密钥的 11 组输入及期望值，按架构选择表布局。
