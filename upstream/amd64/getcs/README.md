# `getcs`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 1 个实现，1 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `kvm` | [getcs_amd64.s](getcs_amd64.s) | 无 | 未标注 | 是 | [测试与基准](function_test.go) |

## `getcs`

[第一轮切片、配置及关联测试](../../archive/amd64/getcs/v_04d11fcfbb44e28b/) · [来源元数据](../../archive/amd64/getcs/v_04d11fcfbb44e28b/meta.json)

原始签名 `func()(uint16)`，归档平台 `linux`。后续建议为优先静态评估。

gvisor/gvisor

AMD64 符号 `getcs`，3 条指令。上游文件 `pkg/sentry/platform/kvm/bluepill_amd64.s`。

## 功能测试和性能基准

本次补充的实现适用于 linux。进入当前函数目录后，可分别执行以下两条命令。仅完成静态整理，未编译或运行。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

- `当前目录` [用例](function_test.go)，来源 [kvm_amd64_test.go](../../../../go-asm-corpus-extracted/projects/gvisor/gvisor/src/pkg/sentry/platform/kvm/kvm_amd64_test.go)。提取用户态代码段寄存器读操作，验证重复读取与用户态特权级。
