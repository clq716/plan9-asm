# `madvise`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 3 个实现，0 个关联原始直接测试或基准。见[跨项目去重记录](../../../reports/cross-project-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_biscuit`](linux_biscuit/) | `runtime` | [madvise_amd64.s](linux_biscuit/madvise_amd64.s) | [madvise_arm64.s](linux_biscuit/madvise_arm64.s) | 未标注 | 否 | 仅源码 |
| [`linux_golang_runtime_reading`](linux_golang_runtime_reading/) | `runtime` | [madvise_amd64.s](linux_golang_runtime_reading/madvise_amd64.s) | [madvise_arm64.s](linux_biscuit/madvise_arm64.s) · [入口](linux_golang_runtime_reading/madvise_arm64.s) | 未标注 | 否 | 仅源码 |
| [`linux_tango_and_cloudflare_go`](linux_tango_and_cloudflare_go/) | `runtime` | [madvise_amd64.s](linux_tango_and_cloudflare_go/madvise_amd64.s) | [madvise_arm64.s](linux_tango_and_cloudflare_go/madvise_arm64.s) | 未标注 | 否 | 仅源码 |

共用正文的版本保留各自汇编入口。头文件按入口目录查找。复制时保留整个函数目录及其相对路径。

## `linux_golang_runtime_reading` · `madvise`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/madvise/v_3ac689c1eb7a3917/) · [来源元数据](../../archive/amd64_arm64/madvise/v_3ac689c1eb7a3917/meta.json)

原始签名 `func(unsafe.Pointer,uintptr,int32)() unsafe=unsafe`，归档平台 `linux`。后续建议为按依赖环境单列。

zboya/golang_runtime_reading

AMD64 符号 `madvise`，6 条指令。上游文件 `src/runtime/sys_linux_amd64.s`。

ARM64 符号 `madvise`，6 条指令。上游文件 `src/runtime/sys_linux_arm64.s`。

原包为 runtime，正文未确认直接运行时状态或辅助符号依赖

AMD64 SYSCALL、ARM64 SVC，依赖内核系统调用 ABI

原始平台条件见 `sys_linux_amd64.s；sys_linux_arm64.s；// +build !nacl；// +build !plan9；// +build !solaris；// +build !windows`。

## `linux_tango_and_cloudflare_go` · `madvise`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/madvise/v_7c3ea4b9f6832579/) · [来源元数据](../../archive/amd64_arm64/madvise/v_7c3ea4b9f6832579/meta.json)

原始签名 `func(unsafe.Pointer,uintptr,int32)(int32) unsafe=unsafe`，归档平台 `linux`。后续建议为按依赖环境单列。

bytedance/tango, cloudflare/go

AMD64 符号 `madvise`，7 条指令。上游文件 `src/runtime/sys_linux_amd64.s`。

ARM64 符号 `madvise`，7 条指令。上游文件 `src/runtime/sys_linux_arm64.s`。

原包为 runtime，正文未确认直接运行时状态或辅助符号依赖

AMD64 SYSCALL、ARM64 SVC，依赖内核系统调用 ABI

原始平台条件见 `sys_linux_amd64.s；sys_linux_arm64.s；//go:build !aix && !darwin && !js && !openbsd && !plan9 && !solaris && !wasip1 && !windows`。

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 bytedance/tango, cloudflare/go, golang/go, seccome/Ehoney。
- ARM64 项目包括 bytedance/tango, cloudflare/go, golang/go, seccome/Ehoney。

## `linux_biscuit` · `madvise`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/madvise/v_d228bce0f53dd38f/) · [来源元数据](../../archive/amd64_arm64/madvise/v_d228bce0f53dd38f/meta.json)

原始签名 `func(unsafe.Pointer,uintptr,int32)() unsafe=unsafe`，归档平台 `linux`。后续建议为按依赖环境单列。

mit-pdos/biscuit

AMD64 符号 `madvise`，10 条指令。上游文件 `src/runtime/sys_linux_amd64.s`。

ARM64 符号 `madvise`，6 条指令。上游文件 `src/runtime/sys_linux_arm64.s`。

amd64 正文直接引用 runtime·hackmode

AMD64 SYSCALL、ARM64 SVC，依赖内核系统调用 ABI

原始平台条件见 `sys_linux_amd64.s；sys_linux_arm64.s；// +build !nacl；// +build !plan9；// +build !solaris；// +build !windows`。
