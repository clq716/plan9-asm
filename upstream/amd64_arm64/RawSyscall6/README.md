# `RawSyscall6`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，0 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_biscuit_and_golang_runtime_reading`](linux_biscuit_and_golang_runtime_reading/) | `syscall` | [RawSyscall6_amd64.s](linux_biscuit_and_golang_runtime_reading/RawSyscall6_amd64.s) | [RawSyscall6_arm64.s](linux_biscuit_and_golang_runtime_reading/RawSyscall6_arm64.s) | 未标注 | 否 | 仅源码 |
## `linux_biscuit_and_golang_runtime_reading` · `RawSyscall6`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/RawSyscall6/v_d08a44dd6d785776/) · [来源元数据](../../archive/amd64_arm64/RawSyscall6/v_d08a44dd6d785776/meta.json)

原始签名 `func(uintptr,uintptr,uintptr,uintptr,uintptr,uintptr,uintptr)(uintptr,uintptr,Errno)`，归档平台 `linux`。后续建议为按依赖环境单列。

mit-pdos/biscuit, zboya/golang_runtime_reading

AMD64 符号 `RawSyscall6`，19 条指令。上游文件 `src/syscall/asm_linux_amd64.s`。

ARM64 符号 `RawSyscall6`，20 条指令。上游文件 `src/syscall/asm_linux_arm64.s`。

AMD64 SYSCALL、ARM64 SVC，依赖内核系统调用 ABI

原始平台条件见 `asm_linux_amd64.s；asm_linux_arm64.s；// +build darwin dragonfly freebsd linux netbsd openbsd solaris`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- AMD64 与 ARM64，seccome/Ehoney，原包 `syscall`，原实现 `v_11e3ace0641b9537`。
