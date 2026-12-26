# `add`

[第二轮首页](../../README.md) · [完整索引](../../index.csv) · [另一分类中的同名目录](../../amd64/add/README.md)

分类 `amd64_arm64`，共 1 个实现，0 个关联原始直接测试或基准。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `lib` | [add_amd64.s](add_amd64.s) | [add_arm64.s](add_arm64.s) | 未标注 | 否 | [测试与基准](function_test.go) |

## `add`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/add/v_a6fd00c5412af870/) · [来源元数据](../../archive/amd64_arm64/add/v_a6fd00c5412af870/meta.json)

原始签名 `func(int64,int64)(int64)`，归档平台 `linux`。后续建议为优先静态评估。

bazel-contrib/rules_go

AMD64 符号 `add`，5 条指令。上游文件 `tests/legacy/examples/lib/add_amd64.s`。

ARM64 符号 `add`，5 条指令。上游文件 `tests/legacy/examples/lib/add_arm64.s`。

## 功能测试和性能基准

在当前目录运行，单独测试某个版本时可进入表中用例文件所在的目录。

~~~bash
go test -v
go test -run '^$' -bench=. -benchmem
~~~

## 同名实现补充用例

[Linux 验证记录](../../../reports/linux-only-20261222/README.md) · [按实现查看结果](../../../reports/linux-only-20261222/index.html)

- [`add`](function_test.go)　与 Go 同类型运算对照，覆盖异号、不对称操作数、零和有符号溢出，基准固定一个操作数。 Linux 双架构 功能通过并已产出基准。
