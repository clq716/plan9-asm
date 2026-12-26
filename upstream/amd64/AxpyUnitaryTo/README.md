# `AxpyUnitaryTo`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，2 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_gonum_f32`](linux_gonum_f32/) | `f32` | [AxpyUnitaryTo_amd64.s](linux_gonum_f32/AxpyUnitaryTo_amd64.s) | 无 | 未标注 | 是 | 函数组 |
| [`linux_gonum_f64`](linux_gonum_f64/) | `f64` | [AxpyUnitaryTo_amd64.s](linux_gonum_f64/AxpyUnitaryTo_amd64.s) | 无 | 未标注 | 是 | 函数组 |

## `linux_gonum_f32` · `AxpyUnitaryTo`

[第一轮切片、配置及关联测试](../../archive/amd64/AxpyUnitaryTo/v_5f9ee0039dacd14a/) · [来源元数据](../../archive/amd64/AxpyUnitaryTo/v_5f9ee0039dacd14a/meta.json)

原始签名 `func([]float32,float32,[]float32,[]float32)()`，归档平台 `linux`。后续建议为优先静态评估。

gonum/gonum

AMD64 符号 `AxpyUnitaryTo`，71 条指令。上游文件 `internal/asm/f32/axpyunitaryto_amd64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，nlpodyssey/spago，原包 `asm32`，原实现 `v_66fd1c3704c27aa7`。

## `linux_gonum_f64` · `AxpyUnitaryTo`

[第一轮切片、配置及关联测试](../../archive/amd64/AxpyUnitaryTo/v_8646b3e9cec18412/) · [来源元数据](../../archive/amd64/AxpyUnitaryTo/v_8646b3e9cec18412/meta.json)

原始签名 `func([]float64,float64,[]float64,[]float64)()`，归档平台 `linux`。后续建议为优先静态评估。

gonum/gonum

AMD64 符号 `AxpyUnitaryTo`，66 条指令。上游文件 `internal/asm/f64/axpyunitaryto_amd64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，nlpodyssey/spago，原包 `asm64`，原实现 `v_2e48f45b8636a89a`。
