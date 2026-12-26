# `Cpuid`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_biscuit_runtime`](linux_biscuit_runtime/) | `runtime` | [Cpuid_amd64.s](linux_biscuit_runtime/Cpuid_amd64.s) | 无 | 未标注 | 否 | 仅源码 |
| [`linux_huatuo_cpuutil`](linux_huatuo_cpuutil/) | `cpuutil` | [Cpuid_amd64.s](linux_huatuo_cpuutil/Cpuid_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

## `linux_biscuit_runtime` · `Cpuid`

[第一轮切片、配置及关联测试](../../archive/amd64/Cpuid/v_373ec2e4656a0699/) · [来源元数据](../../archive/amd64/Cpuid/v_373ec2e4656a0699/meta.json)

原始签名 `func(uint32,uint32)(uint32,uint32,uint32,uint32)`，归档平台 `linux`。后续建议为复核平台构建条件。

mit-pdos/biscuit

AMD64 符号 `Cpuid`，10 条指令。上游文件 `src/runtime/asm_amd64.s`。

原包为 runtime，正文未确认直接运行时状态或辅助符号依赖

原始平台条件见 `os_linux.go`。

## `linux_huatuo_cpuutil` · `Cpuid`

[第一轮切片、配置及关联测试](../../archive/amd64/Cpuid/v_ba5d4e0f0eb930fa/) · [来源元数据](../../archive/amd64/Cpuid/v_ba5d4e0f0eb930fa/meta.json)

原始签名 `func(uint32,uint32)(uint32,uint32,uint32,uint32)`，归档平台 `linux`。后续建议为优先静态评估。

ccfos/huatuo

AMD64 符号 `Cpuid`，8 条指令。上游文件 `internal/utils/cpuutil/cpuidlow_amd64.s`。
