# `StoreUint64`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，1 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `atomic` | [StoreUint64_amd64.s](StoreUint64_amd64.s) | [StoreUint64_arm64.s](StoreUint64_arm64.s) | 未标注 | 是 | 函数组 |

## `StoreUint64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/StoreUint64/v_f8cde31a44eccf3e/) · [来源元数据](../../archive/amd64_arm64/StoreUint64/v_f8cde31a44eccf3e/meta.json)

原始签名 `func(*uint64,uint64)()`，归档平台 `linux`。后续建议为优先静态评估。

mit-pdos/biscuit, zboya/golang_runtime_reading

AMD64 符号 `StoreUint64`，4 条指令。上游文件 `src/sync/atomic/asm_amd64.s`。

ARM64 符号 `StoreUint64`，4 条指令。上游文件 `src/sync/atomic/asm_arm64.s`。
