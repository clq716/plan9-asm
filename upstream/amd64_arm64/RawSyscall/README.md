# `RawSyscall`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 2 个实现，2 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_ehoney`](linux_ehoney/) | `syscall` | [RawSyscall_amd64.s](linux_ehoney/RawSyscall_amd64.s) | [RawSyscall_arm64.s](linux_biscuit_and_golang_runtime_reading/RawSyscall_arm64.s) · [入口](linux_ehoney/RawSyscall_arm64.s) | 未标注 | 是 | [测试与基准](linux_ehoney/function_test.go) |
| [`linux_biscuit_and_golang_runtime_reading`](linux_biscuit_and_golang_runtime_reading/) | `syscall` | [RawSyscall_amd64.s](linux_biscuit_and_golang_runtime_reading/RawSyscall_amd64.s) | [RawSyscall_arm64.s](linux_biscuit_and_golang_runtime_reading/RawSyscall_arm64.s) | 未标注 | 是 | [测试与基准](linux_biscuit_and_golang_runtime_reading/function_test.go) |

表中正文可由多个版本共用。“入口”链接指向保留本版本构建条件的汇编文件。头文件按各自入口所在目录查找。
## `linux_ehoney` · `RawSyscall`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/RawSyscall/v_1cc2e0b0df210f4e/) · [来源元数据](../../archive/amd64_arm64/RawSyscall/v_1cc2e0b0df210f4e/meta.json)

原始签名 `func(uintptr,uintptr,uintptr,uintptr)(uintptr,uintptr,Errno)`，归档平台 `linux`。后续建议为按依赖环境单列。

seccome/Ehoney

AMD64 符号 `RawSyscall`，16 条指令。上游文件 `tool/go/src/syscall/asm_linux_amd64.s`。

ARM64 符号 `RawSyscall`，20 条指令。上游文件 `tool/go/src/syscall/asm_linux_arm64.s`。

AMD64 SYSCALL、ARM64 SVC，依赖内核系统调用 ABI

原始平台条件见 `asm_linux_amd64.s；asm_linux_arm64.s；// +build aix darwin dragonfly freebsd linux netbsd openbsd solaris`。

## `linux_biscuit_and_golang_runtime_reading` · `RawSyscall`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/RawSyscall/v_ecaec069decb056c/) · [来源元数据](../../archive/amd64_arm64/RawSyscall/v_ecaec069decb056c/meta.json)

原始签名 `func(uintptr,uintptr,uintptr,uintptr)(uintptr,uintptr,Errno)`，归档平台 `linux`。后续建议为按依赖环境单列。

mit-pdos/biscuit, zboya/golang_runtime_reading

AMD64 符号 `RawSyscall`，19 条指令。上游文件 `src/syscall/asm_linux_amd64.s`。

ARM64 符号 `RawSyscall`，20 条指令。上游文件 `src/syscall/asm_linux_arm64.s`。

AMD64 SYSCALL、ARM64 SVC，依赖内核系统调用 ABI

原始平台条件见 `asm_linux_amd64.s；asm_linux_arm64.s；// +build darwin dragonfly freebsd linux netbsd openbsd solaris`。

## 功能测试和性能基准

进入当前函数目录后可运行以下命令。各版本的平台和验证结果见本页及语料首页。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

[分版本入口](versions_test.go) 仅运行当前系统对应的已接入版本。每个版本在独立模块内计时。要单独运行一个版本，可进入下方测试文件所在目录。

- `linux_biscuit_and_golang_runtime_reading` [用例](linux_biscuit_and_golang_runtime_reading/function_test.go)，来源 [syscall_linux_test.go](../../../../go-asm-corpus-extracted/projects/mit-pdos/biscuit/src/src/syscall/syscall_linux_test.go)。提取上游读取有效用户 ID 的对照用例，以系统标准库结果作为参照。

- `linux_ehoney` [用例](linux_ehoney/function_test.go)，来源 [syscall_linux_test.go](../../../../go-asm-corpus-extracted/projects/seccome/Ehoney/src/tool/go/src/syscall/syscall_linux_test.go)。提取上游读取有效用户 ID 的对照用例，以系统标准库结果作为参照。
