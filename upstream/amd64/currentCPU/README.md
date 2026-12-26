# `currentCPU`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 1 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `kvm` | [currentCPU_amd64.s](currentCPU_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

## `currentCPU`

[第一轮切片、配置及关联测试](../../archive/amd64/currentCPU/v_a32576fb7042f1b4/) · [来源元数据](../../archive/amd64/currentCPU/v_a32576fb7042f1b4/meta.json)

原始签名 `func()(*vCPU)`，归档平台 `linux`。后续建议为优先静态评估。

gvisor/gvisor

AMD64 符号 `currentCPU`，3 条指令。上游文件 `pkg/sentry/platform/kvm/bluepill_amd64.s`。

定制内核或虚拟机环境，不能由 GOOS 推断宿主系统 ABI
