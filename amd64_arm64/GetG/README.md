# `GetG`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `zenq` | [GetG_amd64.s](GetG_amd64.s) | [GetG_arm64.s](GetG_arm64.s) | 未标注 | 否 | 仅源码 |

## `GetG`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/GetG/v_1341b926f1efe750/) · [来源元数据](../../archive/amd64_arm64/GetG/v_1341b926f1efe750/meta.json)

原始签名 `func()(unsafe.Pointer) unsafe=unsafe`，归档平台 `linux`。后续建议为按依赖环境单列。

alphadose/ZenQ

AMD64 符号 `GetG`，4 条指令。上游文件 `asm_amd64.s`。

ARM64 符号 `GetG`，3 条指令。上游文件 `asm_arm64.s`。

amd64 从 TLS 或 g 寄存器读取 goroutine 状态，get_tls(CX) | arm64 从 TLS 或 g 寄存器读取 goroutine 状态，get_tls(R1)
