# `cpuid`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 1 个实现，1 个关联原始直接测试或基准。见[跨项目去重记录](../../../reports/cross-project-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_dcrd_cpufeat`](linux_dcrd_cpufeat/) | `cpufeat` | [cpuid_amd64.s](linux_dcrd_cpufeat/cpuid_amd64.s) | 无 | 未标注 | 是 | [测试与基准](linux_dcrd_cpufeat/function_test.go) |

## `linux_dcrd_cpufeat` · `cpuid`

[第一轮切片、配置及关联测试](../../archive/amd64/cpuid/v_74d00074869c550a/) · [来源元数据](../../archive/amd64/cpuid/v_74d00074869c550a/meta.json)

原始签名 `func(uint32,uint32)(uint32,uint32,uint32,uint32)`，归档平台 `linux`。后续建议为优先静态评估。

decred/dcrd

AMD64 符号 `cpuid`，8 条指令。上游文件 `dcrec/secp256k1/internal/cpufeat/cpu_x86.s`。

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 BytomDAO/bytom, Golangltd/codeclass, Psiphon-Labs/psiphon-tunnel-core, ZenGeekLabs/DJOneHub, bytedance/tango, ccfos/huatuo, cloudflare/cfssl, cloudflare/go, decred/dcrd, dvyukov/go-fuzz, emmansun/gmsm, eolinker/goku_lite, go-delve/delve, gobwas/ws, goccy/go-json, golang/go, golang/sys, icexin/eggos, mit-pdos/biscuit, moby/buildkit, nobiyou/wx_channel, podman-container-tools/buildah, qtgolang/SunnyNet, rogerbush007-a11y/DJOneHub-mac-enhanced, seccome/Ehoney, skycoin/skycoin, u-root/u-root, xssnick/tonutils-go, zboya/golang_runtime_reading。
