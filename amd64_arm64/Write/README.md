# `Write`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 2 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_go_fuse_barrier`](linux_go_fuse_barrier/) | `barrier` | [Write_amd64.s](linux_go_fuse_barrier/Write_amd64.s) | [Write_arm64.s](linux_go_fuse_barrier/Write_arm64.s) | 未标注 | 否 | 仅源码 |
| [`linux_tamago_reg`](linux_tamago_reg/) | `reg` | [Write_amd64.s](linux_tamago_reg/Write_amd64.s) | [Write_arm64.s](linux_tamago_reg/Write_arm64.s) | 未标注 | 否 | 仅源码 |

## `linux_go_fuse_barrier` · `Write`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/Write/v_95cffde3a27a6cab/) · [来源元数据](../../archive/amd64_arm64/Write/v_95cffde3a27a6cab/meta.json)

原始签名 `func()()`，归档平台 `linux`。后续建议为优先静态评估。

hanwen/go-fuse

AMD64 符号 `Write`，1 条指令。上游文件 `internal/barrier/barrier_amd64.s`。

ARM64 符号 `Write`，2 条指令。上游文件 `internal/barrier/barrier_arm64.s`。

AMD64 的内存顺序或编译屏障只需 RET，配对 ARM64 的 DMB 有实际语义。

## `linux_tamago_reg` · `Write`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/Write/v_c2d12693a3fe9125/) · [来源元数据](../../archive/amd64_arm64/Write/v_c2d12693a3fe9125/meta.json)

原始签名 `func(uint32,uint32)()`，归档平台 `linux`。后续建议为优先静态评估。

usbarmory/tamago

AMD64 符号 `Write`，4 条指令。上游文件 `internal/reg/reg_amd64.s`。

ARM64 符号 `Write`，4 条指令。上游文件 `internal/reg/reg_arm64.s`。
