# `fqSub`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 1 个实现，1 个关联原始直接测试或基准。见[跨项目去重记录](../../../reports/cross-project-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_circl`](linux_circl/) | `fourq` | [fqSub_amd64.s](linux_circl/fqSub_amd64.s) | 无 | 未标注 | 是 | [测试与基准](linux_circl/function_test.go) |

## `linux_circl` · `fqSub`

[第一轮切片、配置及关联测试](../../archive/amd64/fqSub/v_7d3bfc4127f48b58/) · [来源元数据](../../archive/amd64/fqSub/v_7d3bfc4127f48b58/meta.json)

原始签名 `func(*Fq,*Fq,*Fq)()`，归档平台 `linux`。后续建议为优先静态评估。

cloudflare/circl

AMD64 符号 `fqSub`，22 条指令。上游文件 `ecc/fourq/fq_amd64.s`。

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 cloudflare/circl, qtgolang/SunnyNet。
