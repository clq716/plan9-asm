# `hChaCha`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `hardware` | [hChaChaAVX2_amd64.s](hChaChaAVX2_amd64.s) | 无 | AVX2 | 否 | 仅源码 |
| [`当前目录`](./) | `hardware` | [hChaChaSSSE3_amd64.s](hChaChaSSSE3_amd64.s) | 无 | SSSE3 | 否 | 仅源码 |

## `hChaChaAVX2`

[第一轮切片、配置及关联测试](../../archive/amd64/hChaChaAVX2/v_85d835309b82b589/) · [来源元数据](../../archive/amd64/hChaChaAVX2/v_85d835309b82b589/meta.json)

原始签名 `func([]byte,[]byte,*byte)()`，归档平台 `linux`。后续建议为优先静态评估。

EddieIvan01/iox

AMD64 符号 `hChaChaAVX2`，55 条指令。上游文件 `crypto/chacha20/internal/hardware/impl_amd64.s`。

projects/EddieIvan01/iox/src/crypto/chacha20/internal/hardware/impl_amd64.go:30，同一来源包、同一组 Go 声明和相同签名，按指令集版本并列展示。

## `hChaChaSSSE3`

[第一轮切片、配置及关联测试](../../archive/amd64/hChaChaSSSE3/v_f9f978af18fd1c45/) · [来源元数据](../../archive/amd64/hChaChaSSSE3/v_f9f978af18fd1c45/meta.json)

原始签名 `func([]byte,[]byte,*byte)()`，归档平台 `linux`。后续建议为优先静态评估。

EddieIvan01/iox

AMD64 符号 `hChaChaSSSE3`，58 条指令。上游文件 `crypto/chacha20/internal/hardware/impl_amd64.s`。

projects/EddieIvan01/iox/src/crypto/chacha20/internal/hardware/impl_amd64.go:36，同一来源包、同一组 Go 声明和相同签名，按指令集版本并列展示。
