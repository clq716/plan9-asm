# `PtrStaticText`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，1 个关联原始直接测试或基准。去重前的两个来源在构建标签修复后均已在 shanghai 和 920B 上通过功能测试并产出基准。见[正式复测结果](../../../reports/build-tags-20261222-1429/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_tango`](linux_tango/) | `checktest` | [PtrStaticText_amd64.s](linux_tango/PtrStaticText_amd64.s) | [PtrStaticText_arm64.s](linux_tango/PtrStaticText_arm64.s) | 未标注 | 是 | [测试与基准](linux_tango/isolated/function_test.go) |

## `linux_tango` · `PtrStaticText`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/PtrStaticText/v_fb9544c69c403eff/) · [来源元数据](../../archive/amd64_arm64/PtrStaticText/v_fb9544c69c403eff/meta.json)

原始签名 `func()(unsafe.Pointer) unsafe=unsafe`，归档平台 `linux`。后续建议为优先静态评估。

bytedance/tango

AMD64 符号 `PtrStaticText`，3 条指令。上游文件 `src/crypto/internal/fips140/check/checktest/asm_amd64.s`。

ARM64 符号 `PtrStaticText`，3 条指令。上游文件 `src/crypto/internal/fips140/check/checktest/asm_arm64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- AMD64 与 ARM64，golang/go，原包 `checktest`，原实现 `v_cc3f9296c9b26e27`。

## 功能测试和性能基准

本次补充的实现适用于 linux。进入当前函数目录后，可分别执行以下两条命令。保留版本的独立入口位于 `linux_tango/isolated/`。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

[分版本入口](versions_test.go) 仅运行当前系统对应的已接入版本。每个版本在独立模块内计时。要单独运行一个版本，可进入下方测试文件所在目录。

- `linux_tango` [用例](linux_tango/isolated/function_test.go)，来源 [check_test.go](../../../../go-asm-corpus-extracted/projects/bytedance/tango/src/src/crypto/internal/fips140test/check_test.go)。保留同一汇编单元中的原私有文本符号，核对地址稳定性与文本入口。
