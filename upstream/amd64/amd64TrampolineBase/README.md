# `amd64TrampolineBase`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 1 个实现，1 个关联原始直接测试或基准。构建标签修复后，1 个实现均在 shanghai 上通过功能测试并产出基准。见[正式复测结果](../../../reports/build-tags-20261222-1429/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `gomonkey` | [amd64TrampolineBase_amd64.s](original/amd64TrampolineBase_amd64.s) | 无 | 未标注 | 是 | [测试与基准](function_test.go) |

## `amd64TrampolineBase`

[第一轮切片、配置及关联测试](../../archive/amd64/amd64TrampolineBase/v_a32d0e7777f5e7c2/) · [来源元数据](../../archive/amd64/amd64TrampolineBase/v_a32d0e7777f5e7c2/meta.json)

原始签名 `func()(uintptr)`，归档平台 `linux`。后续建议为优先静态评估。

agiledragon/gomonkey

AMD64 符号 `amd64TrampolineBase`，3 条指令。上游文件 `trampoline_amd64.s`。

## 功能测试和性能基准

本次补充的实现适用于 linux。进入当前函数目录后，可分别执行以下两条命令。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

- `当前目录` [用例](function_test.go)，来源 [core_trampoline_amd64_test.go](../../../../go-asm-corpus-extracted/projects/agiledragon/gomonkey/src/core_trampoline_amd64_test.go)。提取上游函数元数据检查，以同汇编单元恢复原私有静态符号。仅查询地址，不涉及替换或跳转操作。
  [original](original/) 保留原文件名和指令。[入口汇编](entry_amd64.s) 声明构建条件并引入该文件，避免重复定义。
