# `getG`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `tool` | [getG_amd64.s](getG_amd64.s) | [getG_arm64.s](getG_arm64.s) | 未标注 | 否 | 仅源码 |

## `getG`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/getG/v_57ef579705d9a119/) · [来源元数据](../../archive/amd64_arm64/getG/v_57ef579705d9a119/meta.json)

原始签名 `func()(unsafe.Pointer) unsafe=unsafe`，归档平台 `linux`。后续建议为按依赖环境单列。

bytedance/mockey

AMD64 符号 `getG`，3 条指令。上游文件 `internal/tool/goroutine_amd64.s`。

ARM64 符号 `getG`，2 条指令。上游文件 `internal/tool/goroutine_arm64.s`。

amd64 从 TLS 或 g 寄存器读取 goroutine 状态，MOVQ (TLS), AX | arm64 从 TLS 或 g 寄存器读取 goroutine 状态，MOVD g, ret+0(FP)
