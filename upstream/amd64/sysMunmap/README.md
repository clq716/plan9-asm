# `sysMunmap`

[第二轮首页](../../README.md) · [完整索引](../../index.csv) · [另一分类中的同名目录](../../amd64_arm64/sysMunmap/README.md)

分类 `amd64`，共 1 个实现，0 个关联原始直接测试或基准。见[跨项目去重记录](../../../reports/cross-project-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_biscuit`](linux_biscuit/) | `runtime` | [sysMunmap_amd64.s](linux_biscuit/sysMunmap_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

## `linux_biscuit` · `sysMunmap`

[第一轮切片、配置及关联测试](../../archive/amd64/sysMunmap/v_6ab226d876157bd3/) · [来源元数据](../../archive/amd64/sysMunmap/v_6ab226d876157bd3/meta.json)

原始签名 `func(unsafe.Pointer,uintptr)() unsafe=unsafe`，归档平台 `linux`。后续建议为按依赖环境单列。

mit-pdos/biscuit

AMD64 符号 `sysMunmap`，12 条指令。上游文件 `src/runtime/sys_linux_amd64.s`。

amd64 正文直接引用 runtime·hackmode

AMD64 SYSCALL，依赖内核系统调用 ABI

原始平台条件见 `sys_linux_amd64.s；// +build linux,amd64`。
