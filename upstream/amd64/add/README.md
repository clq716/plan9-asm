# `add`

[第二轮首页](../../README.md) · [完整索引](../../index.csv) · [另一分类中的同名目录](../../amd64_arm64/add/README.md)

分类 `amd64`，共 1 个实现，0 个关联原始直接测试或基准。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_scion_hub`](linux_scion_hub/) | `hub` | [add_amd64.s](linux_scion_hub/add_amd64.s) | 无 | 未标注 | 否 | [测试与基准](linux_scion_hub/function_test.go) |

## `linux_scion_hub` · `add`

[第一轮切片、配置及关联测试](../../archive/amd64/add/v_0c32cb14d1aeef1d/) · [来源元数据](../../archive/amd64/add/v_0c32cb14d1aeef1d/meta.json)

原始签名 `func(int,int)(int)`，归档平台 `linux`。后续建议为优先静态评估。

GoogleCloudPlatform/scion

AMD64 符号 `add`，4 条指令。上游文件 `hack/pkgmove/testdata/asm/in/hub/add_amd64.s`。

## 功能测试和性能基准

进入当前函数目录后可运行以下命令。各版本的平台和验证结果见本页及语料首页。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

[分版本入口](versions_test.go) 仅运行当前系统对应的已接入版本。每个版本在独立模块内计时。

[Linux 验证记录](../../../reports/linux-only-20261222/README.md) · [按实现查看结果](../../../reports/linux-only-20261222/index.html)

- [`linux_scion_hub`](linux_scion_hub/function_test.go)　与 Go 同类型运算对照，覆盖异号、不对称操作数、零和有符号溢出，基准固定一个操作数。 Linux AMD64 功能通过并已产出基准。
