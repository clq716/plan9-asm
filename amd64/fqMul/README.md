# `fqMul`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，2 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_sunnynet`](linux_sunnynet/) | `fourq` | [fqMul_amd64.s](linux_sunnynet/fqMul_amd64.s) | 无 | 未标注 | 是 | 独立版本 |
| [`linux_circl`](linux_circl/) | `fourq` | [fqMul_amd64.s](linux_circl/fqMul_amd64.s) | 无 | 未标注 | 是 | 独立版本 |

## `linux_sunnynet` · `fqMul`

[第一轮切片、配置及关联测试](../../archive/amd64/fqMul/v_35f62c07a9d023f5/) · [来源元数据](../../archive/amd64/fqMul/v_35f62c07a9d023f5/meta.json)

原始签名 `func(*Fq,*Fq,*Fq)()`，归档平台 `linux`。后续建议为优先静态评估。

qtgolang/SunnyNet

AMD64 符号 `fqMul`，215 条指令。上游文件 `src/tlsClient/circl/ecc/fourq/fq_amd64.s`。

## `linux_circl` · `fqMul`

[第一轮切片、配置及关联测试](../../archive/amd64/fqMul/v_791056ad3db2e609/) · [来源元数据](../../archive/amd64/fqMul/v_791056ad3db2e609/meta.json)

原始签名 `func(*Fq,*Fq,*Fq)()`，归档平台 `linux`。后续建议为优先静态评估。

cloudflare/circl

AMD64 符号 `fqMul`，225 条指令。上游文件 `ecc/fourq/fq_amd64.s`。
