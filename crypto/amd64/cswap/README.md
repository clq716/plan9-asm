# `cswap`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 1 个实现，0 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_bytom_and_4_more`](linux_bytom_and_4_more/) | `curve25519` | [cswap_amd64.s](linux_bytom_and_4_more/cswap_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

## `linux_bytom_and_4_more` · `cswap`

[第一轮切片、配置及关联测试](../../archive/amd64/cswap/v_642ec5f060cbf99d/) · [来源元数据](../../archive/amd64/cswap/v_642ec5f060cbf99d/meta.json)

原始签名 `func(*[5]uint64,uint64)()`，归档平台 `linux`。后续建议为优先静态评估。

BytomDAO/bytom, Golangltd/codeclass, kubernetes-retired/contrib, mit-pdos/biscuit, zboya/golang_runtime_reading

AMD64 符号 `cswap`，52 条指令。上游文件 `interface{}/src/golang.org/x/crypto/curve25519/cswap_amd64.s`、`lib/golang.org/x/crypto/curve25519/cswap_amd64.s`、`rescheduler/vendor/golang.org/x/crypto/curve25519/cswap_amd64.s`、`src/vendor/golang_org/x/crypto/curve25519/cswap_amd64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，eolinker/goku_lite, seccome/Ehoney，原包 `curve25519`，原实现 `v_5a943675f1594329`。
