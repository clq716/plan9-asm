# `Store8`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_ehoney`](linux_ehoney/) | `atomic` | [Store8_amd64.s](linux_ehoney/Store8_amd64.s) | [Store8_arm64.s](linux_ehoney/Store8_arm64.s) | 未标注 | 否 | 仅源码 |
## `linux_ehoney` · `Store8`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/Store8/v_ded1a638fe41b88f/) · [来源元数据](../../archive/amd64_arm64/Store8/v_ded1a638fe41b88f/meta.json)

原始签名 `func(*uint8,uint8)()`，归档平台 `linux`。后续建议为优先静态评估。

seccome/Ehoney

AMD64 符号 `Store8`，4 条指令。上游文件 `tool/go/src/runtime/internal/atomic/asm_amd64.s`。

ARM64 符号 `Store8`，4 条指令。上游文件 `tool/go/src/runtime/internal/atomic/atomic_arm64.s`。
