# `signalHandler`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `safecopy` | [signalHandler_amd64.s](signalHandler_amd64.s) | [signalHandler_arm64.s](signalHandler_arm64.s) | 未标注 | 否 | 仅源码 |

## `signalHandler`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/signalHandler/v_b2781192372da505/) · [来源元数据](../../archive/amd64_arm64/signalHandler/v_b2781192372da505/meta.json)

原始签名 `func()()`，归档平台 `linux`。后续建议为按依赖环境单列。

ProjectClash/Clash-Legacy, gvisor/gvisor

AMD64 符号 `signalHandler`，56 条指令。上游文件 `pkg/safecopy/sighandler_amd64.s`、`third_party/gvisor/pkg/safecopy/sighandler_amd64.s`。

ARM64 符号 `signalHandler`，62 条指令。上游文件 `pkg/safecopy/sighandler_arm64.s`、`third_party/gvisor/pkg/safecopy/sighandler_arm64.s`。

按 Linux 信号上下文布局访问寄存器及 siginfo
