# `FloatingPointWorks`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，1 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `testutil` | [FloatingPointWorks_amd64.s](FloatingPointWorks_amd64.s) | [FloatingPointWorks_arm64.s](FloatingPointWorks_arm64.s) | 未标注 | 是 | [测试与基准](function_test.go) |

## `FloatingPointWorks`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/FloatingPointWorks/v_1ee445757b250e9a/) · [来源元数据](../../archive/amd64_arm64/FloatingPointWorks/v_1ee445757b250e9a/meta.json)

原始签名 `func()(bool)`，归档平台 `linux`。后续建议为按依赖环境单列。

gvisor/gvisor

AMD64 符号 `FloatingPointWorks`，9 条指令。上游文件 `pkg/sentry/platform/kvm/testutil/testutil_amd64.s`。

ARM64 符号 `FloatingPointWorks`，12 条指令。上游文件 `pkg/sentry/platform/kvm/testutil/testutil_arm64.s`。

AMD64 SYSCALL、ARM64 SVC，依赖内核系统调用 ABI

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，gvisor/gvisor，原包 `testutil`，原实现 `v_7a1cca467356e3c9`。

## 功能测试和性能基准

本次补充的实现适用于 linux。进入当前函数目录后，可分别执行以下两条命令。验证范围见语料首页。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

- `当前目录` [用例](function_test.go)，来源 [kvm_test.go](../../../../go-asm-corpus-extracted/projects/gvisor/gvisor/src/pkg/sentry/platform/kvm/kvm_test.go)。提取浮点寄存器在系统调用前后保持一致的布尔断言。
