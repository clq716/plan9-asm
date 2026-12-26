# `addVW`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 3 个实现，3 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_cloudflare_go`](linux_cloudflare_go/) | `big` | [addVW_amd64.s](linux_cloudflare_go/addVW_amd64.s) | [addVW_arm64.s](linux_cloudflare_go/addVW_arm64.s) | 未标注 | 是 | 函数组 |
| [`linux_golang_runtime_reading`](linux_golang_runtime_reading/) | `big` | [addVW_amd64.s](linux_biscuit/body/addVW_amd64.s) · [入口](linux_golang_runtime_reading/addVW_amd64.s) | [addVW_arm64.s](linux_golang_runtime_reading/addVW_arm64.s) | 未标注 | 是 | 函数组 |
| [`linux_biscuit`](linux_biscuit/) | `big` | [addVW_amd64.s](linux_biscuit/body/addVW_amd64.s) · [入口](linux_biscuit/addVW_amd64.s) | [addVW_arm64.s](linux_biscuit/addVW_arm64.s) | 未标注 | 是 | 函数组 |

表中正文可由多个版本共用。“入口”链接指向保留本版本构建条件的汇编文件。头文件按各自入口所在目录查找。

## `linux_cloudflare_go` · `addVW`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/addVW/v_191933d5d24ca11a/) · [来源元数据](../../archive/amd64_arm64/addVW/v_191933d5d24ca11a/meta.json)

原始签名 `func([]Word,[]Word,Word)(Word)`，归档平台 `linux`。后续建议为优先静态评估。

cloudflare/go

AMD64 符号 `addVW`，38 条指令。上游文件 `src/math/big/arith_amd64.s`。

ARM64 符号 `addVW`，80 条指令。上游文件 `src/math/big/arith_arm64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- AMD64 与 ARM64，seccome/Ehoney，原包 `big`，原实现 `v_88cc236f8ea5a3ef`。

## `linux_golang_runtime_reading` · `addVW`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/addVW/v_773179cd4ac40611/) · [来源元数据](../../archive/amd64_arm64/addVW/v_773179cd4ac40611/meta.json)

原始签名 `func([]Word,[]Word,Word)(Word)`，归档平台 `linux`。后续建议为优先静态评估。

zboya/golang_runtime_reading

AMD64 符号 `addVW`，35 条指令。上游文件 `src/math/big/arith_amd64.s`。

ARM64 符号 `addVW`，20 条指令。上游文件 `src/math/big/arith_arm64.s`。

## `linux_biscuit` · `addVW`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/addVW/v_981ceff973abc5bc/) · [来源元数据](../../archive/amd64_arm64/addVW/v_981ceff973abc5bc/meta.json)

原始签名 `func([]Word,[]Word,Word)(Word)`，归档平台 `linux`。后续建议为优先静态评估。

mit-pdos/biscuit

AMD64 符号 `addVW`，35 条指令。上游文件 `src/math/big/arith_amd64.s`。

ARM64 符号 `addVW`，35 条指令。上游文件 `src/math/big/arith_arm64.s`。
