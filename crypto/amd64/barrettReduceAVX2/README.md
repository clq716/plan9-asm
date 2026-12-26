# `barrettReduceAVX2`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 1 个实现，0 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_circl_and_2_more`](linux_circl_and_2_more/) | `common` | [barrettReduceAVX2_amd64.s](linux_circl_and_2_more/barrettReduceAVX2_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

## `linux_circl_and_2_more` · `barrettReduceAVX2`

[第一轮切片、配置及关联测试](../../archive/amd64/barrettReduceAVX2/v_1beb104bc7ef1318/) · [来源元数据](../../archive/amd64/barrettReduceAVX2/v_1beb104bc7ef1318/meta.json)

原始签名 `func(*[256]int16)()`，归档平台 `linux`。后续建议为优先静态评估。

cloudflare/circl, cloudflare/go, podman-container-tools/buildah

AMD64 符号 `barrettReduceAVX2`，104 条指令。上游文件 `pke/kyber/internal/common/amd64.s`、`src/vendor/github.com/cloudflare/circl/pke/kyber/internal/common/amd64.s`、`vendor/github.com/cloudflare/circl/pke/kyber/internal/common/amd64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，qtgolang/SunnyNet，原包 `common`，原实现 `v_d054dc60d721c3cd`。
