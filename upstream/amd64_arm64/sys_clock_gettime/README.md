# `sys_clock_gettime`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `linux_user` | [sys_clock_gettime_amd64.s](sys_clock_gettime_amd64.s) | [sys_clock_gettime_arm64.s](sys_clock_gettime_arm64.s) | 未标注 | 否 | 仅源码 |

## `sys_clock_gettime`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sys_clock_gettime/v_db849a2f0c4a69d0/) · [来源元数据](../../archive/amd64_arm64/sys_clock_gettime/v_db849a2f0c4a69d0/meta.json)

原始签名 `func()(int64)`，归档平台 `linux`。后续建议为按依赖环境单列。

usbarmory/tamago

AMD64 符号 `sys_clock_gettime`，12 条指令。上游文件 `user/linux/syscall_amd64.s`。

ARM64 符号 `sys_clock_gettime`，16 条指令。上游文件 `user/linux/syscall_arm64.s`。

AMD64 SYSCALL、ARM64 SVC，依赖内核系统调用 ABI
