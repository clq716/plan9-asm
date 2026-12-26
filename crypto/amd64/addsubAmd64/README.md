# `addsubAmd64`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_circl_and_3_more_fp25519`](linux_circl_and_3_more_fp25519/) | `fp25519` | [addsubAmd64_amd64.s](linux_circl_and_3_more_fp25519/addsubAmd64_amd64.s) | 无 | 未标注 | 否 | 仅源码 |
| [`linux_circl_and_3_more_fp448`](linux_circl_and_3_more_fp448/) | `fp448` | [addsubAmd64_amd64.s](linux_circl_and_3_more_fp448/addsubAmd64_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

## `linux_circl_and_3_more_fp25519` · `addsubAmd64`

[第一轮切片、配置及关联测试](../../archive/amd64/addsubAmd64/v_78a7fb57cbb7689f/) · [来源元数据](../../archive/amd64/addsubAmd64/v_78a7fb57cbb7689f/meta.json)

原始签名 `func(*Elt,*Elt)()`，归档平台 `linux`。后续建议为优先静态评估。

cloudflare/circl, moby/buildkit, podman-container-tools/buildah, u-root/u-root

AMD64 符号 `addsubAmd64`，48 条指令。上游文件 `math/fp25519/fp_amd64.s`、`vendor/github.com/cloudflare/circl/math/fp25519/fp_amd64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，cloudflare/go，原包 `fp25519`，原实现 `v_6da29cdf473e6264`。
- 仅 AMD64，qtgolang/SunnyNet，原包 `fp25519`，原实现 `v_76b26b8dde055293`。

## `linux_circl_and_3_more_fp448` · `addsubAmd64`

[第一轮切片、配置及关联测试](../../archive/amd64/addsubAmd64/v_87a28f8a4c61ab97/) · [来源元数据](../../archive/amd64/addsubAmd64/v_87a28f8a4c61ab97/meta.json)

原始签名 `func(*Elt,*Elt)()`，归档平台 `linux`。后续建议为优先静态评估。

cloudflare/circl, moby/buildkit, podman-container-tools/buildah, u-root/u-root

AMD64 符号 `addsubAmd64`，96 条指令。上游文件 `math/fp448/fp_amd64.s`、`vendor/github.com/cloudflare/circl/math/fp448/fp_amd64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，cloudflare/go，原包 `fp448`，原实现 `v_239aa9f2227e7cf9`。
- 仅 AMD64，qtgolang/SunnyNet，原包 `fp448`，原实现 `v_7b7b84944e3c1743`。
