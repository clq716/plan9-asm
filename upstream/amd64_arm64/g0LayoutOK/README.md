# `g0LayoutOK`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，1 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `log` | [g0LayoutOK_amd64.s](g0LayoutOK_amd64.s) | [g0LayoutOK_arm64.s](g0LayoutOK_arm64.s) | 未标注 | 是 | [测试与基准](function_test.go) |

## `g0LayoutOK`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/g0LayoutOK/v_3cf09736ba2fedd3/) · [来源元数据](../../archive/amd64_arm64/g0LayoutOK/v_3cf09736ba2fedd3/meta.json)

原始签名 `func(uintptr)(bool)`，归档平台 `linux`。后续建议为按依赖环境单列。

phuslu/log

AMD64 符号 `g0LayoutOK`，31 条指令。上游文件 `fasttime_amd64.s`。

ARM64 符号 `g0LayoutOK`，27 条指令。上游文件 `fasttime_arm64.s`。

amd64 按 Go 内部 g、m 布局检查 R14 中的当前 g，读取 0x30(R14) 和 0xb8(BX) | arm64 从 TLS 或 g 寄存器读取 goroutine 状态，MOVD 48(g), R21

原始平台条件见 `//go:build linux && (amd64 || arm64) && go1.25 && !go1.28；//go:build linux && go1.25 && !go1.28`。

## 功能测试和性能基准

本次补充的实现适用于 linux。进入当前函数目录后，可分别执行以下两条命令。仅完成静态整理，未编译或运行。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

- `当前目录` [用例](function_test.go)，来源 [fasttime_test.go](../../../../go-asm-corpus-extracted/projects/phuslu/log/src/fasttime_test.go)。提取原始线程绑定、当前 m 和错误 m 参数检查，保留 Go 1.25 至 1.27 限制。
