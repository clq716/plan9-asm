# `decompress1x_main_loop`

[第二轮首页](../../README.md) · [完整索引](../../index.csv) · [另一分类中的同名目录](../../amd64_arm64/decompress1x_main_loop/README.md)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `huff0` | [decompress1x_main_loop_amd64.s](decompress1x_main_loop_amd64.s) | 无 | AMD64 | 否 | 仅源码 |
| [`当前目录`](./) | `huff0` | [decompress1x_main_loop_bmi2_amd64.s](decompress1x_main_loop_bmi2_amd64.s) | 无 | BMI2 | 否 | 仅源码 |

## `decompress1x_main_loop_amd64`

[第一轮切片、配置及关联测试](../../archive/amd64/decompress1x_main_loop_amd64/v_071cbf2574f93095/) · [来源元数据](../../archive/amd64/decompress1x_main_loop_amd64/v_071cbf2574f93095/meta.json)

原始签名 `func(*decompress1xContext)()`，归档平台 `linux`。后续建议为优先静态评估。

ccfos/huatuo

AMD64 符号 `decompress1x_main_loop_amd64`，83 条指令。上游文件 `vendor/github.com/klauspost/compress/huff0/decompress_amd64.s`。

projects/ccfos/huatuo/src/vendor/github.com/klauspost/compress/huff0/decompress_amd64.go:199,200,202，Decompress1X 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。

## `decompress1x_main_loop_bmi2`

[第一轮切片、配置及关联测试](../../archive/amd64/decompress1x_main_loop_bmi2/v_b816f219a19a4730/) · [来源元数据](../../archive/amd64/decompress1x_main_loop_bmi2/v_b816f219a19a4730/meta.json)

原始签名 `func(*decompress1xContext)()`，归档平台 `linux`。后续建议为优先静态评估。

ccfos/huatuo

AMD64 符号 `decompress1x_main_loop_bmi2`，73 条指令。上游文件 `vendor/github.com/klauspost/compress/huff0/decompress_amd64.s`。

projects/ccfos/huatuo/src/vendor/github.com/klauspost/compress/huff0/decompress_amd64.go:199,200,202，Decompress1X 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。
