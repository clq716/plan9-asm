# `epollctl`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，1 个关联原始直接测试或基准。见[跨项目去重记录](../../../reports/cross-project-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_ehoney`](linux_ehoney/) | `runtime` | [epollctl_amd64.s](linux_ehoney/epollctl_amd64.s) | [epollctl_arm64.s](linux_ehoney/epollctl_arm64.s) | 未标注 | 是 | [测试与基准](linux_ehoney/isolated/function_test.go) |

## `linux_ehoney` · `epollctl`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/epollctl/v_667d5c8f65a4061f/) · [来源元数据](../../archive/amd64_arm64/epollctl/v_667d5c8f65a4061f/meta.json)

原始签名 `func(int32,int32,int32,*epollevent)(int32)`，归档平台 `linux`。后续建议为按依赖环境单列。

seccome/Ehoney

AMD64 符号 `epollctl`，8 条指令。上游文件 `tool/go/src/runtime/sys_linux_amd64.s`。

ARM64 符号 `epollctl`，8 条指令。上游文件 `tool/go/src/runtime/sys_linux_arm64.s`。

原包为 runtime，正文未确认直接运行时状态或辅助符号依赖

AMD64 SYSCALL、ARM64 SVC，依赖内核系统调用 ABI

原始平台条件见 `sys_linux_amd64.s；sys_linux_arm64.s；// +build linux`。

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 mit-pdos/biscuit, seccome/Ehoney, zboya/golang_runtime_reading。
- ARM64 项目包括 mit-pdos/biscuit, seccome/Ehoney, zboya/golang_runtime_reading。

## 功能测试和性能基准

本次补充的实现适用于 linux。进入当前函数目录后，可分别执行以下两条命令。验证范围见语料首页。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

[分版本入口](versions_test.go) 仅运行当前系统对应的已接入版本。每个版本在独立模块内计时。要单独运行一个版本，可进入下方测试文件所在目录。

- `linux_ehoney` [用例](linux_ehoney/isolated/function_test.go)，来源 [runtime_linux_test.go](../../../../go-asm-corpus-extracted/projects/seccome/Ehoney/src/tool/go/src/runtime/runtime_linux_test.go)。提取 TestEpollctlErrorSign 的负 EBADF 校验。 通过本包符号加载原汇编，避免与宿主 Runtime 重名。
