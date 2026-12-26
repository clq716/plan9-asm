# `rtsigprocmask`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 2 个实现，0 个关联原始直接测试或基准。见[跨项目去重记录](../../../reports/cross-project-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_biscuit`](linux_biscuit/) | `runtime` | [rtsigprocmask_amd64.s](linux_biscuit/rtsigprocmask_amd64.s) | [rtsigprocmask_arm64.s](linux_biscuit/rtsigprocmask_arm64.s) | 未标注 | 否 | 仅源码 |
| [`linux_golang_go`](linux_golang_go/) | `runtime` | [rtsigprocmask_amd64.s](linux_golang_go/rtsigprocmask_amd64.s) | [rtsigprocmask_arm64.s](linux_biscuit/rtsigprocmask_arm64.s) · [入口](linux_golang_go/rtsigprocmask_arm64.s) | 未标注 | 否 | 仅源码 |

共用正文的版本保留各自汇编入口。头文件按入口目录查找。复制时保留整个函数目录及其相对路径。

## `linux_biscuit` · `rtsigprocmask`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/rtsigprocmask/v_6900da8e4a708881/) · [来源元数据](../../archive/amd64_arm64/rtsigprocmask/v_6900da8e4a708881/meta.json)

原始签名 `func(int32,*sigset,*sigset,int32)()`，归档平台 `linux`。后续建议为按依赖环境单列。

mit-pdos/biscuit

AMD64 符号 `rtsigprocmask`，14 条指令。上游文件 `src/runtime/sys_linux_amd64.s`。

ARM64 符号 `rtsigprocmask`，11 条指令。上游文件 `src/runtime/sys_linux_arm64.s`。

amd64 正文直接引用 runtime·hackmode

AMD64 SYSCALL、ARM64 SVC，依赖内核系统调用 ABI

原始平台条件见 `os_linux.go；sys_linux_amd64.s；sys_linux_arm64.s`。

## `linux_golang_go` · `rtsigprocmask`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/rtsigprocmask/v_fec3e52c47a824ee/) · [来源元数据](../../archive/amd64_arm64/rtsigprocmask/v_fec3e52c47a824ee/meta.json)

原始签名 `func(int32,*sigset,*sigset,int32)()`，归档平台 `linux`。后续建议为按依赖环境单列。

golang/go

AMD64 符号 `rtsigprocmask`，10 条指令。上游文件 `src/runtime/sys_linux_amd64.s`。

ARM64 符号 `rtsigprocmask`，11 条指令。上游文件 `src/runtime/sys_linux_arm64.s`。

原包为 runtime，正文未确认直接运行时状态或辅助符号依赖

AMD64 SYSCALL、ARM64 SVC，依赖内核系统调用 ABI

原始平台条件见 `os_linux.go；sys_linux_amd64.s；sys_linux_arm64.s`。

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 golang/go, seccome/Ehoney, zboya/golang_runtime_reading。
- ARM64 项目包括 golang/go, seccome/Ehoney, zboya/golang_runtime_reading。
