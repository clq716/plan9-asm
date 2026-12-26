# `Xchg`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 2 个实现，1 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_ehoney`](linux_ehoney/) | `atomic` | [Xchg_amd64.s](linux_ehoney/Xchg_amd64.s) | [Xchg_arm64.s](linux_ehoney/Xchg_arm64.s) | 未标注 | 是 | 函数组 |
| [`linux_biscuit_and_golang_runtime_reading`](linux_biscuit_and_golang_runtime_reading/) | `atomic` | [Xchg_amd64.s](linux_ehoney/Xchg_amd64.s) · [入口](linux_biscuit_and_golang_runtime_reading/Xchg_amd64.s) | [Xchg_arm64.s](linux_biscuit_and_golang_runtime_reading/Xchg_arm64.s) | 未标注 | 否 | [测试与基准](linux_biscuit_and_golang_runtime_reading/function_test.go) |

表中正文可由多个版本共用。“入口”链接指向保留本版本构建条件的汇编文件。头文件按各自入口所在目录查找。

## `linux_ehoney` · `Xchg`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/Xchg/v_14b5e32665bdd922/) · [来源元数据](../../archive/amd64_arm64/Xchg/v_14b5e32665bdd922/meta.json)

原始签名 `func(*uint32,uint32)(uint32)`，归档平台 `linux`。后续建议为优先静态评估。

seccome/Ehoney

AMD64 符号 `Xchg`，5 条指令。上游文件 `tool/go/src/runtime/internal/atomic/asm_amd64.s`。

ARM64 符号 `Xchg`，7 条指令。上游文件 `tool/go/src/runtime/internal/atomic/atomic_arm64.s`。

## `linux_biscuit_and_golang_runtime_reading` · `Xchg`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/Xchg/v_787df52b4199124b/) · [来源元数据](../../archive/amd64_arm64/Xchg/v_787df52b4199124b/meta.json)

原始签名 `func(*uint32,uint32)(uint32)`，归档平台 `linux`。后续建议为优先静态评估。

mit-pdos/biscuit, zboya/golang_runtime_reading

AMD64 符号 `Xchg`，5 条指令。上游文件 `src/runtime/internal/atomic/asm_amd64.s`。

ARM64 符号 `Xchg`，7 条指令。上游文件 `src/runtime/internal/atomic/atomic_arm64.s`。

## 功能测试和性能基准

在当前目录运行，单独测试某个版本时可进入表中用例文件所在的目录。

~~~bash
go test -v
go test -run '^$' -bench=. -benchmem
~~~

## 同名实现补充用例

[Linux 验证记录](../../../reports/linux-only-20261222/README.md) · [按实现查看结果](../../../reports/linux-only-20261222/index.html)

- [`linux_biscuit_and_golang_runtime_reading`](linux_biscuit_and_golang_runtime_reading/function_test.go)　使用原 ABI0 跳转适配器绑定实际汇编，验证操作返回值及写回结果，分开构建同名外部符号。 Linux 双架构 功能通过并已产出基准。
