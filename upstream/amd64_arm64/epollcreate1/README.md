# `epollcreate1`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，0 个关联原始直接测试或基准。见[跨项目去重记录](../../../reports/cross-project-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_ehoney`](linux_ehoney/) | `runtime` | [epollcreate1_amd64.s](linux_ehoney/epollcreate1_amd64.s) | [epollcreate1_arm64.s](linux_ehoney/epollcreate1_arm64.s) | 未标注 | 否 | 仅源码 |

## `linux_ehoney` · `epollcreate1`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/epollcreate1/v_dd44051d321b9142/) · [来源元数据](../../archive/amd64_arm64/epollcreate1/v_dd44051d321b9142/meta.json)

原始签名 `func(int32)(int32)`，归档平台 `linux`。后续建议为按依赖环境单列。

seccome/Ehoney

AMD64 符号 `epollcreate1`，5 条指令。上游文件 `tool/go/src/runtime/sys_linux_amd64.s`。

ARM64 符号 `epollcreate1`，5 条指令。上游文件 `tool/go/src/runtime/sys_linux_arm64.s`。

原包为 runtime，正文未确认直接运行时状态或辅助符号依赖

AMD64 SYSCALL、ARM64 SVC，依赖内核系统调用 ABI

原始平台条件见 `sys_linux_amd64.s；sys_linux_arm64.s；// +build linux`。

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 mit-pdos/biscuit, seccome/Ehoney, zboya/golang_runtime_reading。
- ARM64 项目包括 mit-pdos/biscuit, seccome/Ehoney, zboya/golang_runtime_reading。
