# `rawSyscallNoError`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_biscuit`](linux_biscuit/) | `syscall` | [rawSyscallNoError_amd64.s](linux_biscuit/rawSyscallNoError_amd64.s) | [rawSyscallNoError_arm64.s](linux_biscuit/rawSyscallNoError_arm64.s) | 未标注 | 否 | 仅源码 |
## `linux_biscuit` · `rawSyscallNoError`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/rawSyscallNoError/v_88fe0b97666f8c74/) · [来源元数据](../../archive/amd64_arm64/rawSyscallNoError/v_88fe0b97666f8c74/meta.json)

原始签名 `func(uintptr,uintptr,uintptr,uintptr)(uintptr,uintptr)`，归档平台 `linux`。后续建议为按依赖环境单列。

mit-pdos/biscuit

AMD64 符号 `rawSyscallNoError`，11 条指令。上游文件 `src/syscall/asm_linux_amd64.s`。

ARM64 符号 `rawSyscallNoError`，11 条指令。上游文件 `src/syscall/asm_linux_arm64.s`。

AMD64 SYSCALL、ARM64 SVC，依赖内核系统调用 ABI

原始平台条件见 `asm_linux_amd64.s；asm_linux_arm64.s；syscall_linux.go`。
