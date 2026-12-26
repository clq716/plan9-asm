# `compareAndSwapUint32`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 2 个实现，0 个关联原始直接测试或基准。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_gvisor_and_2_more_atomicbitops`](linux_gvisor_and_2_more_atomicbitops/) | `atomicbitops` | [compareAndSwapUint32_amd64.s](linux_gvisor_and_2_more_atomicbitops/compareAndSwapUint32_amd64.s) | [compareAndSwapUint32_arm64.s](linux_gvisor_and_2_more_atomicbitops/compareAndSwapUint32_arm64.s) | 未标注 | 否 | 函数组 |
| [`linux_gvisor_and_clash_legacy_safecopy`](linux_gvisor_and_clash_legacy_safecopy/) | `safecopy` | [compareAndSwapUint32_amd64.s](linux_gvisor_and_clash_legacy_safecopy/compareAndSwapUint32_amd64.s) | [compareAndSwapUint32_arm64.s](linux_gvisor_and_clash_legacy_safecopy/compareAndSwapUint32_arm64.s) | 未标注 | 否 | [测试与基准](linux_gvisor_and_clash_legacy_safecopy/function_test.go) |

## `linux_gvisor_and_2_more_atomicbitops` · `compareAndSwapUint32`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/compareAndSwapUint32/v_7be7334b96d15977/) · [来源元数据](../../archive/amd64_arm64/compareAndSwapUint32/v_7be7334b96d15977/meta.json)

原始签名 `func(*uint32,uint32,uint32)(uint32)`，归档平台 `linux`。后续建议为优先静态评估。

ProjectClash/Clash-Legacy, gvisor/gvisor, yaklang/yaklang

AMD64 符号 `compareAndSwapUint32`，7 条指令。上游文件 `common/lowtun/netstack/gvisor/pkg/atomicbitops/atomicbitops_amd64.s`、`pkg/atomicbitops/atomicbitops_amd64.s`、`third_party/gvisor/pkg/atomicbitops/atomicbitops_amd64.s`。

ARM64 符号 `compareAndSwapUint32`，15 条指令。上游文件 `common/lowtun/netstack/gvisor/pkg/atomicbitops/atomicbitops_arm64.s`、`pkg/atomicbitops/atomicbitops_arm64.s`、`third_party/gvisor/pkg/atomicbitops/atomicbitops_arm64.s`。

## `linux_gvisor_and_clash_legacy_safecopy` · `compareAndSwapUint32`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/compareAndSwapUint32/v_8e0953e22ee5f04f/) · [来源元数据](../../archive/amd64_arm64/compareAndSwapUint32/v_8e0953e22ee5f04f/meta.json)

原始签名 `func(unsafe.Pointer,uint32,uint32)(uint32,int32) unsafe=unsafe`，归档平台 `linux`。后续建议为优先静态评估。

ProjectClash/Clash-Legacy, gvisor/gvisor

AMD64 符号 `compareAndSwapUint32`，8 条指令。上游文件 `pkg/safecopy/atomic_amd64.s`、`third_party/gvisor/pkg/safecopy/atomic_amd64.s`。

ARM64 符号 `compareAndSwapUint32`，11 条指令。上游文件 `pkg/safecopy/atomic_arm64.s`、`third_party/gvisor/pkg/safecopy/atomic_arm64.s`。

## 功能测试和性能基准

在当前目录运行，单独测试某个版本时可进入表中用例文件所在的目录。

~~~bash
go test -v
go test -run '^$' -bench=. -benchmem
~~~

## 同名实现补充用例

[Linux 验证记录](../../../reports/linux-only-20261222/README.md) · [按实现查看结果](../../../reports/linux-only-20261222/index.html)

- [`linux_gvisor_and_clash_legacy_safecopy`](linux_gvisor_and_clash_legacy_safecopy/function_test.go)　使用对齐的 Go 变量，检查比较成功与失败、零值和高位边界、原值及信号返回值。基准连续执行成功交换。 Linux 双架构 功能通过并已产出基准。
