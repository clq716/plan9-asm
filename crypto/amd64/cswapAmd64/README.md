# `cswapAmd64`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_circl_and_3_more_fp25519`](linux_circl_and_3_more_fp25519/) | `fp25519` | [cswapAmd64_amd64.s](linux_circl_and_3_more_fp25519/cswapAmd64_amd64.s) | 无 | 未标注 | 否 | 仅源码 |
| [`linux_circl_and_3_more_fp448`](linux_circl_and_3_more_fp448/) | `fp448` | [cswapAmd64_amd64.s](linux_circl_and_3_more_fp448/cswapAmd64_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

## `linux_circl_and_3_more_fp25519` · `cswapAmd64`

[第一轮切片、配置及关联测试](../../archive/amd64/cswapAmd64/v_df955a2e28efdba7/) · [来源元数据](../../archive/amd64/cswapAmd64/v_df955a2e28efdba7/meta.json)

原始签名 `func(*Elt,*Elt,uint)()`，归档平台 `linux`。后续建议为优先静态评估。

cloudflare/circl, moby/buildkit, podman-container-tools/buildah, u-root/u-root

AMD64 符号 `cswapAmd64`，33 条指令。上游文件 `math/fp25519/fp_amd64.s`、`vendor/github.com/cloudflare/circl/math/fp25519/fp_amd64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，cloudflare/go，原包 `fp25519`，原实现 `v_0f39c62c8fd45516`。
- 仅 AMD64，qtgolang/SunnyNet，原包 `fp25519`，原实现 `v_dae4447ef827bbab`。

## `linux_circl_and_3_more_fp448` · `cswapAmd64`

[第一轮切片、配置及关联测试](../../archive/amd64/cswapAmd64/v_f0e278d091af9639/) · [来源元数据](../../archive/amd64/cswapAmd64/v_f0e278d091af9639/meta.json)

原始签名 `func(*Elt,*Elt,uint)()`，归档平台 `linux`。后续建议为优先静态评估。

cloudflare/circl, moby/buildkit, podman-container-tools/buildah, u-root/u-root

AMD64 符号 `cswapAmd64`，54 条指令。上游文件 `math/fp448/fp_amd64.s`、`vendor/github.com/cloudflare/circl/math/fp448/fp_amd64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，cloudflare/go，原包 `fp448`，原实现 `v_0f1d1699930ac1bd`。
- 仅 AMD64，qtgolang/SunnyNet，原包 `fp448`，原实现 `v_68387694b0df8f83`。
