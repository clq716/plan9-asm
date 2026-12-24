# `sequenceDecs_decodeSync_safe`

[第二轮首页](../../README.md) · [完整索引](../../index.csv) · [另一分类中的同名目录](../../amd64_arm64/sequenceDecs_decodeSync_safe/README.md)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `zstd` | [sequenceDecs_decodeSync_safe_amd64.s](sequenceDecs_decodeSync_safe_amd64.s) | 无 | AMD64 | 否 | 仅源码 |
| [`当前目录`](./) | `zstd` | [sequenceDecs_decodeSync_safe_bmi2_amd64.s](sequenceDecs_decodeSync_safe_bmi2_amd64.s) | 无 | BMI2 | 否 | 仅源码 |

## `sequenceDecs_decodeSync_safe_amd64`

[第一轮切片、配置及关联测试](../../archive/amd64/sequenceDecs_decodeSync_safe_amd64/v_3aa1c4da21e6000d/) · [来源元数据](../../archive/amd64/sequenceDecs_decodeSync_safe_amd64/v_3aa1c4da21e6000d/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeSyncAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

ccfos/huatuo

AMD64 符号 `sequenceDecs_decodeSync_safe_amd64`，492 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_amd64.s`。

projects/ccfos/huatuo/src/vendor/github.com/klauspost/compress/zstd/seqdec_amd64.go:107,109,115，decodeSyncSimple 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。

## `sequenceDecs_decodeSync_safe_bmi2`

[第一轮切片、配置及关联测试](../../archive/amd64/sequenceDecs_decodeSync_safe_bmi2/v_1276c8c557944660/) · [来源元数据](../../archive/amd64/sequenceDecs_decodeSync_safe_bmi2/v_1276c8c557944660/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeSyncAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

ccfos/huatuo

AMD64 符号 `sequenceDecs_decodeSync_safe_bmi2`，456 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_amd64.s`。

projects/ccfos/huatuo/src/vendor/github.com/klauspost/compress/zstd/seqdec_amd64.go:107,109,115，decodeSyncSimple 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。
