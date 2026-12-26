# `archFloor`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，0 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_tango`](linux_tango/) | `math` | [archFloor_amd64.s](linux_tango/archFloor_amd64.s) | [archFloor_arm64.s](linux_tango/archFloor_arm64.s) | 未标注 | 否 | 函数组 |

## `linux_tango` · `archFloor`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/archFloor/v_ce9829a19ccc3257/) · [来源元数据](../../archive/amd64_arm64/archFloor/v_ce9829a19ccc3257/meta.json)

原始签名 `func(float64)(float64)`，归档平台 `linux`。后续建议为优先静态评估。

bytedance/tango

AMD64 符号 `archFloor`，18 条指令。上游文件 `src/math/floor_amd64.s`。

ARM64 符号 `archFloor`，4 条指令。上游文件 `src/math/floor_arm64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- AMD64 与 ARM64，golang/go，原包 `math`，原实现 `v_a4303c42b2303de8`。
