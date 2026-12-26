# `mulAddVWW`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 3 个实现，1 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_cloudflare_go`](linux_cloudflare_go/) | `big` | [mulAddVWW_amd64.s](linux_cloudflare_go/body/mulAddVWW_amd64.s) · [入口](linux_cloudflare_go/mulAddVWW_amd64.s) | [mulAddVWW_arm64.s](linux_cloudflare_go/mulAddVWW_arm64.s) | 未标注 | 是 | 函数组 |
| [`linux_biscuit_and_golang_runtime_reading`](linux_biscuit_and_golang_runtime_reading/) | `big` | [mulAddVWW_amd64.s](linux_cloudflare_go/body/mulAddVWW_amd64.s) · [入口](linux_biscuit_and_golang_runtime_reading/mulAddVWW_amd64.s) | [mulAddVWW_arm64.s](linux_biscuit_and_golang_runtime_reading/mulAddVWW_arm64.s) | 未标注 | 否 | [测试与基准](linux_biscuit_and_golang_runtime_reading/function_test.go) |
| [`linux_golang_go_and_tango`](linux_golang_go_and_tango/) | `big` | [mulAddVWW_amd64.s](linux_golang_go_and_tango/mulAddVWW_amd64.s) | [mulAddVWW_arm64.s](linux_golang_go_and_tango/mulAddVWW_arm64.s) | 未标注 | 否 | [测试与基准](linux_golang_go_and_tango/function_test.go) |

表中正文可由多个版本共用。“入口”链接指向保留本版本构建条件的汇编文件。头文件按各自入口所在目录查找。

## `linux_cloudflare_go` · `mulAddVWW`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/mulAddVWW/v_76e3946dc4d8e579/) · [来源元数据](../../archive/amd64_arm64/mulAddVWW/v_76e3946dc4d8e579/meta.json)

原始签名 `func([]Word,[]Word,Word,Word)(Word)`，归档平台 `linux`。后续建议为优先静态评估。

cloudflare/go

AMD64 符号 `mulAddVWW`，48 条指令。上游文件 `src/math/big/arith_amd64.s`。

ARM64 符号 `mulAddVWW`，46 条指令。上游文件 `src/math/big/arith_arm64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- AMD64 与 ARM64，seccome/Ehoney，原包 `big`，原实现 `v_538e7703baa503c0`。

## `linux_biscuit_and_golang_runtime_reading` · `mulAddVWW`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/mulAddVWW/v_b819bc85e7222c3b/) · [来源元数据](../../archive/amd64_arm64/mulAddVWW/v_b819bc85e7222c3b/meta.json)

原始签名 `func([]Word,[]Word,Word,Word)(Word)`，归档平台 `linux`。后续建议为优先静态评估。

mit-pdos/biscuit, zboya/golang_runtime_reading

AMD64 符号 `mulAddVWW`，48 条指令。上游文件 `src/math/big/arith_amd64.s`。

ARM64 符号 `mulAddVWW`，17 条指令。上游文件 `src/math/big/arith_arm64.s`。

## `linux_golang_go_and_tango` · `mulAddVWW`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/mulAddVWW/v_e1f6aa1a8430d893/) · [来源元数据](../../archive/amd64_arm64/mulAddVWW/v_e1f6aa1a8430d893/meta.json)

原始签名 `func([]Word,[]Word,Word,Word)(Word)`，归档平台 `linux`。后续建议为优先静态评估。

bytedance/tango, golang/go

AMD64 符号 `mulAddVWW`，52 条指令。上游文件 `src/math/big/arith_amd64.s`。

ARM64 符号 `mulAddVWW`，54 条指令。上游文件 `src/math/big/arith_arm64.s`。

## 功能测试和性能基准

在当前目录运行，单独测试某个版本时可进入表中用例文件所在的目录。

~~~bash
go test -v
go test -run '^$' -bench=. -benchmem
~~~

## 同名实现补充用例

[Linux 验证记录](../../../reports/linux-only-20261222/README.md) · [按实现查看结果](../../../reports/linux-only-20261222/index.html)

- [`linux_biscuit_and_golang_runtime_reading`](linux_biscuit_and_golang_runtime_reading/function_test.go)　复用同签名的逐字参考实现，核对所有输出字和返回的进位或借位，覆盖零长度及多组展开边界。 Linux 双架构 功能通过并已产出基准。
- [`linux_golang_go_and_tango`](linux_golang_go_and_tango/function_test.go)　复用同签名的逐字参考实现，核对所有输出字和返回的进位或借位，覆盖零长度及多组展开边界。 Linux 双架构 功能通过并已产出基准。
