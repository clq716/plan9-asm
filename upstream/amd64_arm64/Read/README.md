# `Read`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `barrier` | [Read_amd64.s](Read_amd64.s) | [Read_arm64.s](Read_arm64.s) | 未标注 | 否 | 仅源码 |

## `Read`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/Read/v_f0a51ed4a74d41a7/) · [来源元数据](../../archive/amd64_arm64/Read/v_f0a51ed4a74d41a7/meta.json)

原始签名 `func()()`，归档平台 `linux`。后续建议为优先静态评估。

hanwen/go-fuse

AMD64 符号 `Read`，1 条指令。上游文件 `internal/barrier/barrier_amd64.s`。

ARM64 符号 `Read`，2 条指令。上游文件 `internal/barrier/barrier_arm64.s`。

AMD64 的内存顺序或编译屏障只需 RET，配对 ARM64 的 DMB 有实际语义。
