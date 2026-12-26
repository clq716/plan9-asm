# `timer_delete`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_golang_go`](linux_golang_go/) | `runtime` | [timer_delete_amd64.s](linux_golang_go/timer_delete_amd64.s) | [timer_delete_arm64.s](linux_golang_go/timer_delete_arm64.s) | 未标注 | 否 | 仅源码 |
## `linux_golang_go` · `timer_delete`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/timer_delete/v_1b3e1e62acad961b/) · [来源元数据](../../archive/amd64_arm64/timer_delete/v_1b3e1e62acad961b/meta.json)

原始签名 `func(int32)(int32)`，归档平台 `linux`。后续建议为按依赖环境单列。

golang/go

AMD64 符号 `timer_delete`，5 条指令。上游文件 `src/runtime/sys_linux_amd64.s`。

ARM64 符号 `timer_delete`，5 条指令。上游文件 `src/runtime/sys_linux_arm64.s`。

原包为 runtime，正文未确认直接运行时状态或辅助符号依赖

AMD64 SYSCALL、ARM64 SVC，依赖内核系统调用 ABI

原始平台条件见 `os_linux.go；sys_linux_amd64.s；sys_linux_arm64.s`。
