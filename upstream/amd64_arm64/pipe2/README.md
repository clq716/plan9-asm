# `pipe2`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，1 个关联原始直接测试或基准。见[跨项目去重记录](../../../reports/cross-project-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_golang_go`](linux_golang_go/) | `runtime` | [pipe2_amd64.s](linux_golang_go/pipe2_amd64.s) | [pipe2_arm64.s](linux_golang_go/pipe2_arm64.s) | 未标注 | 是 | [测试与基准](linux_golang_go/isolated/function_test.go) |

## `linux_golang_go` · `pipe2`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/pipe2/v_f3678897f171e848/) · [来源元数据](../../archive/amd64_arm64/pipe2/v_f3678897f171e848/meta.json)

原始签名 `func(int32)(int32,int32,int32)`，归档平台 `linux`。后续建议为按依赖环境单列。

golang/go

AMD64 符号 `pipe2`，6 条指令。上游文件 `src/runtime/sys_linux_amd64.s`。

ARM64 符号 `pipe2`，6 条指令。上游文件 `src/runtime/sys_linux_arm64.s`。

原包为 runtime，正文未确认直接运行时状态或辅助符号依赖

AMD64 SYSCALL、ARM64 SVC，依赖内核系统调用 ABI

原始平台条件见 `os_linux.go；sys_linux_amd64.s；sys_linux_arm64.s`。

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 golang/go, seccome/Ehoney。
- ARM64 项目包括 golang/go, seccome/Ehoney。

## 功能测试和性能基准

本次补充的实现适用于 linux。进入当前函数目录后，可分别执行以下两条命令。相关历史实测结果见语料首页。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

[分版本入口](versions_test.go) 仅运行当前系统对应的已接入版本。每个版本在独立模块内计时。要单独运行一个版本，可进入下方测试文件所在目录。

- `linux_golang_go` [用例](linux_golang_go/isolated/function_test.go)，来源 [export_pipe2_test.go](../../../../go-asm-corpus-extracted/projects/golang/go/src/src/runtime/export_pipe2_test.go)。提取 export_pipe2_test.go 调用和 nbpipe_test.go 的单字节往返断言。基准含关闭两端文件描述符的时间。 通过本包符号加载原汇编，避免与宿主 Runtime 重名。
