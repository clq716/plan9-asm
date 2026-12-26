# `mulHatAVX2`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_circl_and_2_more_common`](linux_circl_and_2_more_common/) | `common` | [mulHatAVX2_amd64.s](linux_circl_and_2_more_common/mulHatAVX2_amd64.s) | 无 | 未标注 | 否 | 仅源码 |
| [`linux_circl_and_buildah_dilithium`](linux_circl_and_buildah_dilithium/) | `dilithium` | [mulHatAVX2_amd64.s](linux_circl_and_buildah_dilithium/mulHatAVX2_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

## `linux_circl_and_2_more_common` · `mulHatAVX2`

[第一轮切片、配置及关联测试](../../archive/amd64/mulHatAVX2/v_64d25b6a25631c5a/) · [来源元数据](../../archive/amd64/mulHatAVX2/v_64d25b6a25631c5a/meta.json)

原始签名 `func(*[256]int16,*[256]int16,*[256]int16)()`，归档平台 `linux`。后续建议为优先静态评估。

cloudflare/circl, cloudflare/go, podman-container-tools/buildah

AMD64 符号 `mulHatAVX2`，299 条指令。上游文件 `pke/kyber/internal/common/amd64.s`、`src/vendor/github.com/cloudflare/circl/pke/kyber/internal/common/amd64.s`、`vendor/github.com/cloudflare/circl/pke/kyber/internal/common/amd64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，qtgolang/SunnyNet，原包 `common`，原实现 `v_20addb7dd639b73f`。

## `linux_circl_and_buildah_dilithium` · `mulHatAVX2`

[第一轮切片、配置及关联测试](../../archive/amd64/mulHatAVX2/v_8b785becd08c6c83/) · [来源元数据](../../archive/amd64/mulHatAVX2/v_8b785becd08c6c83/meta.json)

原始签名 `func(*[256]uint32,*[256]uint32,*[256]uint32)()`，归档平台 `linux`。后续建议为优先静态评估。

cloudflare/circl, podman-container-tools/buildah

AMD64 符号 `mulHatAVX2`，746 条指令。上游文件 `sign/internal/dilithium/amd64.s`、`vendor/github.com/cloudflare/circl/sign/internal/dilithium/amd64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，cloudflare/go，原包 `common`，原实现 `v_fa6398117f1ed8fc`。
- 仅 AMD64，qtgolang/SunnyNet，原包 `common`，原实现 `v_bf1f7d538ee87705`。
