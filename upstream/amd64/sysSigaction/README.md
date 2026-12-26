# `sysSigaction`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 1 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `runtime` | [sysSigaction_amd64.s](sysSigaction_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

## `sysSigaction`

[第一轮切片、配置及关联测试](../../archive/amd64/sysSigaction/v_67f593ee3c7ee17b/) · [来源元数据](../../archive/amd64/sysSigaction/v_67f593ee3c7ee17b/meta.json)

原始签名 `func(uintptr,*sigactiont,*sigactiont,uintptr)(int32)`，归档平台 `linux`。后续建议为按依赖环境单列。

zboya/golang_runtime_reading

AMD64 符号 `sysSigaction`，8 条指令。上游文件 `src/runtime/sys_linux_amd64.s`。

原包为 runtime，正文未确认直接运行时状态或辅助符号依赖

AMD64 SYSCALL，依赖内核系统调用 ABI

原始平台条件见 `sys_linux_amd64.s；// +build linux,amd64`。
