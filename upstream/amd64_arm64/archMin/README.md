# `archMin`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_golang_go_and_tango`](linux_golang_go_and_tango/) | `math` | [archMin_amd64.s](linux_golang_go_and_tango/archMin_amd64.s) | [archMin_arm64.s](linux_golang_go_and_tango/archMin_arm64.s) | 未标注 | 否 | 函数组 |
## `linux_golang_go_and_tango` · `archMin`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/archMin/v_a7cc3539e11c0688/) · [来源元数据](../../archive/amd64_arm64/archMin/v_a7cc3539e11c0688/meta.json)

原始签名 `func(float64,float64)(float64)`，归档平台 `linux`。后续建议为优先静态评估。

bytedance/tango, golang/go

AMD64 符号 `archMin`，34 条指令。上游文件 `src/math/dim_amd64.s`。

ARM64 符号 `archMin`，14 条指令。上游文件 `src/math/dim_arm64.s`。
