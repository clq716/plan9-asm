# `poly1305`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 1 个实现，0 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_bytom_and_3_more`](linux_bytom_and_3_more/) | `poly1305` | [poly1305_amd64.s](linux_bytom_and_3_more/poly1305_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

## `linux_bytom_and_3_more` · `poly1305`

[第一轮切片、配置及关联测试](../../archive/amd64/poly1305/v_1901950bf3bc7a1b/) · [来源元数据](../../archive/amd64/poly1305/v_1901950bf3bc7a1b/meta.json)

原始签名 `func(*[16]byte,*byte,uint64,*[32]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

BytomDAO/bytom, Golangltd/codeclass, mit-pdos/biscuit, zboya/golang_runtime_reading

AMD64 符号 `poly1305`，89 条指令。上游文件 `interface{}/src/golang.org/x/crypto/poly1305/sum_amd64.s`、`lib/golang.org/x/crypto/poly1305/sum_amd64.s`、`src/vendor/golang_org/x/crypto/poly1305/sum_amd64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，skycoin/skycoin，原包 `poly1305`，原实现 `v_bd2690cc3bd5fda6`。
