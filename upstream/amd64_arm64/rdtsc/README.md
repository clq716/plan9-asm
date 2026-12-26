# `rdtsc`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，0 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `main` | [rdtsc_amd64.s](rdtsc_amd64.s) | [rdtsc_arm64.s](rdtsc_arm64.s) | 未标注 | 否 | 仅源码 |

## `rdtsc`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/rdtsc/v_1e5cc3a498de66fd/) · [来源元数据](../../archive/amd64_arm64/rdtsc/v_1e5cc3a498de66fd/meta.json)

原始签名 `func()(uint64)`，归档平台 `linux`。后续建议为优先静态评估。

gvisor/gvisor

AMD64 符号 `rdtsc`，5 条指令。上游文件 `test/cmd/test_app/vdso_clock_amd64.s`。

ARM64 符号 `rdtsc`，4 条指令。上游文件 `test/cmd/test_app/vdso_clock_arm64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，3z9w/3z9wopt，原包 `main`，原实现 `v_0d41cffc67d9b8f3`。
