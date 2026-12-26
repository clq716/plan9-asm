# `FilterNilAVX512`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_golang_go`](linux_golang_go/) | `scan` | [FilterNilAVX512_amd64.s](linux_golang_go/FilterNilAVX512_amd64.s) | 无 | 未标注 | 否 | 仅源码 |
| [`linux_tango`](linux_tango/) | `scan` | [FilterNilAVX512_amd64.s](linux_tango/FilterNilAVX512_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

## `linux_golang_go` · `FilterNilAVX512`

[第一轮切片、配置及关联测试](../../archive/amd64/FilterNilAVX512/v_40020b470a7b76e6/) · [来源元数据](../../archive/amd64/FilterNilAVX512/v_40020b470a7b76e6/meta.json)

原始签名 `func(*uintptr,int32)(int32)`，归档平台 `linux`。后续建议为优先静态评估。

golang/go

AMD64 符号 `FilterNilAVX512`，39 条指令。上游文件 `src/internal/runtime/gc/scan/filter_amd64.s`。

## `linux_tango` · `FilterNilAVX512`

[第一轮切片、配置及关联测试](../../archive/amd64/FilterNilAVX512/v_4ce7056488523603/) · [来源元数据](../../archive/amd64/FilterNilAVX512/v_4ce7056488523603/meta.json)

原始签名 `func(*uintptr,int32)(int32)`，归档平台 `linux`。后续建议为优先静态评估。

bytedance/tango

AMD64 符号 `FilterNilAVX512`，38 条指令。上游文件 `src/internal/runtime/gc/scan/filter_amd64.s`。
