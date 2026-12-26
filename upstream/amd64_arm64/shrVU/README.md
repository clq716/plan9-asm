# `shrVU`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 2 个实现，1 个关联原始直接测试或基准。见[跨项目去重记录](../../../reports/cross-project-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_biscuit`](linux_biscuit/) | `big` | [shrVU_amd64.s](linux_cloudflare_go/body/shrVU_amd64.s) · [入口](linux_biscuit/shrVU_amd64.s) | [shrVU_arm64.s](linux_biscuit/shrVU_arm64.s) | 未标注 | 否 | [测试与基准](linux_biscuit/function_test.go) |
| [`linux_cloudflare_go`](linux_cloudflare_go/) | `big` | [shrVU_amd64.s](linux_cloudflare_go/body/shrVU_amd64.s) · [入口](linux_cloudflare_go/shrVU_amd64.s) | [shrVU_arm64.s](linux_cloudflare_go/shrVU_arm64.s) | 未标注 | 是 | [测试与基准](linux_cloudflare_go/function_test.go) |

共用正文的版本保留各自汇编入口。头文件按入口目录查找。复制时保留整个函数目录及其相对路径。

## `linux_cloudflare_go` · `shrVU`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/shrVU/v_5f48504dcd663c4e/) · [来源元数据](../../archive/amd64_arm64/shrVU/v_5f48504dcd663c4e/meta.json)

原始签名 `func([]Word,[]Word,uint)(Word)`，归档平台 `linux`。后续建议为优先静态评估。

cloudflare/go

AMD64 符号 `shrVU`，24 条指令。上游文件 `src/math/big/arith_amd64.s`。

ARM64 符号 `shrVU`，71 条指令。上游文件 `src/math/big/arith_arm64.s`。

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 cloudflare/go, seccome/Ehoney。
- ARM64 项目包括 cloudflare/go, seccome/Ehoney。

## `linux_biscuit` · `shrVU`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/shrVU/v_e7d7a672d4dc8a35/) · [来源元数据](../../archive/amd64_arm64/shrVU/v_e7d7a672d4dc8a35/meta.json)

原始签名 `func([]Word,[]Word,uint)(Word)`，归档平台 `linux`。后续建议为优先静态评估。

mit-pdos/biscuit

AMD64 符号 `shrVU`，24 条指令。上游文件 `src/math/big/arith_amd64.s`。

ARM64 符号 `shrVU`，69 条指令。上游文件 `src/math/big/arith_arm64.s`。

## 功能测试和性能基准

在当前目录运行，单独测试某个版本时可进入表中用例文件所在的目录。

~~~bash
go test -v
go test -run '^$' -bench=. -benchmem
~~~

## 同名实现补充用例

[Linux 验证记录](../../../reports/linux-only-20261222/README.md) · [按实现查看结果](../../../reports/linux-only-20261222/index.html)

- [`linux_biscuit`](linux_biscuit/function_test.go)　逐字检查长度 0 到 64 的边界样本，覆盖 0、1、9、63 位移位及返回的移出位。 Linux 双架构 功能通过并已产出基准。
