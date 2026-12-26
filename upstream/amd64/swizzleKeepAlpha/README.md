# `swizzleKeepAlpha`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `pixelconv` | [swizzleKeepAlphaAVX2_amd64.s](swizzleKeepAlphaAVX2_amd64.s) | 无 | AVX2 | 否 | 仅源码 |
| [`当前目录`](./) | `pixelconv` | [swizzleKeepAlphaSSSE3_amd64.s](swizzleKeepAlphaSSSE3_amd64.s) | 无 | SSSE3 | 否 | 仅源码 |

## `swizzleKeepAlphaAVX2`

[第一轮切片、配置及关联测试](../../archive/amd64/swizzleKeepAlphaAVX2/v_725be3d1835a0ad7/) · [来源元数据](../../archive/amd64/swizzleKeepAlphaAVX2/v_725be3d1835a0ad7/meta.json)

原始签名 `func([]byte,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

TCNOco/TcNo-Acc-Switcher

AMD64 符号 `swizzleKeepAlphaAVX2`，38 条指令。上游文件 `internal/pixelconv/pixelconv_amd64.s`。

projects/TCNOco/TcNo-Acc-Switcher/src/internal/pixelconv/pixelconv_amd64_test.go:35,36，同一测试表为这些实现指定相同参考函数 swizzleKeepAlphaScalar，保留按像素透明度处理方式划分的两组。

## `swizzleKeepAlphaSSSE3`

[第一轮切片、配置及关联测试](../../archive/amd64/swizzleKeepAlphaSSSE3/v_c2af9b69452ca37c/) · [来源元数据](../../archive/amd64/swizzleKeepAlphaSSSE3/v_c2af9b69452ca37c/meta.json)

原始签名 `func([]byte,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

TCNOco/TcNo-Acc-Switcher

AMD64 符号 `swizzleKeepAlphaSSSE3`，37 条指令。上游文件 `internal/pixelconv/pixelconv_amd64.s`。

projects/TCNOco/TcNo-Acc-Switcher/src/internal/pixelconv/pixelconv_amd64_test.go:35,36，同一测试表为这些实现指定相同参考函数 swizzleKeepAlphaScalar，保留按像素透明度处理方式划分的两组。
