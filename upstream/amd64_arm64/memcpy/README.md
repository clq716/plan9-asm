# `memcpy`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 2 个实现，0 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_clash_legacy`](linux_clash_legacy/) | `safecopy` | [memcpy_amd64.s](linux_gvisor/memcpy_amd64.s) · [入口](linux_clash_legacy/memcpy_amd64.s) | [memcpy_arm64.s](linux_clash_legacy/memcpy_arm64.s) | 未标注 | 否 | 仅源码 |
| [`linux_gvisor`](linux_gvisor/) | `safecopy` | [memcpy_amd64.s](linux_gvisor/memcpy_amd64.s) | [memcpy_arm64.s](linux_gvisor/memcpy_arm64.s) | 未标注 | 否 | 仅源码 |

表中正文可由多个版本共用。“入口”链接指向保留本版本构建条件的汇编文件。头文件按各自入口所在目录查找。

## `linux_clash_legacy` · `memcpy`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/memcpy/v_4318b774764ce033/) · [来源元数据](../../archive/amd64_arm64/memcpy/v_4318b774764ce033/meta.json)

原始签名 `func(uintptr,uintptr,uintptr)(uintptr,int32)`，归档平台 `linux`。后续建议为优先静态评估。

ProjectClash/Clash-Legacy

AMD64 符号 `memcpy`，149 条指令。上游文件 `third_party/gvisor/pkg/safecopy/memcpy_amd64.s`。

ARM64 符号 `memcpy`，25 条指令。上游文件 `third_party/gvisor/pkg/safecopy/memcpy_arm64.s`。

## `linux_gvisor` · `memcpy`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/memcpy/v_96d8581ef5c83c1e/) · [来源元数据](../../archive/amd64_arm64/memcpy/v_96d8581ef5c83c1e/meta.json)

原始签名 `func(uintptr,uintptr,uintptr)(uintptr,int32)`，归档平台 `linux`。后续建议为优先静态评估。

gvisor/gvisor

AMD64 符号 `memcpy`，149 条指令。上游文件 `pkg/safecopy/memcpy_amd64.s`。

ARM64 符号 `memcpy`，29 条指令。上游文件 `pkg/safecopy/memcpy_arm64.s`。
