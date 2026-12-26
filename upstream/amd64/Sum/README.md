# `Sum`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 3 个实现，3 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_advanced_go_programming_book_sum`](linux_advanced_go_programming_book_sum/) | `sum` | [Sum_amd64.s](linux_advanced_go_programming_book_sum/Sum_amd64.s) | 无 | 未标注 | 是 | 函数组 |
| [`linux_gonum_f32`](linux_gonum_f32/) | `f32` | [Sum_amd64.s](linux_gonum_f32/Sum_amd64.s) | 无 | 未标注 | 是 | 函数组 |
| [`linux_gonum_f64`](linux_gonum_f64/) | `f64` | [Sum_amd64.s](linux_gonum_f64/Sum_amd64.s) | 无 | 未标注 | 是 | 函数组 |

## `linux_advanced_go_programming_book_sum` · `Sum`

[第一轮切片、配置及关联测试](../../archive/amd64/Sum/v_0b5a265c9e7eeca0/) · [来源元数据](../../archive/amd64/Sum/v_0b5a265c9e7eeca0/meta.json)

原始签名 `func(int,int)(int)`，归档平台 `linux`。后续建议为优先静态评估。

chai2010/advanced-go-programming-book

AMD64 符号 `Sum`，5 条指令。上游文件 `examples/ch3.x/sum/sum_amd64.s`。

## `linux_gonum_f32` · `Sum`

[第一轮切片、配置及关联测试](../../archive/amd64/Sum/v_44b2e4372eb1505f/) · [来源元数据](../../archive/amd64/Sum/v_44b2e4372eb1505f/meta.json)

原始签名 `func([]float32)(float32)`，归档平台 `linux`。后续建议为优先静态评估。

gonum/gonum

AMD64 符号 `Sum`，53 条指令。上游文件 `internal/asm/f32/sum_amd64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，nlpodyssey/spago，原包 `asm32`，原实现 `v_900ee0dd42e934c2`。

## `linux_gonum_f64` · `Sum`

[第一轮切片、配置及关联测试](../../archive/amd64/Sum/v_af9c36496d66851f/) · [来源元数据](../../archive/amd64/Sum/v_af9c36496d66851f/meta.json)

原始签名 `func([]float64)(float64)`，归档平台 `linux`。后续建议为优先静态评估。

gonum/gonum

AMD64 符号 `Sum`，55 条指令。上游文件 `internal/asm/f64/sum_amd64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，nlpodyssey/spago，原包 `asm64`，原实现 `v_c8e58017ce794226`。
