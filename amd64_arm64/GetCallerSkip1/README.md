# `GetCallerSkip1`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `pc` | [GetCallerSkip1_amd64.s](GetCallerSkip1_amd64.s) | [GetCallerSkip1_arm64.s](GetCallerSkip1_arm64.s) | 未标注 | 否 | 仅源码 |

## `GetCallerSkip1`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/GetCallerSkip1/v_c4a4c6a920695df3/) · [来源元数据](../../archive/amd64_arm64/GetCallerSkip1/v_c4a4c6a920695df3/meta.json)

原始签名 `func()(uintptr)`，归档平台 `linux`。后续建议为优先静态评估。

bracesdev/errtrace

AMD64 符号 `GetCallerSkip1`，4 条指令。上游文件 `internal/pc/pc_amd64.s`。

ARM64 符号 `GetCallerSkip1`，4 条指令。上游文件 `internal/pc/pc_arm64.s`。

依赖调用栈帧指针，未确认直接运行时依赖
