# `addrOfInfo`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 1 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `trampoline` | [addrOfInfo_amd64.s](addrOfInfo_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

## `addrOfInfo`

[第一轮切片、配置及关联测试](../../archive/amd64/addrOfInfo/v_345ccb5e0cd7c314/) · [来源元数据](../../archive/amd64/addrOfInfo/v_345ccb5e0cd7c314/meta.json)

原始签名 `func()(uintptr)`，归档平台 `linux`。后续建议为复核平台构建条件。

u-root/u-root

AMD64 符号 `addrOfInfo`，3 条指令。上游文件 `pkg/boot/multiboot/internal/trampoline/trampoline_linux_amd64.s`。

原始平台条件见 `trampoline_linux_amd64.go；trampoline_linux_amd64.s；//go:build linux && amd64 && !tinygo`。
