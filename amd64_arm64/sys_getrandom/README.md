# `sys_getrandom`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `linux_user` | [sys_getrandom_amd64.s](sys_getrandom_amd64.s) | [sys_getrandom_arm64.s](sys_getrandom_arm64.s) | 未标注 | 否 | 仅源码 |

## `sys_getrandom`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sys_getrandom/v_ebb2422fd11b75a2/) · [来源元数据](../../archive/amd64_arm64/sys_getrandom/v_ebb2422fd11b75a2/meta.json)

原始签名 `func([]byte,int)()`，归档平台 `linux`。后续建议为按依赖环境单列。

usbarmory/tamago

AMD64 符号 `sys_getrandom`，6 条指令。上游文件 `user/linux/syscall_amd64.s`。

ARM64 符号 `sys_getrandom`，6 条指令。上游文件 `user/linux/syscall_arm64.s`。

AMD64 SYSCALL、ARM64 SVC，依赖内核系统调用 ABI
