# `sequenceDecs_decodeSync`

[第二轮首页](../../README.md) · [完整索引](../../index.csv) · [另一分类中的同名目录](../../amd64_arm64/sequenceDecs_decodeSync/README.md)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `zstd` | [sequenceDecs_decodeSync_amd64.s](sequenceDecs_decodeSync_amd64.s) | 无 | AMD64 | 否 | 仅源码 |
| [`当前目录`](./) | `zstd` | [sequenceDecs_decodeSync_bmi2_amd64.s](sequenceDecs_decodeSync_bmi2_amd64.s) | 无 | BMI2 | 否 | 仅源码 |

## `sequenceDecs_decodeSync_amd64`

[第一轮切片、配置及关联测试](../../archive/amd64/sequenceDecs_decodeSync_amd64/v_b3e4bbacec0b3cf5/) · [来源元数据](../../archive/amd64/sequenceDecs_decodeSync_amd64/v_b3e4bbacec0b3cf5/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeSyncAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

ccfos/huatuo

AMD64 符号 `sequenceDecs_decodeSync_amd64`，414 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_amd64.s`。

projects/ccfos/huatuo/src/vendor/github.com/klauspost/compress/zstd/seqdec_amd64.go:107,111,117，decodeSyncSimple 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。

## `sequenceDecs_decodeSync_bmi2`

[第一轮切片、配置及关联测试](../../archive/amd64/sequenceDecs_decodeSync_bmi2/v_04c516fbcda92661/) · [来源元数据](../../archive/amd64/sequenceDecs_decodeSync_bmi2/v_04c516fbcda92661/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeSyncAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

ccfos/huatuo

AMD64 符号 `sequenceDecs_decodeSync_bmi2`，378 条指令。上游文件 `vendor/github.com/klauspost/compress/zstd/seqdec_amd64.s`。

projects/ccfos/huatuo/src/vendor/github.com/klauspost/compress/zstd/seqdec_amd64.go:107,111,117，decodeSyncSimple 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。
