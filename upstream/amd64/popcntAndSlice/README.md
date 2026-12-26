# `popcntAndSlice`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，2 个关联原始直接测试或基准。构建标签修复后，2 个实现均在 shanghai 上通过功能测试并产出基准。见[正式复测结果](../../../reports/build-tags-20261222-1429/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `roaring` | [_popcntAndSliceAVX2_amd64.s](_popcntAndSliceAVX2_amd64.s) | 无 | AVX2 | 是 | 函数组 |
| [`当前目录`](./) | `roaring` | [popcntAndSliceAVX512_amd64.s](popcntAndSliceAVX512_amd64.s) | 无 | AVX512 | 是 | 函数组 |

## `_popcntAndSliceAVX2`

[第一轮切片、配置及关联测试](../../archive/amd64/_popcntAndSliceAVX2/v_19946de6003f2afd/) · [来源元数据](../../archive/amd64/_popcntAndSliceAVX2/v_19946de6003f2afd/meta.json)

原始签名 `func([]uint64,[]uint64)(uint64)`，归档平台 `linux`。后续建议为优先静态评估。

RoaringBitmap/roaring

AMD64 符号 `_popcntAndSliceAVX2`，44 条指令。上游文件 `popcnt_avx2_amd64.s`。

原名以下划线开头，沿用的 Go 入口通过 `load_popcntAndSliceAVX2_amd64.s` 引入该文件。

projects/RoaringBitmap/roaring/src/popcnt_avx2_amd64.go:55,56,58,59，popcntAndSlice 以相同实参调用同签名实现，由 useAVX512Popcnt 和 useAVX2 分流，并共享 Go 回退函数。

## `popcntAndSliceAVX512`

[第一轮切片、配置及关联测试](../../archive/amd64/popcntAndSliceAVX512/v_5c3e7ab82b02917c/) · [来源元数据](../../archive/amd64/popcntAndSliceAVX512/v_5c3e7ab82b02917c/meta.json)

原始签名 `func([]uint64,[]uint64)(uint64)`，归档平台 `linux`。后续建议为优先静态评估。

RoaringBitmap/roaring

AMD64 符号 `popcntAndSliceAVX512`，54 条指令。上游文件 `popcnt_avx512_amd64.s`。

projects/RoaringBitmap/roaring/src/popcnt_avx2_amd64.go:55,56,58,59，popcntAndSlice 以相同实参调用同签名实现，由 useAVX512Popcnt 和 useAVX2 分流，并共享 Go 回退函数。
