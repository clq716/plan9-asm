# `xorSliceAVX512`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 1 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `roaring` | [xorSliceAVX512_amd64.s](xorSliceAVX512_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

## `xorSliceAVX512`

[第一轮切片、配置及关联测试](../../archive/amd64/xorSliceAVX512/v_b09fb67f03d27a7e/) · [来源元数据](../../archive/amd64/xorSliceAVX512/v_b09fb67f03d27a7e/meta.json)

原始签名 `func([]uint64,[]uint64,[]uint64)()`，归档平台 `linux`。后续建议为优先静态评估。

RoaringBitmap/roaring

AMD64 符号 `xorSliceAVX512`，37 条指令。上游文件 `bitsetops_avx512_amd64.s`。
