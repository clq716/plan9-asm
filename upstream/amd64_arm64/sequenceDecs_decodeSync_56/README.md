# `sequenceDecs_decodeSync_56`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 2 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `zstd` | [sequenceDecs_decodeSync_56_amd64.s](sequenceDecs_decodeSync_56_amd64.s) | [sequenceDecs_decodeSync_56_arm64.s](sequenceDecs_decodeSync_56_arm64.s) | AMD64 | 否 | 仅源码 |
| [`当前目录`](./) | `zstd` | [sequenceDecs_decodeSync_56_bmi2_amd64.s](sequenceDecs_decodeSync_56_bmi2_amd64.s) | [sequenceDecs_decodeSync_56_arm64.s](sequenceDecs_decodeSync_56_arm64.s) | BMI2 | 否 | 仅源码 |

## `sequenceDecs_decodeSync_56_amd64`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_decodeSync_56_amd64/v_3e2823dd038a3fb6/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_decodeSync_56_amd64/v_3e2823dd038a3fb6/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeSyncAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

klauspost/compress

AMD64 符号 `sequenceDecs_decodeSync_56_amd64`，400 条指令。上游文件 `zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_decodeSync_56_arm64`，393 条指令。上游文件 `zstd/seqdec_arm64.s`。

projects/klauspost/compress/src/zstd/seqdec_amd64.go:93,98,106，decodeSyncAsm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。seqdec_arm64.go:64 两者均对应 sequenceDecs_decodeSync_56_arm64。

## `sequenceDecs_decodeSync_56_bmi2`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/sequenceDecs_decodeSync_56_bmi2/v_4e13900f55090485/) · [来源元数据](../../archive/amd64_arm64/sequenceDecs_decodeSync_56_bmi2/v_4e13900f55090485/meta.json)

原始签名 `func(*sequenceDecs,*bitReader,*decodeSyncAsmContext)(int)`，归档平台 `linux`。后续建议为优先静态评估。

klauspost/compress

AMD64 符号 `sequenceDecs_decodeSync_56_bmi2`，382 条指令。上游文件 `zstd/seqdec_amd64.s`。

ARM64 符号 `sequenceDecs_decodeSync_56_arm64`，393 条指令。上游文件 `zstd/seqdec_arm64.s`。

projects/klauspost/compress/src/zstd/seqdec_amd64.go:93,98,106，decodeSyncAsm 在同一功能分支按 HasBMI2 选择实现，签名和实参一致。seqdec_arm64.go:64 两者均对应 sequenceDecs_decodeSync_56_arm64。
