# `AxpyUnitary`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，2 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_gonum_f32`](linux_gonum_f32/) | `f32` | [AxpyUnitary_amd64.s](linux_gonum_f32/AxpyUnitary_amd64.s) | 无 | 未标注 | 是 | 函数组 |
| [`linux_gonum_f64`](linux_gonum_f64/) | `f64` | [AxpyUnitary_amd64.s](linux_gonum_f64/AxpyUnitary_amd64.s) | 无 | 未标注 | 是 | 函数组 |

## `linux_gonum_f32` · `AxpyUnitary`

[第一轮切片、配置及关联测试](../../archive/amd64/AxpyUnitary/v_46c82fdc0462cf37/) · [来源元数据](../../archive/amd64/AxpyUnitary/v_46c82fdc0462cf37/meta.json)

原始签名 `func(float32,[]float32,[]float32)()`，归档平台 `linux`。后续建议为优先静态评估。

gonum/gonum

AMD64 符号 `AxpyUnitary`，70 条指令。上游文件 `internal/asm/f32/axpyunitary_amd64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，nlpodyssey/spago，原包 `asm32`，原实现 `v_d07b46add4832ce1`。

## `linux_gonum_f64` · `AxpyUnitary`

[第一轮切片、配置及关联测试](../../archive/amd64/AxpyUnitary/v_54dd0e6298a2e508/) · [来源元数据](../../archive/amd64/AxpyUnitary/v_54dd0e6298a2e508/meta.json)

原始签名 `func(float64,[]float64,[]float64)()`，归档平台 `linux`。后续建议为优先静态评估。

gonum/gonum

AMD64 符号 `AxpyUnitary`，63 条指令。上游文件 `internal/asm/f64/axpyunitary_amd64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，nlpodyssey/spago，原包 `asm64`，原实现 `v_062f33f75e215ee7`。
