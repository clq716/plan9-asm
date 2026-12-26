# `write`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 2 个实现，0 个关联原始直接测试或基准。见[跨项目去重记录](../../../reports/cross-project-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_biscuit`](linux_biscuit/) | `runtime` | [write_amd64.s](linux_biscuit/write_amd64.s) | [write_arm64.s](linux_biscuit/write_arm64.s) | 未标注 | 否 | 仅源码 |
| [`linux_golang_runtime_reading`](linux_golang_runtime_reading/) | `runtime` | [write_amd64.s](linux_golang_runtime_reading/write_amd64.s) | [write_arm64.s](linux_biscuit/write_arm64.s) · [入口](linux_golang_runtime_reading/write_arm64.s) | 未标注 | 否 | 仅源码 |

共用正文的版本保留各自汇编入口。头文件按入口目录查找。复制时保留整个函数目录及其相对路径。
## `linux_biscuit` · `write`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/write/v_09a1fb9f575fd4f9/) · [来源元数据](../../archive/amd64_arm64/write/v_09a1fb9f575fd4f9/meta.json)

原始签名 `func(uintptr,unsafe.Pointer,int32)(int32) unsafe=unsafe`，归档平台 `linux`。后续建议为按依赖环境单列。

mit-pdos/biscuit

AMD64 符号 `write`，14 条指令。上游文件 `src/runtime/sys_linux_amd64.s`。

ARM64 符号 `write`，10 条指令。上游文件 `src/runtime/sys_linux_arm64.s`。

amd64 正文直接引用 runtime·hackmode

AMD64 SYSCALL、ARM64 SVC，依赖内核系统调用 ABI

原始平台条件见 `sys_linux_amd64.s；sys_linux_arm64.s；// +build !nacl；// +build !plan9；// +build !solaris；// +build !windows`。

## `linux_golang_runtime_reading` · `write`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/write/v_f70c4cb17d6f203a/) · [来源元数据](../../archive/amd64_arm64/write/v_f70c4cb17d6f203a/meta.json)

原始签名 `func(uintptr,unsafe.Pointer,int32)(int32) unsafe=unsafe`，归档平台 `linux`。后续建议为按依赖环境单列。

zboya/golang_runtime_reading

AMD64 符号 `write`，10 条指令。上游文件 `src/runtime/sys_linux_amd64.s`。

ARM64 符号 `write`，10 条指令。上游文件 `src/runtime/sys_linux_arm64.s`。

原包为 runtime，正文未确认直接运行时状态或辅助符号依赖

AMD64 SYSCALL、ARM64 SVC，依赖内核系统调用 ABI

原始平台条件见 `sys_linux_amd64.s；sys_linux_arm64.s；// +build !nacl；// +build !plan9；// +build !solaris；// +build !windows`。
