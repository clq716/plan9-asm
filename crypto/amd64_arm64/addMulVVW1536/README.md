# `addMulVVW1536`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 3 个实现，0 个关联原始直接测试或基准。见[跨项目去重记录](../../../reports/cross-project-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_gmsm`](linux_gmsm/) | `bigmod` | [addMulVVW1536_amd64.s](linux_golang_go_and_tango/body/addMulVVW1536_amd64.s) · [入口](linux_gmsm/addMulVVW1536_amd64.s) | [addMulVVW1536_arm64.s](linux_gmsm/addMulVVW1536_arm64.s) | 未标注 | 否 | 仅源码 |
| [`linux_golang_go_and_tango`](linux_golang_go_and_tango/) | `bigmod` | [addMulVVW1536_amd64.s](linux_golang_go_and_tango/body/addMulVVW1536_amd64.s) · [入口](linux_golang_go_and_tango/addMulVVW1536_amd64.s) | [addMulVVW1536_arm64.s](linux_golang_go_and_tango/addMulVVW1536_arm64.s) | 未标注 | 否 | 仅源码 |
| [`linux_supermicro_product_key`](linux_supermicro_product_key/) | `bigmod` | [addMulVVW1536_amd64.s](linux_golang_go_and_tango/body/addMulVVW1536_amd64.s) · [入口](linux_supermicro_product_key/addMulVVW1536_amd64.s) | [addMulVVW1536_arm64.s](linux_supermicro_product_key/addMulVVW1536_arm64.s) | 未标注 | 否 | 仅源码 |

共用正文的版本保留各自汇编入口。头文件按入口目录查找。复制时保留整个函数目录及其相对路径。

## `linux_gmsm` · `addMulVVW1536`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/addMulVVW1536/v_9c38eb0c8396fc59/) · [来源元数据](../../archive/amd64_arm64/addMulVVW1536/v_9c38eb0c8396fc59/meta.json)

原始签名 `func(*uint,*uint,uint)(uint)`，归档平台 `linux`。后续建议为优先静态评估。

emmansun/gmsm

AMD64 符号 `addMulVVW1536`，305 条指令。上游文件 `internal/bigmod/nat_amd64.s`。

ARM64 符号 `addMulVVW1536`，2 条指令。上游文件 `internal/bigmod/nat_arm64.s`。

## `linux_supermicro_product_key` · `addMulVVW1536`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/addMulVVW1536/v_b424e5cb99775de4/) · [来源元数据](../../archive/amd64_arm64/addMulVVW1536/v_b424e5cb99775de4/meta.json)

原始签名 `func(*uint,*uint,uint)(uint)`，归档平台 `linux`。后续建议为优先静态评估。

zsrv/supermicro-product-key

AMD64 符号 `addMulVVW1536`，305 条指令。上游文件 `pkg/crypto/internal/bigmod/nat_amd64.s`。

ARM64 符号 `addMulVVW1536`，2 条指令。上游文件 `pkg/crypto/internal/bigmod/nat_arm64.s`。

## `linux_golang_go_and_tango` · `addMulVVW1536`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/addMulVVW1536/v_ec35a101d56d50fb/) · [来源元数据](../../archive/amd64_arm64/addMulVVW1536/v_ec35a101d56d50fb/meta.json)

原始签名 `func(*uint,*uint,uint)(uint)`，归档平台 `linux`。后续建议为优先静态评估。

bytedance/tango, golang/go

AMD64 符号 `addMulVVW1536`，305 条指令。上游文件 `src/crypto/internal/fips140/bigmod/nat_amd64.s`。

ARM64 符号 `addMulVVW1536`，2 条指令。上游文件 `src/crypto/internal/fips140/bigmod/nat_arm64.s`。

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 bytedance/tango, cloudflare/go, dedis/kyber, golang/go。
- ARM64 项目包括 bytedance/tango, cloudflare/go, dedis/kyber, golang/go。
