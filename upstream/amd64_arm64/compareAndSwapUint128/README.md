# `compareAndSwapUint128`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `lscq` | [compareAndSwapUint128_amd64.s](compareAndSwapUint128_amd64.s) | [compareAndSwapUint128_arm64.s](compareAndSwapUint128_arm64.s) | 未标注 | 否 | 仅源码 |

## `compareAndSwapUint128`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/compareAndSwapUint128/v_b840d370f7544d1e/) · [来源元数据](../../archive/amd64_arm64/compareAndSwapUint128/v_b840d370f7544d1e/meta.json)

原始签名 `func(*uint128,uint64,uint64,uint64,uint64)(bool)`，归档平台 `linux`。后续建议为优先静态评估。

bytedance/gopkg

AMD64 符号 `compareAndSwapUint128`，9 条指令。上游文件 `collection/lscq/asm.s`。

ARM64 符号 `compareAndSwapUint128`，26 条指令。上游文件 `collection/lscq/asm_arm64.s`。
