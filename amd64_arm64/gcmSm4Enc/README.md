# `gcmSm4Enc`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `sm4` | [gcmSm4Enc_amd64.s](gcmSm4Enc_amd64.s) | [gcmSm4Enc_arm64.s](gcmSm4Enc_arm64.s) | 未标注 | 否 | 仅源码 |

## `gcmSm4Enc`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/gcmSm4Enc/v_a6dec7140c843873/) · [来源元数据](../../archive/amd64_arm64/gcmSm4Enc/v_a6dec7140c843873/meta.json)

原始签名 `func(*[256]byte,[]byte,[]byte,*[16]byte,*[16]byte,[]uint32)()`，归档平台 `linux`。后续建议为优先静态评估。

emmansun/gmsm

AMD64 符号 `gcmSm4Enc`，14646 条指令。上游文件 `internal/sm4/gcm_amd64.s`。

ARM64 符号 `gcmSm4Enc`，937 条指令。上游文件 `internal/sm4/gcm_arm64.s`。
