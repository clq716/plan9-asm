# `memclr`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 2 个实现，1 个关联原始直接测试或基准。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_clash_legacy`](linux_clash_legacy/) | `safecopy` | [memclr_amd64.s](linux_clash_legacy/memclr_amd64.s) | [memclr_arm64.s](linux_clash_legacy/memclr_arm64.s) | 未标注 | 否 | [测试与基准](linux_clash_legacy/function_test.go) |
| [`linux_gvisor`](linux_gvisor/) | `safecopy` | [memclr_amd64.s](linux_gvisor/memclr_amd64.s) | [memclr_arm64.s](linux_gvisor/memclr_arm64.s) | 未标注 | 是 | [测试与基准](linux_gvisor/function_test.go) |

## `linux_clash_legacy` · `memclr`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/memclr/v_47bde3a2c7d7fec1/) · [来源元数据](../../archive/amd64_arm64/memclr/v_47bde3a2c7d7fec1/meta.json)

原始签名 `func(uintptr,uintptr)(uintptr,int32)`，归档平台 `linux`。后续建议为优先静态评估。

ProjectClash/Clash-Legacy

AMD64 符号 `memclr`，94 条指令。上游文件 `third_party/gvisor/pkg/safecopy/memclr_amd64.s`。

ARM64 符号 `memclr`，31 条指令。上游文件 `third_party/gvisor/pkg/safecopy/memclr_arm64.s`。

## `linux_gvisor` · `memclr`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/memclr/v_8334da7f63935a50/) · [来源元数据](../../archive/amd64_arm64/memclr/v_8334da7f63935a50/meta.json)

原始签名 `func(uintptr,uintptr,bool)(uintptr,int32)`，归档平台 `linux`。后续建议为优先静态评估。

gvisor/gvisor

AMD64 符号 `memclr`，136 条指令。上游文件 `pkg/safecopy/memclr_amd64.s`。

ARM64 符号 `memclr`，59 条指令。上游文件 `pkg/safecopy/memclr_arm64.s`。

## 功能测试和性能基准

进入当前函数目录后可运行以下命令。各版本的平台和验证结果见本页及语料首页。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

[分版本入口](versions_test.go) 仅运行当前系统对应的已接入版本。每个版本在独立模块内计时。要单独运行一个版本，可进入下方测试文件所在目录。

- `linux_gvisor` [用例](linux_gvisor/function_test.go)，来源 [safecopy_test.go](../../../../go-asm-corpus-extracted/projects/gvisor/gvisor/src/pkg/safecopy/safecopy_test.go)。提取普通缓冲区清零用例，检查不同长度、非对齐位置和两侧数据。基准使用基础分支。

## 同名实现补充用例

[Linux 验证记录](../../../reports/linux-only-20261222/README.md) · [按实现查看结果](../../../reports/linux-only-20261222/index.html)

- [`linux_clash_legacy`](linux_clash_legacy/function_test.go)　适配双参数接口，使用 Go 自有缓冲区核对 29 个长度与 16 种偏移、前后哨兵和信号返回值，基准清零 4096 字节。 Linux 双架构 功能通过并已产出基准。
