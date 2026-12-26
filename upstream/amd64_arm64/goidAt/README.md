# `goidAt`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，1 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `goroutineid` | [goidAt_amd64.s](goidAt_amd64.s) | [goidAt_arm64.s](goidAt_arm64.s) | 未标注 | 是 | [测试与基准](function_test.go) |

## `goidAt`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/goidAt/v_01fdbbf517add8b1/) · [来源元数据](../../archive/amd64_arm64/goidAt/v_01fdbbf517add8b1/meta.json)

原始签名 `func(uintptr)(uint64)`，归档平台 `linux`。后续建议为按依赖环境单列。

Pi-in-Go/PiG

AMD64 符号 `goidAt`，5 条指令。上游文件 `internal/goroutineid/goroutineid_amd64.s`。

ARM64 符号 `goidAt`，5 条指令。上游文件 `internal/goroutineid/goroutineid_arm64.s`。

amd64 从 TLS 或 g 寄存器读取 goroutine 状态，MOVQ (TLS), AX | arm64 从 TLS 或 g 寄存器读取 goroutine 状态，ADD g, R0, R0

原始平台条件见 `//go:build gc && (linux || darwin)；//go:build gc && (linux || darwin) && (amd64 || arm64)`。

## 功能测试和性能基准

本次补充的实现适用于 linux。进入当前函数目录后，可分别执行以下两条命令。仅完成静态整理，未编译或运行。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

- `当前目录` [用例](function_test.go)，来源 [fast_gc_test.go](../../../../go-asm-corpus-extracted/projects/Pi-in-Go/PiG/src/internal/goroutineid/fast_gc_test.go)。提取原项目 offsetProof 与 stackID 对照，偏移必须通过上游多协程一致性检查，未硬编码运行时偏移。
