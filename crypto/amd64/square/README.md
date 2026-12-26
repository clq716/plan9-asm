# `square`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 1 个实现，0 个关联原始直接测试或基准。见[跨项目去重记录](../../../reports/cross-project-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_codeclass_and_2_more`](linux_codeclass_and_2_more/) | `curve25519` | [square_amd64.s](linux_codeclass_and_2_more/square_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

## `linux_codeclass_and_2_more` · `square`

[第一轮切片、配置及关联测试](../../archive/amd64/square/v_77f6cb4912586e3a/) · [来源元数据](../../archive/amd64/square/v_77f6cb4912586e3a/meta.json)

原始签名 `func(*[5]uint64,*[5]uint64)()`，归档平台 `linux`。后续建议为优先静态评估。

Golangltd/codeclass, mit-pdos/biscuit, zboya/golang_runtime_reading

AMD64 符号 `square`，118 条指令。上游文件 `interface{}/src/golang.org/x/crypto/curve25519/square_amd64.s`、`src/vendor/golang_org/x/crypto/curve25519/square_amd64.s`。

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 BytomDAO/bytom, Golangltd/codeclass, eolinker/goku_lite, kubernetes-retired/contrib, mit-pdos/biscuit, seccome/Ehoney, zboya/golang_runtime_reading。
