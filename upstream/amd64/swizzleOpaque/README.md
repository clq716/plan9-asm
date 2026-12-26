# `swizzleOpaque`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 3 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `pixelconv` | [swizzleOpaqueAVX2_amd64.s](swizzleOpaqueAVX2_amd64.s) | 无 | AVX2 | 否 | 仅源码 |
| [`当前目录`](./) | `pixelconv` | [swizzleOpaqueAVX2NT_amd64.s](swizzleOpaqueAVX2NT_amd64.s) | 无 | AVX2+NT | 否 | 仅源码 |
| [`当前目录`](./) | `pixelconv` | [swizzleOpaqueSSSE3_amd64.s](swizzleOpaqueSSSE3_amd64.s) | 无 | SSSE3 | 否 | 仅源码 |

## `swizzleOpaqueAVX2`

[第一轮切片、配置及关联测试](../../archive/amd64/swizzleOpaqueAVX2/v_29671aab075e5ac3/) · [来源元数据](../../archive/amd64/swizzleOpaqueAVX2/v_29671aab075e5ac3/meta.json)

原始签名 `func([]byte,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

TCNOco/TcNo-Acc-Switcher

AMD64 符号 `swizzleOpaqueAVX2`，45 条指令。上游文件 `internal/pixelconv/pixelconv_amd64.s`。

projects/TCNOco/TcNo-Acc-Switcher/src/internal/pixelconv/pixelconv_amd64_test.go:32,33,34，同一测试表为这些实现指定相同参考函数 swizzleOpaqueScalar，保留按像素透明度处理方式划分的两组，NT 版本单独要求对齐。

## `swizzleOpaqueAVX2NT`

[第一轮切片、配置及关联测试](../../archive/amd64/swizzleOpaqueAVX2NT/v_c7f825c0284a4ea1/) · [来源元数据](../../archive/amd64/swizzleOpaqueAVX2NT/v_c7f825c0284a4ea1/meta.json)

原始签名 `func([]byte,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

TCNOco/TcNo-Acc-Switcher

AMD64 符号 `swizzleOpaqueAVX2NT`，46 条指令。上游文件 `internal/pixelconv/pixelconv_amd64.s`。

projects/TCNOco/TcNo-Acc-Switcher/src/internal/pixelconv/pixelconv_amd64_test.go:32,33,34，同一测试表为这些实现指定相同参考函数 swizzleOpaqueScalar，保留按像素透明度处理方式划分的两组，NT 版本单独要求对齐。

## `swizzleOpaqueSSSE3`

[第一轮切片、配置及关联测试](../../archive/amd64/swizzleOpaqueSSSE3/v_b5fa490c2fe110db/) · [来源元数据](../../archive/amd64/swizzleOpaqueSSSE3/v_b5fa490c2fe110db/meta.json)

原始签名 `func([]byte,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

TCNOco/TcNo-Acc-Switcher

AMD64 符号 `swizzleOpaqueSSSE3`，44 条指令。上游文件 `internal/pixelconv/pixelconv_amd64.s`。

projects/TCNOco/TcNo-Acc-Switcher/src/internal/pixelconv/pixelconv_amd64_test.go:32,33,34，同一测试表为这些实现指定相同参考函数 swizzleOpaqueScalar，保留按像素透明度处理方式划分的两组，NT 版本单独要求对齐。
