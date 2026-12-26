# `RewindAndSetgid`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，0 个关联原始直接测试或基准。见[跨项目去重记录](../../../reports/cross-project-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_golang_go_and_2_more`](linux_golang_go_and_2_more/) | `issue9400` | [RewindAndSetgid_amd64.s](linux_golang_go_and_2_more/body/RewindAndSetgid_amd64.s) · [入口](linux_golang_go_and_2_more/RewindAndSetgid_amd64.s) | [RewindAndSetgid_arm64.s](linux_golang_go_and_2_more/RewindAndSetgid_arm64.s) | 未标注 | 否 | 仅源码 |

共用正文的版本保留各自汇编入口。头文件按入口目录查找。复制时保留整个函数目录及其相对路径。

## `linux_golang_go_and_2_more` · `RewindAndSetgid`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/RewindAndSetgid/v_f5c84ce832983302/) · [来源元数据](../../archive/amd64_arm64/RewindAndSetgid/v_f5c84ce832983302/meta.json)

原始签名 `func()()`，归档平台 `linux`。后续建议为复核平台构建条件。

bytedance/tango, cloudflare/go, golang/go

AMD64 符号 `RewindAndSetgid`，8 条指令。上游文件 `src/cmd/cgo/internal/test/issue9400/asm_amd64x.s`。

ARM64 符号 `RewindAndSetgid`，17 条指令。上游文件 `src/cmd/cgo/internal/test/issue9400/asm_arm64.s`。

原始平台条件见 `//go:build linux && gc`。

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 bytedance/tango, cloudflare/go, golang/go, mit-pdos/biscuit, seccome/Ehoney, zboya/golang_runtime_reading。
- ARM64 项目包括 bytedance/tango, cloudflare/go, golang/go, mit-pdos/biscuit, seccome/Ehoney, zboya/golang_runtime_reading。
