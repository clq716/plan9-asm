# `publicationBarrier`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，0 个关联原始直接测试或基准。见[跨项目去重记录](../../../reports/cross-project-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_biscuit`](linux_biscuit/) | `runtime` | [publicationBarrier_amd64.s](linux_biscuit/publicationBarrier_amd64.s) | [publicationBarrier_arm64.s](linux_biscuit/publicationBarrier_arm64.s) | 未标注 | 否 | 仅源码 |

## `linux_biscuit` · `publicationBarrier`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/publicationBarrier/v_182ad3eb3edeb690/) · [来源元数据](../../archive/amd64_arm64/publicationBarrier/v_182ad3eb3edeb690/meta.json)

原始签名 `func()()`，归档平台 `linux`。后续建议为优先静态评估。

mit-pdos/biscuit

AMD64 符号 `publicationBarrier`，1 条指令。上游文件 `src/runtime/asm_amd64.s`。

ARM64 符号 `publicationBarrier`，2 条指令。上游文件 `src/runtime/atomic_arm64.s`。

AMD64 的内存顺序或编译屏障只需 RET，配对 ARM64 的 DMB 有实际语义。

原包为 runtime，正文未确认直接运行时状态或辅助符号依赖

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 mit-pdos/biscuit, zboya/golang_runtime_reading。
- ARM64 项目包括 mit-pdos/biscuit, zboya/golang_runtime_reading。
