# `mulWW`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_biscuit_and_2_more`](linux_biscuit_and_2_more/) | `big` | [mulWW_amd64.s](linux_biscuit_and_2_more/mulWW_amd64.s) | [mulWW_arm64.s](linux_biscuit_and_2_more/mulWW_arm64.s) | 未标注 | 否 | 仅源码 |
## `linux_biscuit_and_2_more` · `mulWW`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/mulWW/v_90ded5a2297759fc/) · [来源元数据](../../archive/amd64_arm64/mulWW/v_90ded5a2297759fc/meta.json)

原始签名 `func(Word,Word)(Word,Word)`，归档平台 `linux`。后续建议为优先静态评估。

mit-pdos/biscuit, seccome/Ehoney, zboya/golang_runtime_reading

AMD64 符号 `mulWW`，5 条指令。上游文件 `src/math/big/arith_amd64.s`、`tool/go/src/math/big/arith_amd64.s`。

ARM64 符号 `mulWW`，7 条指令。上游文件 `src/math/big/arith_arm64.s`、`tool/go/src/math/big/arith_arm64.s`。
