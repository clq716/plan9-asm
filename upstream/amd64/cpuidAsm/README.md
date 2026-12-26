# `cpuidAsm`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_node_feature_discovery_cpuid`](linux_node_feature_discovery_cpuid/) | `cpuid` | [cpuidAsm_amd64.s](linux_node_feature_discovery_cpuid/cpuidAsm_amd64.s) | 无 | 未标注 | 否 | 仅源码 |
| [`linux_3z9wopt_main`](linux_3z9wopt_main/) | `main` | [cpuidAsm_amd64.s](linux_3z9wopt_main/cpuidAsm_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

## `linux_node_feature_discovery_cpuid` · `cpuidAsm`

[第一轮切片、配置及关联测试](../../archive/amd64/cpuidAsm/v_4b26b78f5fb9f1a1/) · [来源元数据](../../archive/amd64/cpuidAsm/v_4b26b78f5fb9f1a1/meta.json)

原始签名 `func(uint32,uint32)(uint32,uint32,uint32,uint32)`，归档平台 `linux`。后续建议为优先静态评估。

kubernetes-sigs/node-feature-discovery

AMD64 符号 `cpuidAsm`，8 条指令。上游文件 `pkg/cpuid/cpuid_amd64.s`。

## `linux_3z9wopt_main` · `cpuidAsm`

[第一轮切片、配置及关联测试](../../archive/amd64/cpuidAsm/v_970eab5b6b996e04/) · [来源元数据](../../archive/amd64/cpuidAsm/v_970eab5b6b996e04/meta.json)

原始签名 `func(uint32,uint32,*[4]uint32)()`，归档平台 `linux`。后续建议为优先静态评估。

3z9w/3z9wopt

AMD64 符号 `cpuidAsm`，9 条指令。上游文件 `hwspec_amd64.s`。
