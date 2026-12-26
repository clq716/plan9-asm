# `xorfwd`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 1 个实现，0 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_v2fly_v2ray_core_and_v2ray_v2ray_core_kcp`](linux_v2fly_v2ray_core_and_v2ray_v2ray_core_kcp/) | `kcp` | [xorfwd_amd64.s](linux_v2fly_v2ray_core_and_v2ray_v2ray_core_kcp/xorfwd_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

## `linux_v2fly_v2ray_core_and_v2ray_v2ray_core_kcp` · `xorfwd`

[第一轮切片、配置及关联测试](../../archive/amd64/xorfwd/v_dcbe1ba06c391189/) · [来源元数据](../../archive/amd64/xorfwd/v_dcbe1ba06c391189/meta.json)

原始签名 `func([]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

v2fly/v2ray-core, v2ray/v2ray-core

AMD64 符号 `xorfwd`，14 条指令。上游文件 `transport/internet/kcp/xor_amd64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，master-coder-ll/v2ray-web-manager，原包 `kcp`，原实现 `v_d5a7334156f66375`。
- 仅 AMD64，XTLS/Xray-core，原包 `original`，原实现 `v_68d3d5d4d61f5fe0`。
