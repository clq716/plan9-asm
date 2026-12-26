# `subVV`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 3 个实现，1 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_golang_go_and_tango`](linux_golang_go_and_tango/) | `big` | [subVV_amd64.s](linux_golang_go_and_tango/subVV_amd64.s) | [subVV_arm64.s](linux_golang_go_and_tango/subVV_arm64.s) | 未标注 | 否 | [测试与基准](linux_golang_go_and_tango/function_test.go) |
| [`linux_cloudflare_go`](linux_cloudflare_go/) | `big` | [subVV_amd64.s](linux_cloudflare_go/body/subVV_amd64.s) · [入口](linux_cloudflare_go/subVV_amd64.s) | [subVV_arm64.s](linux_cloudflare_go/subVV_arm64.s) | 未标注 | 是 | 函数组 |
| [`linux_golang_runtime_reading`](linux_golang_runtime_reading/) | `big` | [subVV_amd64.s](linux_cloudflare_go/body/subVV_amd64.s) · [入口](linux_golang_runtime_reading/subVV_amd64.s) | [subVV_arm64.s](linux_golang_runtime_reading/subVV_arm64.s) | 未标注 | 否 | [测试与基准](linux_golang_runtime_reading/function_test.go) |

表中正文可由多个版本共用。“入口”链接指向保留本版本构建条件的汇编文件。头文件按各自入口所在目录查找。

## `linux_golang_go_and_tango` · `subVV`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/subVV/v_4f839c918f928776/) · [来源元数据](../../archive/amd64_arm64/subVV/v_4f839c918f928776/meta.json)

原始签名 `func([]Word,[]Word,[]Word)(Word)`，归档平台 `linux`。后续建议为优先静态评估。

bytedance/tango, golang/go

AMD64 符号 `subVV`，44 条指令。上游文件 `src/math/big/arith_amd64.s`。

ARM64 符号 `subVV`，31 条指令。上游文件 `src/math/big/arith_arm64.s`。

## `linux_cloudflare_go` · `subVV`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/subVV/v_57576e9179ed9760/) · [来源元数据](../../archive/amd64_arm64/subVV/v_57576e9179ed9760/meta.json)

原始签名 `func([]Word,[]Word,[]Word)(Word)`，归档平台 `linux`。后续建议为优先静态评估。

cloudflare/go

AMD64 符号 `subVV`，38 条指令。上游文件 `src/math/big/arith_amd64.s`。

ARM64 符号 `subVV`，34 条指令。上游文件 `src/math/big/arith_arm64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- AMD64 与 ARM64，mit-pdos/biscuit, seccome/Ehoney，原包 `big`，原实现 `v_5aff551a67732a9b`。

## `linux_golang_runtime_reading` · `subVV`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/subVV/v_917ae705dda6676c/) · [来源元数据](../../archive/amd64_arm64/subVV/v_917ae705dda6676c/meta.json)

原始签名 `func([]Word,[]Word,[]Word)(Word)`，归档平台 `linux`。后续建议为优先静态评估。

zboya/golang_runtime_reading

AMD64 符号 `subVV`，38 条指令。上游文件 `src/math/big/arith_amd64.s`。

ARM64 符号 `subVV`，15 条指令。上游文件 `src/math/big/arith_arm64.s`。

## 功能测试和性能基准

在当前目录运行，单独测试某个版本时可进入表中用例文件所在的目录。

~~~bash
go test -v
go test -run '^$' -bench=. -benchmem
~~~

## 同名实现补充用例

[Linux 验证记录](../../../reports/linux-only-20261222/README.md) · [按实现查看结果](../../../reports/linux-only-20261222/index.html)

- [`linux_golang_go_and_tango`](linux_golang_go_and_tango/function_test.go)　复用同签名的逐字参考实现，核对所有输出字和返回的进位或借位，覆盖零长度及多组展开边界。 Linux 双架构 功能通过并已产出基准。
- [`linux_golang_runtime_reading`](linux_golang_runtime_reading/function_test.go)　复用同签名的逐字参考实现，核对所有输出字和返回的进位或借位，覆盖零长度及多组展开边界。 Linux 双架构 功能通过并已产出基准。
