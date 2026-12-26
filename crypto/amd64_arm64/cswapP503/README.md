# `cswapP503`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，1 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_circl`](linux_circl/) | `p503` | [cswapP503_amd64.s](linux_circl/cswapP503_amd64.s) | [cswapP503_arm64.s](linux_circl/cswapP503_arm64.s) | 未标注 | 是 | 独立版本 |

## `linux_circl` · `cswapP503`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/cswapP503/v_61be974f973f8825/) · [来源元数据](../../archive/amd64_arm64/cswapP503/v_61be974f973f8825/meta.json)

原始签名 `func(*Fp,*Fp,uint8)()`，归档平台 `linux`。后续建议为优先静态评估。

cloudflare/circl

AMD64 符号 `cswapP503`，78 条指令。上游文件 `dh/sidh/internal/p503/arith_amd64.s`。

ARM64 符号 `cswapP503`，37 条指令。上游文件 `dh/sidh/internal/p503/arith_arm64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- AMD64 与 ARM64，qtgolang/SunnyNet，原包 `p503`，原实现 `v_10e0055e73b0ffb1`。
