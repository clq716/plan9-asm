# `memclrNoHeapPointers`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，1 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `runtime` | [memclrNoHeapPointers_amd64.s](original/memclrNoHeapPointers_amd64.s) | [memclrNoHeapPointers_arm64.s](original/memclrNoHeapPointers_arm64.s) | 未标注 | 是 | [测试与基准](function_test.go) |

## `memclrNoHeapPointers`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/memclrNoHeapPointers/v_25bf12625a598480/) · [来源元数据](../../archive/amd64_arm64/memclrNoHeapPointers/v_25bf12625a598480/meta.json)

原始签名 `func(unsafe.Pointer,uintptr)() unsafe=unsafe`，归档平台 `linux`。后续建议为按依赖环境单列。

zboya/golang_runtime_reading

AMD64 符号 `memclrNoHeapPointers`，133 条指令。上游文件 `src/runtime/memclr_amd64.s`。

ARM64 符号 `memclrNoHeapPointers`，30 条指令。上游文件 `src/runtime/memclr_arm64.s`。

amd64 正文直接引用 runtime·support_avx2

原始平台条件见 `// +build !plan9`。

## 功能测试和性能基准

本次补充的实现适用于 linux。进入当前函数目录后，可分别执行以下两条命令。仅完成静态整理，未编译或运行。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

- `当前目录` [用例](function_test.go)，来源 [export_test.go](../../../../go-asm-corpus-extracted/projects/zboya/golang_runtime_reading/src/src/runtime/export_test.go)。提取普通缓冲区清零用例，检查不同长度、非对齐位置和两侧数据。基准使用基础分支。 通过本包符号加载原汇编，避免与宿主 Runtime 重名。
  原汇编原名和内容保留在 [original](original/)，同目录的 entry 汇编通过 include 引入，避免重复定义。
