# `fqSqr`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，2 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_sunnynet`](linux_sunnynet/) | `fourq` | [fqSqr_amd64.s](linux_sunnynet/fqSqr_amd64.s) | 无 | 未标注 | 是 | 独立版本 |
| [`linux_circl`](linux_circl/) | `fourq` | [fqSqr_amd64.s](linux_circl/fqSqr_amd64.s) | 无 | 未标注 | 是 | 独立版本 |

## `linux_sunnynet` · `fqSqr`

[第一轮切片、配置及关联测试](../../archive/amd64/fqSqr/v_b1d4fe33c88d14b2/) · [来源元数据](../../archive/amd64/fqSqr/v_b1d4fe33c88d14b2/meta.json)

原始签名 `func(*Fq,*Fq)()`，归档平台 `linux`。后续建议为优先静态评估。

qtgolang/SunnyNet

AMD64 符号 `fqSqr`，196 条指令。上游文件 `src/tlsClient/circl/ecc/fourq/fq_amd64.s`。

## `linux_circl` · `fqSqr`

[第一轮切片、配置及关联测试](../../archive/amd64/fqSqr/v_d90890a8a4e17a7a/) · [来源元数据](../../archive/amd64/fqSqr/v_d90890a8a4e17a7a/meta.json)

原始签名 `func(*Fq,*Fq)()`，归档平台 `linux`。后续建议为优先静态评估。

cloudflare/circl

AMD64 符号 `fqSqr`，206 条指令。上游文件 `ecc/fourq/fq_amd64.s`。
