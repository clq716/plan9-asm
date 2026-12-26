# `raise`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 2 个实现，0 个关联原始直接测试或基准。见[跨项目去重记录](../../../reports/cross-project-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_biscuit`](linux_biscuit/) | `runtime` | [raise_amd64.s](linux_biscuit/raise_amd64.s) | [raise_arm64.s](linux_biscuit/raise_arm64.s) | 未标注 | 否 | 仅源码 |
| [`linux_golang_go`](linux_golang_go/) | `runtime` | [raise_amd64.s](linux_golang_go/raise_amd64.s) | [raise_arm64.s](linux_golang_go/raise_arm64.s) | 未标注 | 否 | 仅源码 |

## `linux_biscuit` · `raise`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/raise/v_c24dd31d2adf8c10/) · [来源元数据](../../archive/amd64_arm64/raise/v_c24dd31d2adf8c10/meta.json)

原始签名 `func(uint32)()`，归档平台 `linux`。后续建议为按依赖环境单列。

mit-pdos/biscuit

AMD64 符号 `raise`，7 条指令。上游文件 `src/runtime/sys_linux_amd64.s`。

ARM64 符号 `raise`，7 条指令。上游文件 `src/runtime/sys_linux_arm64.s`。

原包为 runtime，正文未确认直接运行时状态或辅助符号依赖

AMD64 SYSCALL、ARM64 SVC，依赖内核系统调用 ABI

原始平台条件见 `os_linux.go；sys_linux_amd64.s；sys_linux_arm64.s`。

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 mit-pdos/biscuit, zboya/golang_runtime_reading。
- ARM64 项目包括 mit-pdos/biscuit, zboya/golang_runtime_reading。

## `linux_golang_go` · `raise`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/raise/v_e5b152c7f8fc3742/) · [来源元数据](../../archive/amd64_arm64/raise/v_e5b152c7f8fc3742/meta.json)

原始签名 `func(uint32)()`，归档平台 `linux`。后续建议为按依赖环境单列。

golang/go

AMD64 符号 `raise`，11 条指令。上游文件 `src/runtime/sys_linux_amd64.s`。

ARM64 符号 `raise`，11 条指令。上游文件 `src/runtime/sys_linux_arm64.s`。

原包为 runtime，正文未确认直接运行时状态或辅助符号依赖

AMD64 SYSCALL、ARM64 SVC，依赖内核系统调用 ABI

原始平台条件见 `os_linux.go；sys_linux_amd64.s；sys_linux_arm64.s`。

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 golang/go, seccome/Ehoney。
- ARM64 项目包括 golang/go, seccome/Ehoney。
