# `RaceUncheckedAtomicCompareAndSwapUintptr`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，1 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_gvisor_and_clash_legacy`](linux_gvisor_and_clash_legacy/) | `sync` | [RaceUncheckedAtomicCompareAndSwapUintptr_amd64.s](linux_gvisor_and_clash_legacy/body/RaceUncheckedAtomicCompareAndSwapUintptr_amd64.s) · [入口](linux_gvisor_and_clash_legacy/RaceUncheckedAtomicCompareAndSwapUintptr_amd64.s) | [RaceUncheckedAtomicCompareAndSwapUintptr_arm64.s](linux_gvisor_and_clash_legacy/RaceUncheckedAtomicCompareAndSwapUintptr_arm64.s) | 未标注 | 是 | 函数组 |

表中正文可由多个版本共用。“入口”链接指向保留本版本构建条件的汇编文件。头文件按各自入口所在目录查找。

## `linux_gvisor_and_clash_legacy` · `RaceUncheckedAtomicCompareAndSwapUintptr`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/RaceUncheckedAtomicCompareAndSwapUintptr/v_a3b06ef88e9b73c6/) · [来源元数据](../../archive/amd64_arm64/RaceUncheckedAtomicCompareAndSwapUintptr/v_a3b06ef88e9b73c6/meta.json)

原始签名 `func(*uintptr,uintptr,uintptr)(bool)`，归档平台 `linux`。后续建议为优先静态评估。

ProjectClash/Clash-Legacy, gvisor/gvisor

AMD64 符号 `RaceUncheckedAtomicCompareAndSwapUintptr`，8 条指令。上游文件 `pkg/sync/race_amd64.s`、`third_party/gvisor/pkg/sync/race_amd64.s`。

ARM64 符号 `RaceUncheckedAtomicCompareAndSwapUintptr`，11 条指令。上游文件 `pkg/sync/race_arm64.s`、`third_party/gvisor/pkg/sync/race_arm64.s`。

## 功能测试和性能基准

在当前目录运行，单独测试某个版本时可进入表中用例文件所在的目录。本组需要启用竞态检测，未加对应参数时会跳过。

~~~bash
go test -race -v
go test -race -run '^$' -bench=. -benchmem
~~~
