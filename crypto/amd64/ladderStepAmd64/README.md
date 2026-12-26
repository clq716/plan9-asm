# `ladderStepAmd64`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。见[跨项目去重记录](../../../reports/cross-project-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_circl_and_3_more_x25519`](linux_circl_and_3_more_x25519/) | `x25519` | [ladderStepAmd64_amd64.s](linux_circl_and_3_more_x25519/body/ladderStepAmd64_amd64.s) · [入口](linux_circl_and_3_more_x25519/ladderStepAmd64_amd64.s) | 无 | 未标注 | 否 | 仅源码 |
| [`linux_circl_and_3_more_x448`](linux_circl_and_3_more_x448/) | `x448` | [ladderStepAmd64_amd64.s](linux_circl_and_3_more_x448/body/ladderStepAmd64_amd64.s) · [入口](linux_circl_and_3_more_x448/ladderStepAmd64_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

共用正文的版本保留各自汇编入口。头文件按入口目录查找。复制时保留整个函数目录及其相对路径。

## `linux_circl_and_3_more_x25519` · `ladderStepAmd64`

[第一轮切片、配置及关联测试](../../archive/amd64/ladderStepAmd64/v_1708eed5f4cd1fdc/) · [来源元数据](../../archive/amd64/ladderStepAmd64/v_1708eed5f4cd1fdc/meta.json)

原始签名 `func(*[5]fp.Elt,uint)() fp=github.com/cloudflare/circl/math/fp25519`，归档平台 `linux`。后续建议为优先静态评估。

cloudflare/circl, moby/buildkit, podman-container-tools/buildah, u-root/u-root

AMD64 符号 `ladderStepAmd64`，2462 条指令。上游文件 `dh/x25519/curve_amd64.s`、`vendor/github.com/cloudflare/circl/dh/x25519/curve_amd64.s`。

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 cloudflare/circl, cloudflare/go, moby/buildkit, podman-container-tools/buildah, qtgolang/SunnyNet, u-root/u-root。

## `linux_circl_and_3_more_x448` · `ladderStepAmd64`

[第一轮切片、配置及关联测试](../../archive/amd64/ladderStepAmd64/v_6a025f21fbcaaabf/) · [来源元数据](../../archive/amd64/ladderStepAmd64/v_6a025f21fbcaaabf/meta.json)

原始签名 `func(*[5]fp.Elt,uint)() fp=github.com/cloudflare/circl/math/fp448`，归档平台 `linux`。后续建议为优先静态评估。

cloudflare/circl, moby/buildkit, podman-container-tools/buildah, u-root/u-root

AMD64 符号 `ladderStepAmd64`，6875 条指令。上游文件 `dh/x448/curve_amd64.s`、`vendor/github.com/cloudflare/circl/dh/x448/curve_amd64.s`。

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 cloudflare/circl, cloudflare/go, moby/buildkit, podman-container-tools/buildah, qtgolang/SunnyNet, u-root/u-root。
