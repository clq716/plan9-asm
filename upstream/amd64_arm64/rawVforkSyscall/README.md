# `rawVforkSyscall`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 2 个实现，0 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_golang_go_and_2_more`](linux_golang_go_and_2_more/) | `syscall` | [rawVforkSyscall_amd64.s](linux_golang_go_and_2_more/rawVforkSyscall_amd64.s) | [rawVforkSyscall_arm64.s](linux_golang_go_and_2_more/rawVforkSyscall_arm64.s) | 未标注 | 否 | 仅源码 |
| [`linux_ehoney`](linux_ehoney/) | `syscall` | [rawVforkSyscall_amd64.s](linux_ehoney/rawVforkSyscall_amd64.s) | [rawVforkSyscall_arm64.s](linux_ehoney/rawVforkSyscall_arm64.s) | 未标注 | 否 | 仅源码 |

## `linux_golang_go_and_2_more` · `rawVforkSyscall`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/rawVforkSyscall/v_52a398d27d4558a2/) · [来源元数据](../../archive/amd64_arm64/rawVforkSyscall/v_52a398d27d4558a2/meta.json)

原始签名 `func(uintptr,uintptr,uintptr,uintptr)(uintptr,Errno)`，归档平台 `linux`。后续建议为按依赖环境单列。

bytedance/tango, cloudflare/go, golang/go

AMD64 符号 `rawVforkSyscall`，19 条指令。上游文件 `src/syscall/asm_linux_amd64.s`。

ARM64 符号 `rawVforkSyscall`，18 条指令。上游文件 `src/syscall/asm_linux_arm64.s`。

AMD64 SYSCALL、ARM64 SVC，依赖内核系统调用 ABI

原始平台条件见 `asm_linux_amd64.s；asm_linux_arm64.s；syscall_linux.go`。

## `linux_ehoney` · `rawVforkSyscall`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/rawVforkSyscall/v_a48cfb6dd5a1caea/) · [来源元数据](../../archive/amd64_arm64/rawVforkSyscall/v_a48cfb6dd5a1caea/meta.json)

原始签名 `func(uintptr,uintptr)(uintptr,Errno)`，归档平台 `linux`。后续建议为按依赖环境单列。

seccome/Ehoney

AMD64 符号 `rawVforkSyscall`，19 条指令。上游文件 `tool/go/src/syscall/asm_linux_amd64.s`。

ARM64 符号 `rawVforkSyscall`，18 条指令。上游文件 `tool/go/src/syscall/asm_linux_arm64.s`。

AMD64 SYSCALL、ARM64 SVC，依赖内核系统调用 ABI

原始平台条件见 `asm_linux_amd64.s；asm_linux_arm64.s；syscall_linux_amd64.go；syscall_linux_arm64.go`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，mit-pdos/biscuit, zboya/golang_runtime_reading，原包 `syscall`，原实现 `v_1a07752c525ed2c5`。
