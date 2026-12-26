# `addMulVVW2048`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 3 个实现，0 个关联原始直接测试或基准。见[跨项目去重记录](../../../reports/cross-project-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_gmsm`](linux_gmsm/) | `bigmod` | [addMulVVW2048_amd64.s](linux_golang_go_and_tango/body/addMulVVW2048_amd64.s) · [入口](linux_gmsm/addMulVVW2048_amd64.s) | [addMulVVW2048_arm64.s](linux_gmsm/addMulVVW2048_arm64.s) | 未标注 | 否 | 仅源码 |
| [`linux_golang_go_and_tango`](linux_golang_go_and_tango/) | `bigmod` | [addMulVVW2048_amd64.s](linux_golang_go_and_tango/body/addMulVVW2048_amd64.s) · [入口](linux_golang_go_and_tango/addMulVVW2048_amd64.s) | [addMulVVW2048_arm64.s](linux_golang_go_and_tango/addMulVVW2048_arm64.s) | 未标注 | 否 | 仅源码 |
| [`linux_supermicro_product_key`](linux_supermicro_product_key/) | `bigmod` | [addMulVVW2048_amd64.s](linux_golang_go_and_tango/body/addMulVVW2048_amd64.s) · [入口](linux_supermicro_product_key/addMulVVW2048_amd64.s) | [addMulVVW2048_arm64.s](linux_supermicro_product_key/addMulVVW2048_arm64.s) | 未标注 | 否 | 仅源码 |

共用正文的版本保留各自汇编入口。头文件按入口目录查找。复制时保留整个函数目录及其相对路径。

## `linux_golang_go_and_tango` · `addMulVVW2048`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/addMulVVW2048/v_3e86b9b40860ec3e/) · [来源元数据](../../archive/amd64_arm64/addMulVVW2048/v_3e86b9b40860ec3e/meta.json)

原始签名 `func(*uint,*uint,uint)(uint)`，归档平台 `linux`。后续建议为优先静态评估。

bytedance/tango, golang/go

AMD64 符号 `addMulVVW2048`，401 条指令。上游文件 `src/crypto/internal/fips140/bigmod/nat_amd64.s`。

ARM64 符号 `addMulVVW2048`，2 条指令。上游文件 `src/crypto/internal/fips140/bigmod/nat_arm64.s`。

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 bytedance/tango, cloudflare/go, dedis/kyber, golang/go。
- ARM64 项目包括 bytedance/tango, cloudflare/go, dedis/kyber, golang/go。

## `linux_supermicro_product_key` · `addMulVVW2048`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/addMulVVW2048/v_a36cd380a917dc9d/) · [来源元数据](../../archive/amd64_arm64/addMulVVW2048/v_a36cd380a917dc9d/meta.json)

原始签名 `func(*uint,*uint,uint)(uint)`，归档平台 `linux`。后续建议为优先静态评估。

zsrv/supermicro-product-key

AMD64 符号 `addMulVVW2048`，401 条指令。上游文件 `pkg/crypto/internal/bigmod/nat_amd64.s`。

ARM64 符号 `addMulVVW2048`，2 条指令。上游文件 `pkg/crypto/internal/bigmod/nat_arm64.s`。

## `linux_gmsm` · `addMulVVW2048`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/addMulVVW2048/v_b9a1c36d3b2d93ee/) · [来源元数据](../../archive/amd64_arm64/addMulVVW2048/v_b9a1c36d3b2d93ee/meta.json)

原始签名 `func(*uint,*uint,uint)(uint)`，归档平台 `linux`。后续建议为优先静态评估。

emmansun/gmsm

AMD64 符号 `addMulVVW2048`，401 条指令。上游文件 `internal/bigmod/nat_amd64.s`。

ARM64 符号 `addMulVVW2048`，2 条指令。上游文件 `internal/bigmod/nat_arm64.s`。
