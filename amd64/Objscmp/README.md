# `Objscmp`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 1 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `runtime` | [Objscmp_amd64.s](Objscmp_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

## `Objscmp`

[第一轮切片、配置及关联测试](../../archive/amd64/Objscmp/v_d1b2e40055faa757/) · [来源元数据](../../archive/amd64/Objscmp/v_d1b2e40055faa757/meta.json)

原始签名 `func(*Resobjs_t,*Resobjs_t)(uint)`，归档平台 `linux`。后续建议为复核平台构建条件。

mit-pdos/biscuit

AMD64 符号 `Objscmp`，34 条指令。上游文件 `src/runtime/asm_amd64.s`。

原包为 runtime，正文未确认直接运行时状态或辅助符号依赖

原始平台条件见 `os_linux.go`。
