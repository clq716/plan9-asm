# `encryptSm4Xts`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `sm4` | [encryptSm4Xts_amd64.s](encryptSm4Xts_amd64.s) | [encryptSm4Xts_arm64.s](encryptSm4Xts_arm64.s) | 未标注 | 否 | 仅源码 |

## `encryptSm4Xts`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/encryptSm4Xts/v_62a3a04300198da3/) · [来源元数据](../../archive/amd64_arm64/encryptSm4Xts/v_62a3a04300198da3/meta.json)

原始签名 `func(*uint32,*[BlockSize]byte,[]byte,[]byte,bool)()`，归档平台 `linux`。后续建议为优先静态评估。

emmansun/gmsm

AMD64 符号 `encryptSm4Xts`，16561 条指令。上游文件 `internal/sm4/xts_amd64.s`。

ARM64 符号 `encryptSm4Xts`，1040 条指令。上游文件 `internal/sm4/xts_arm64.s`。
