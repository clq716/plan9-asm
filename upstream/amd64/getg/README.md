# `getg`

[第二轮首页](../../README.md) · [完整索引](../../index.csv) · [另一分类中的同名目录](../../amd64_arm64/getg/README.md)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_advanced_go_programming_book_main`](linux_advanced_go_programming_book_main/) | `main` | [getg_amd64.s](linux_advanced_go_programming_book_main/getg_amd64.s) | 无 | 未标注 | 否 | 仅源码 |
| [`linux_eggos_kernel`](linux_eggos_kernel/) | `kernel` | [getg_amd64.s](linux_eggos_kernel/getg_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

## `linux_advanced_go_programming_book_main` · `getg`

[第一轮切片、配置及关联测试](../../archive/amd64/getg/v_386109b1935ec818/) · [来源元数据](../../archive/amd64/getg/v_386109b1935ec818/meta.json)

原始签名 `func()(unsafe.Pointer) unsafe=unsafe`，归档平台 `linux`。后续建议为按依赖环境单列。

chai2010/advanced-go-programming-book

AMD64 符号 `getg`，3 条指令。上游文件 `examples/ch3.8/ch3.8-4/main_amd64.s`。

amd64 从 TLS 或 g 寄存器读取 goroutine 状态，MOVQ (TLS), AX

## `linux_eggos_kernel` · `getg`

[第一轮切片、配置及关联测试](../../archive/amd64/getg/v_5b9bea2c391a969b/) · [来源元数据](../../archive/amd64/getg/v_5b9bea2c391a969b/meta.json)

原始签名 `func()(uintptr)`，归档平台 `linux`。后续建议为按依赖环境单列。

icexin/eggos

AMD64 符号 `getg`，4 条指令。上游文件 `kernel/asm_amd64.s`。

amd64 从 TLS 或 g 寄存器读取 goroutine 状态，get_tls(CX)
