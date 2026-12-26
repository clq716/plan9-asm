# `addMulVVW`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，1 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_cloudflare_go`](linux_cloudflare_go/) | `big` | [addMulVVW_amd64.s](linux_cloudflare_go/addMulVVW_amd64.s) | [addMulVVW_arm64.s](linux_cloudflare_go/addMulVVW_arm64.s) | 未标注 | 是 | 函数组 |

## `linux_cloudflare_go` · `addMulVVW`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/addMulVVW/v_f82f111c40f93adb/) · [来源元数据](../../archive/amd64_arm64/addMulVVW/v_f82f111c40f93adb/meta.json)

原始签名 `func([]Word,[]Word,Word)(Word)`，归档平台 `linux`。后续建议为优先静态评估。

cloudflare/go

AMD64 符号 `addMulVVW`，116 条指令。上游文件 `src/math/big/arith_amd64.s`。

ARM64 符号 `addMulVVW`，58 条指令。上游文件 `src/math/big/arith_arm64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- AMD64 与 ARM64，mit-pdos/biscuit, seccome/Ehoney，原包 `big`，原实现 `v_6058209013da25e3`。
