# `getg`

[第二轮首页](../../README.md) · [完整索引](../../index.csv) · [另一分类中的同名目录](../../amd64/getg/README.md)

分类 `amd64_arm64`，共 2 个实现，0 个关联原始直接测试或基准。见[跨项目去重记录](../../../reports/cross-project-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_defenseclaw_hookpaths`](linux_defenseclaw_hookpaths/) | `hookpaths` | [getg_amd64.s](linux_defenseclaw_hookpaths/body/getg_amd64.s) · [入口](linux_defenseclaw_hookpaths/getg_amd64.s) | [getg_arm64.s](linux_defenseclaw_hookpaths/getg_arm64.s) | 未标注 | 否 | 仅源码 |
| [`linux_glojure_goid`](linux_glojure_goid/) | `goid` | [getg_amd64.s](linux_defenseclaw_hookpaths/body/getg_amd64.s) · [入口](linux_glojure_goid/getg_amd64.s) | [getg_arm64.s](linux_glojure_goid/getg_arm64.s) | 未标注 | 否 | 仅源码 |

共用正文的版本保留各自汇编入口。头文件按入口目录查找。复制时保留整个函数目录及其相对路径。

## `linux_glojure_goid` · `getg`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/getg/v_4fb707b2286d192a/) · [来源元数据](../../archive/amd64_arm64/getg/v_4fb707b2286d192a/meta.json)

原始签名 `func()(uintptr)`，归档平台 `linux`。后续建议为按依赖环境单列。

glojurelang/glojure

AMD64 符号 `getg`，4 条指令。上游文件 `internal/goid/goid_amd64.s`。

ARM64 符号 `getg`，3 条指令。上游文件 `internal/goid/goid_arm64.s`。

amd64 从 TLS 或 g 寄存器读取 goroutine 状态，get_tls(CX) | arm64 从 TLS 或 g 寄存器读取 goroutine 状态，MOVD g, R8

## `linux_defenseclaw_hookpaths` · `getg`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/getg/v_74469501424a8112/) · [来源元数据](../../archive/amd64_arm64/getg/v_74469501424a8112/meta.json)

原始签名 `func()(uintptr)`，归档平台 `linux`。后续建议为按依赖环境单列。

cisco-ai-defense/defenseclaw

AMD64 符号 `getg`，4 条指令。上游文件 `internal/hookpaths/goroutine_key_amd64.s`。

ARM64 符号 `getg`，3 条指令。上游文件 `internal/hookpaths/goroutine_key_arm64.s`。

amd64 从 TLS 或 g 寄存器读取 goroutine 状态，MOVQ TLS, CX | arm64 从 TLS 或 g 寄存器读取 goroutine 状态，MOVD g, R0

原始平台条件见 `//go:build (linux || darwin) && (amd64 || arm64)；//go:build linux || darwin`。
