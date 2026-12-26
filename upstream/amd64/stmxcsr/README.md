# `stmxcsr`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，1 个关联原始直接测试或基准。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_gvisor_ring0`](linux_gvisor_ring0/) | `ring0` | [stmxcsr_amd64.s](linux_gvisor_ring0/stmxcsr_amd64.s) | 无 | 未标注 | 否 | [测试与基准](linux_gvisor_ring0/function_test.go) |
| [`linux_gvisor_kvm`](linux_gvisor_kvm/) | `kvm` | [stmxcsr_amd64.s](linux_gvisor_kvm/stmxcsr_amd64.s) | 无 | 未标注 | 是 | [测试与基准](linux_gvisor_kvm/function_test.go) |

## `linux_gvisor_ring0` · `stmxcsr`

[第一轮切片、配置及关联测试](../../archive/amd64/stmxcsr/v_4806c4137bec9863/) · [来源元数据](../../archive/amd64/stmxcsr/v_4806c4137bec9863/meta.json)

原始签名 `func(*uint32)()`，归档平台 `linux`。后续建议为优先静态评估。

gvisor/gvisor

AMD64 符号 `stmxcsr`，3 条指令。上游文件 `pkg/ring0/lib_amd64.s`。

## `linux_gvisor_kvm` · `stmxcsr`

[第一轮切片、配置及关联测试](../../archive/amd64/stmxcsr/v_f2d2518d87352708/) · [来源元数据](../../archive/amd64/stmxcsr/v_f2d2518d87352708/meta.json)

原始签名 `func(*uint32)()`，归档平台 `linux`。后续建议为优先静态评估。

gvisor/gvisor

AMD64 符号 `stmxcsr`，3 条指令。上游文件 `pkg/sentry/platform/kvm/kvm_amd64_test.s`。

## 功能测试和性能基准

进入当前函数目录后可运行以下命令。各版本的平台和验证结果见本页及语料首页。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

[分版本入口](versions_test.go) 仅运行当前系统对应的已接入版本。每个版本在独立模块内计时。要单独运行一个版本，可进入下方测试文件所在目录。

- `linux_gvisor_kvm` [用例](linux_gvisor_kvm/function_test.go)，来源 [kvm_amd64_test.go](../../../../go-asm-corpus-extracted/projects/gvisor/gvisor/src/pkg/sentry/platform/kvm/kvm_amd64_test.go)。读取并核对用户态 MXCSR 保留位，未引入原测试的虚拟机依赖。

## 同名实现补充用例

[Linux 验证记录](../../../reports/linux-only-20261222/README.md) · [按实现查看结果](../../../reports/linux-only-20261222/index.html)

- [`linux_gvisor_ring0`](linux_gvisor_ring0/function_test.go)　复用 KVM 同指令用例，先填充全 1 哨兵，检查 MXCSR 写回值的高位保留区。 Linux AMD64 功能通过并已产出基准。
