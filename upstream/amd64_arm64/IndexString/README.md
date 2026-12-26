# `IndexString`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 2 个实现，0 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_biscuit`](linux_biscuit/) | `bytealg` | [IndexString_amd64.s](linux_biscuit/IndexString_amd64.s) | [IndexString_arm64.s](linux_ehoney/IndexString_arm64.s) · [入口](linux_biscuit/IndexString_arm64.s) | 未标注 | 否 | 仅源码 |
| [`linux_ehoney`](linux_ehoney/) | `bytealg` | [IndexString_amd64.s](linux_ehoney/IndexString_amd64.s) | [IndexString_arm64.s](linux_ehoney/IndexString_arm64.s) | 未标注 | 否 | 仅源码 |

表中正文可由多个版本共用。“入口”链接指向保留本版本构建条件的汇编文件。头文件按各自入口所在目录查找。

## `linux_biscuit` · `IndexString`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/IndexString/v_02aa43b869624e31/) · [来源元数据](../../archive/amd64_arm64/IndexString/v_02aa43b869624e31/meta.json)

原始签名 `func(string,string)(int)`，归档平台 `linux`。后续建议为优先静态评估。

mit-pdos/biscuit

AMD64 符号 `IndexString`，7 条指令。上游文件 `src/internal/bytealg/index_amd64.s`。

ARM64 符号 `IndexString`，6 条指令。上游文件 `src/internal/bytealg/index_arm64.s`。

## `linux_ehoney` · `IndexString`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/IndexString/v_c7704d642166fd3b/) · [来源元数据](../../archive/amd64_arm64/IndexString/v_c7704d642166fd3b/meta.json)

原始签名 `func(string,string)(int)`，归档平台 `linux`。后续建议为优先静态评估。

seccome/Ehoney

AMD64 符号 `IndexString`，7 条指令。上游文件 `tool/go/src/internal/bytealg/index_amd64.s`。

ARM64 符号 `IndexString`，6 条指令。上游文件 `tool/go/src/internal/bytealg/index_arm64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- AMD64 与 ARM64，cloudflare/go，原包 `bytealg`，原实现 `v_588ca21ed691ad58`。
