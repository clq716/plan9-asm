# `GemvN`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 1 个实现，1 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_gonum_f64`](linux_gonum_f64/) | `f64` | [GemvN_amd64.s](linux_gonum_f64/GemvN_amd64.s) | 无 | 未标注 | 是 | 函数组 |

## `linux_gonum_f64` · `GemvN`

[第一轮切片、配置及关联测试](../../archive/amd64/GemvN/v_a1549c73c76ca71a/) · [来源元数据](../../archive/amd64/GemvN/v_a1549c73c76ca71a/meta.json)

原始签名 `func(uintptr,uintptr,float64,[]float64,uintptr,[]float64,uintptr,float64,[]float64,uintptr)()`，归档平台 `linux`。后续建议为优先静态评估。

gonum/gonum

AMD64 符号 `GemvN`，522 条指令。上游文件 `internal/asm/f64/gemvN_amd64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，nlpodyssey/spago，原包 `asm64`，原实现 `v_3037b6138b472bdf`。
