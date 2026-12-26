# `ladderstep`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_goku_lite_and_ehoney`](linux_goku_lite_and_ehoney/) | `curve25519` | [ladderstep_amd64.s](linux_goku_lite_and_ehoney/ladderstep_amd64.s) | 无 | 未标注 | 否 | 仅源码 |
| [`linux_codeclass_and_2_more`](linux_codeclass_and_2_more/) | `curve25519` | [ladderstep_amd64.s](linux_codeclass_and_2_more/ladderstep_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

## `linux_goku_lite_and_ehoney` · `ladderstep`

[第一轮切片、配置及关联测试](../../archive/amd64/ladderstep/v_edab530f99197bd3/) · [来源元数据](../../archive/amd64/ladderstep/v_edab530f99197bd3/meta.json)

原始签名 `func(*[5][5]uint64)()`，归档平台 `linux`。后续建议为优先静态评估。

eolinker/goku_lite, seccome/Ehoney

AMD64 符号 `ladderstep`，1363 条指令。上游文件 `pkg/mod/golang.org/x/crypto@v0.0.0-20200221231518-2aa609cf4a9d/curve25519/curve25519_amd64.s`、`tool/go/src/vendor/golang.org/x/crypto/curve25519/curve25519_amd64.s`。

## `linux_codeclass_and_2_more` · `ladderstep`

[第一轮切片、配置及关联测试](../../archive/amd64/ladderstep/v_f28c44f09a8f8c0c/) · [来源元数据](../../archive/amd64/ladderstep/v_f28c44f09a8f8c0c/meta.json)

原始签名 `func(*[5][5]uint64)()`，归档平台 `linux`。后续建议为优先静态评估。

Golangltd/codeclass, mit-pdos/biscuit, zboya/golang_runtime_reading

AMD64 符号 `ladderstep`，1363 条指令。上游文件 `interface{}/src/golang.org/x/crypto/curve25519/ladderstep_amd64.s`、`src/vendor/golang_org/x/crypto/curve25519/ladderstep_amd64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，BytomDAO/bytom，原包 `curve25519`，原实现 `v_379f457c38c417c5`。
- 仅 AMD64，kubernetes-retired/contrib，原包 `curve25519`，原实现 `v_260bb9d7f4bacad8`。
