# `ptrToFunc`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 1 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `main` | [ptrToFunc_amd64.s](ptrToFunc_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

## `ptrToFunc`

[第一轮切片、配置及关联测试](../../archive/amd64/ptrToFunc/v_6c4d35fddbed75e2/) · [来源元数据](../../archive/amd64/ptrToFunc/v_6c4d35fddbed75e2/meta.json)

原始签名 `func(unsafe.Pointer)(func() int) unsafe=unsafe`，归档平台 `linux`。后续建议为优先静态评估。

chai2010/advanced-go-programming-book

AMD64 符号 `ptrToFunc`，3 条指令。上游文件 `examples/ch3.6/closure-02/main_amd64.s`。
