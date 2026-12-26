# `AddrOfTwiddleRegsFault`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，1 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `testutil` | [AddrOfTwiddleRegsFault_amd64.s](AddrOfTwiddleRegsFault_amd64.s) | [AddrOfTwiddleRegsFault_arm64.s](AddrOfTwiddleRegsFault_arm64.s) | 未标注 | 是 | [测试与基准](function_test.go) |

## `AddrOfTwiddleRegsFault`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/AddrOfTwiddleRegsFault/v_68417fb7767fb695/) · [来源元数据](../../archive/amd64_arm64/AddrOfTwiddleRegsFault/v_68417fb7767fb695/meta.json)

原始签名 `func()(uintptr)`，归档平台 `linux`。后续建议为优先静态评估。

gvisor/gvisor

AMD64 符号 `AddrOfTwiddleRegsFault`，3 条指令。上游文件 `pkg/sentry/platform/kvm/testutil/testutil_amd64.s`。

ARM64 符号 `AddrOfTwiddleRegsFault`，3 条指令。上游文件 `pkg/sentry/platform/kvm/testutil/testutil_arm64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，gvisor/gvisor，原包 `testutil`，原实现 `v_6a55a45e81123545`。

## 功能测试和性能基准

本次补充的实现适用于 linux。进入当前函数目录后，可分别执行以下两条命令。验证范围见语料首页。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

- `当前目录` [用例](function_test.go)，来源 [kvm_test.go](../../../../go-asm-corpus-extracted/projects/gvisor/gvisor/src/pkg/sentry/platform/kvm/kvm_test.go)。沿用上游取址入口及原始被引用符号。仅核对返回的函数地址和符号名，不执行目标或启动虚拟机。
