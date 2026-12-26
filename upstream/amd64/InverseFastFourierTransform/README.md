# `InverseFastFourierTransform`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 3 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `calc` | [__inverseFastFourierTransform_AVX_amd64.s](__inverseFastFourierTransform_AVX_amd64.s) | 无 | AVX | 否 | 函数组 |
| [`当前目录`](./) | `calc` | [__inverseFastFourierTransform_AVX512_amd64.s](__inverseFastFourierTransform_AVX512_amd64.s) | 无 | AVX512 | 否 | 函数组 |
| [`当前目录`](./) | `calc` | [__inverseFastFourierTransform_AVX_FMA_amd64.s](__inverseFastFourierTransform_AVX_FMA_amd64.s) | 无 | AVX+FMA | 否 | 函数组 |

## `__inverseFastFourierTransform_AVX`

[第一轮切片、配置及关联测试](../../archive/amd64/__inverseFastFourierTransform_AVX/v_3ae8427766223474/) · [来源元数据](../../archive/amd64/__inverseFastFourierTransform_AVX/v_3ae8427766223474/meta.json)

原始签名 `func([]complex128,[]complex128)()`，归档平台 `linux`。后续建议为优先静态评估。

monetr/monetr

AMD64 符号 `__inverseFastFourierTransform_AVX`，107 条指令。上游文件 `server/internal/calc/fourier_amd64.s`。

原名以下划线开头，沿用的 Go 入口通过 `load__inverseFastFourierTransform_AVX_amd64.s` 引入该文件。

projects/monetr/monetr/src/server/internal/calc/fourier_amd64.go:30,33,36、projects/monetr/monetr/src/server/internal/calc/fourier.go:122，InverseFastFourierTransform 调用同一函数变量 inverseFastFourierTransform，包初始化时按 CPU 特性选择同签名实现。

## `__inverseFastFourierTransform_AVX512`

[第一轮切片、配置及关联测试](../../archive/amd64/__inverseFastFourierTransform_AVX512/v_31025e266c0b998a/) · [来源元数据](../../archive/amd64/__inverseFastFourierTransform_AVX512/v_31025e266c0b998a/meta.json)

原始签名 `func([]complex128,[]complex128)()`，归档平台 `linux`。后续建议为优先静态评估。

monetr/monetr

AMD64 符号 `__inverseFastFourierTransform_AVX512`，191 条指令。上游文件 `server/internal/calc/fourier_amd64.s`。

原名以下划线开头，沿用的 Go 入口通过 `load__inverseFastFourierTransform_AVX512_amd64.s` 引入该文件。

projects/monetr/monetr/src/server/internal/calc/fourier_amd64.go:30,33,36、projects/monetr/monetr/src/server/internal/calc/fourier.go:122，InverseFastFourierTransform 调用同一函数变量 inverseFastFourierTransform，包初始化时按 CPU 特性选择同签名实现。

## `__inverseFastFourierTransform_AVX_FMA`

[第一轮切片、配置及关联测试](../../archive/amd64/__inverseFastFourierTransform_AVX_FMA/v_0fca7cccd49d7ccb/) · [来源元数据](../../archive/amd64/__inverseFastFourierTransform_AVX_FMA/v_0fca7cccd49d7ccb/meta.json)

原始签名 `func([]complex128,[]complex128)()`，归档平台 `linux`。后续建议为优先静态评估。

monetr/monetr

AMD64 符号 `__inverseFastFourierTransform_AVX_FMA`，102 条指令。上游文件 `server/internal/calc/fourier_amd64.s`。

原名以下划线开头，沿用的 Go 入口通过 `load__inverseFastFourierTransform_AVX_FMA_amd64.s` 引入该文件。

projects/monetr/monetr/src/server/internal/calc/fourier_amd64.go:30,33,36、projects/monetr/monetr/src/server/internal/calc/fourier.go:122，InverseFastFourierTransform 调用同一函数变量 inverseFastFourierTransform，包初始化时按 CPU 特性选择同签名实现。
