# `Checksum`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 3 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `tschecksum` | [checksumAMD64_amd64.s](checksumAMD64_amd64.s) | 无 | AMD64 | 否 | 仅源码 |
| [`当前目录`](./) | `tschecksum` | [checksumAVX2_amd64.s](checksumAVX2_amd64.s) | 无 | AVX2+BMI2 | 否 | 仅源码 |
| [`当前目录`](./) | `tschecksum` | [checksumSSE2_amd64.s](checksumSSE2_amd64.s) | 无 | SSE2 | 否 | 仅源码 |

## `checksumAMD64`

[第一轮切片、配置及关联测试](../../archive/amd64/checksumAMD64/v_2a38d5eabfb078de/) · [来源元数据](../../archive/amd64/checksumAMD64/v_2a38d5eabfb078de/meta.json)

原始签名 `func([]byte,uint16)(uint16)`，归档平台 `linux`。后续建议为优先静态评估。

ProjectClash/Clash-Legacy

AMD64 符号 `checksumAMD64`，177 条指令。上游文件 `third_party/sing-tun/internal/tschecksum/checksum_generated_amd64.s`。

projects/ProjectClash/Clash-Legacy/src/third_party/sing-tun/internal/tschecksum/checksum_amd64.go:5,8,12,13,16,17，Checksum 调用函数变量 checksum，初始化按 CPU 覆盖其默认值。

## `checksumAVX2`

[第一轮切片、配置及关联测试](../../archive/amd64/checksumAVX2/v_ad068cd408de9ea8/) · [来源元数据](../../archive/amd64/checksumAVX2/v_ad068cd408de9ea8/meta.json)

原始签名 `func([]byte,uint16)(uint16)`，归档平台 `linux`。后续建议为优先静态评估。

ProjectClash/Clash-Legacy

AMD64 符号 `checksumAVX2`，178 条指令。上游文件 `third_party/sing-tun/internal/tschecksum/checksum_generated_amd64.s`。

projects/ProjectClash/Clash-Legacy/src/third_party/sing-tun/internal/tschecksum/checksum_amd64.go:5,8,12,13,16,17，Checksum 调用函数变量 checksum，初始化按 CPU 覆盖其默认值。

## `checksumSSE2`

[第一轮切片、配置及关联测试](../../archive/amd64/checksumSSE2/v_2ece1220ead26d48/) · [来源元数据](../../archive/amd64/checksumSSE2/v_2ece1220ead26d48/meta.json)

原始签名 `func([]byte,uint16)(uint16)`，归档平台 `linux`。后续建议为优先静态评估。

ProjectClash/Clash-Legacy

AMD64 符号 `checksumSSE2`，254 条指令。上游文件 `third_party/sing-tun/internal/tschecksum/checksum_generated_amd64.s`。

projects/ProjectClash/Clash-Legacy/src/third_party/sing-tun/internal/tschecksum/checksum_amd64.go:5,8,12,13,16,17，Checksum 调用函数变量 checksum，初始化按 CPU 覆盖其默认值。
