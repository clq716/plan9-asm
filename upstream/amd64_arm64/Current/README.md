# `Current`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `hosttid` | [Current_amd64.s](Current_amd64.s) | [Current_arm64.s](Current_arm64.s) | 未标注 | 否 | 仅源码 |

## `Current`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/Current/v_868fea53d3571bcf/) · [来源元数据](../../archive/amd64_arm64/Current/v_868fea53d3571bcf/meta.json)

原始签名 `func()(uint64)`，归档平台 `linux`。后续建议为按依赖环境单列。

ProjectClash/Clash-Legacy

AMD64 符号 `Current`，6 条指令。上游文件 `third_party/gvisor/pkg/hosttid/hosttid_asm_impl_amd64.s`。

ARM64 符号 `Current`，5 条指令。上游文件 `third_party/gvisor/pkg/hosttid/hosttid_asm_impl_arm64.s`。

amd64 从 TLS 或 g 寄存器读取 goroutine 状态，MOVQ TLS, AX | arm64 从 TLS 或 g 寄存器读取 goroutine 状态，MOVD g, R0
