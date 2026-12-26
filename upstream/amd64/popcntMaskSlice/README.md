# `popcntMaskSlice`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，2 个关联原始直接测试或基准。构建标签修复后，2 个实现均在 shanghai 上通过功能测试并产出基准。见[正式复测结果](../../../reports/build-tags-20261222-1429/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `roaring` | [_popcntMaskSliceAVX2_amd64.s](_popcntMaskSliceAVX2_amd64.s) | 无 | AVX2 | 是 | 函数组 |
| [`当前目录`](./) | `roaring` | [popcntMaskSliceAVX512_amd64.s](popcntMaskSliceAVX512_amd64.s) | 无 | AVX512 | 是 | 函数组 |

## `_popcntMaskSliceAVX2`

[第一轮切片、配置及关联测试](../../archive/amd64/_popcntMaskSliceAVX2/v_95b1a2e852ab3852/) · [来源元数据](../../archive/amd64/_popcntMaskSliceAVX2/v_95b1a2e852ab3852/meta.json)

原始签名 `func([]uint64,[]uint64)(uint64)`，归档平台 `linux`。后续建议为优先静态评估。

RoaringBitmap/roaring

AMD64 符号 `_popcntMaskSliceAVX2`，46 条指令。上游文件 `popcnt_avx2_amd64.s`。

原名以下划线开头，沿用的 Go 入口通过 `load_popcntMaskSliceAVX2_amd64.s` 引入该文件。

projects/RoaringBitmap/roaring/src/popcnt_avx2_amd64.go:45,46,48,49，popcntMaskSlice 以相同实参调用同签名实现，由 useAVX512Popcnt 和 useAVX2 分流，并共享 Go 回退函数。

## `popcntMaskSliceAVX512`

[第一轮切片、配置及关联测试](../../archive/amd64/popcntMaskSliceAVX512/v_fb2e78cd80505ba8/) · [来源元数据](../../archive/amd64/popcntMaskSliceAVX512/v_fb2e78cd80505ba8/meta.json)

原始签名 `func([]uint64,[]uint64)(uint64)`，归档平台 `linux`。后续建议为优先静态评估。

RoaringBitmap/roaring

AMD64 符号 `popcntMaskSliceAVX512`，55 条指令。上游文件 `popcnt_avx512_amd64.s`。

projects/RoaringBitmap/roaring/src/popcnt_avx2_amd64.go:45,46,48,49，popcntMaskSlice 以相同实参调用同签名实现，由 useAVX512Popcnt 和 useAVX2 分流，并共享 Go 回退函数。
