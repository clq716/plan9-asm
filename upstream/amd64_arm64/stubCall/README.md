# `stubCall`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，0 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_gvisor_ptrace`](linux_gvisor_ptrace/) | `ptrace` | [stubCall_amd64.s](linux_gvisor_ptrace/stubCall_amd64.s) | [stubCall_arm64.s](linux_gvisor_ptrace/stubCall_arm64.s) | 未标注 | 否 | 仅源码 |

## `linux_gvisor_ptrace` · `stubCall`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/stubCall/v_303b6ab5ee91e394/) · [来源元数据](../../archive/amd64_arm64/stubCall/v_303b6ab5ee91e394/meta.json)

原始签名 `func(uintptr,uintptr)()`，归档平台 `linux`。后续建议为优先静态评估。

gvisor/gvisor

AMD64 符号 `stubCall`，3 条指令。上游文件 `pkg/sentry/platform/ptrace/stub_amd64.s`。

ARM64 符号 `stubCall`，3 条指令。上游文件 `pkg/sentry/platform/ptrace/stub_arm64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- AMD64 与 ARM64，gvisor/gvisor，原包 `systrap`，原实现 `v_3666a30a2b0d3936`。
