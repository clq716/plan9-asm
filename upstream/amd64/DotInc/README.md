# `DotInc`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，2 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_gonum_f64`](linux_gonum_f64/) | `f64` | [DotInc_amd64.s](linux_gonum_f64/DotInc_amd64.s) | 无 | 未标注 | 是 | 函数组 |
| [`linux_gonum_f32`](linux_gonum_f32/) | `f32` | [DotInc_amd64.s](linux_gonum_f32/DotInc_amd64.s) | 无 | 未标注 | 是 | 函数组 |

## `linux_gonum_f64` · `DotInc`

[第一轮切片、配置及关联测试](../../archive/amd64/DotInc/v_29d31333c903de6d/) · [来源元数据](../../archive/amd64/DotInc/v_29d31333c903de6d/meta.json)

原始签名 `func([]float64,[]float64,uintptr,uintptr,uintptr,uintptr,uintptr)(float64)`，归档平台 `linux`。后续建议为优先静态评估。

gonum/gonum

AMD64 符号 `DotInc`，36 条指令。上游文件 `internal/asm/f64/dot_amd64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，nlpodyssey/spago，原包 `asm64`，原实现 `v_12b52d90b99f1722`。

## `linux_gonum_f32` · `DotInc`

[第一轮切片、配置及关联测试](../../archive/amd64/DotInc/v_b6144a5df1234cbd/) · [来源元数据](../../archive/amd64/DotInc/v_b6144a5df1234cbd/meta.json)

原始签名 `func([]float32,[]float32,uintptr,uintptr,uintptr,uintptr,uintptr)(float32)`，归档平台 `linux`。后续建议为优先静态评估。

gonum/gonum

AMD64 符号 `DotInc`，49 条指令。上游文件 `internal/asm/f32/dotinc_amd64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，nlpodyssey/spago，原包 `asm32`，原实现 `v_5196c1948f30b92e`。
