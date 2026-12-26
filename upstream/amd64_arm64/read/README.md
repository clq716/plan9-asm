# `read`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 2 个实现，1 个关联原始直接测试或基准。见[跨项目去重记录](../../../reports/cross-project-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_biscuit`](linux_biscuit/) | `runtime` | [read_amd64.s](linux_biscuit/read_amd64.s) | [read_arm64.s](linux_biscuit/read_arm64.s) | 未标注 | 否 | [测试与基准](linux_biscuit/isolated/function_test.go) |
| [`linux_tango_and_cloudflare_go`](linux_tango_and_cloudflare_go/) | `runtime` | [read_amd64.s](linux_tango_and_cloudflare_go/read_amd64.s) | [read_arm64.s](linux_tango_and_cloudflare_go/read_arm64.s) | 未标注 | 是 | [测试与基准](linux_tango_and_cloudflare_go/isolated/function_test.go) |
## `linux_biscuit` · `read`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/read/v_051396ad71fad6ab/) · [来源元数据](../../archive/amd64_arm64/read/v_051396ad71fad6ab/meta.json)

原始签名 `func(int32,unsafe.Pointer,int32)(int32) unsafe=unsafe`，归档平台 `linux`。后续建议为按依赖环境单列。

mit-pdos/biscuit

AMD64 符号 `read`，10 条指令。上游文件 `src/runtime/sys_linux_amd64.s`。

ARM64 符号 `read`，10 条指令。上游文件 `src/runtime/sys_linux_arm64.s`。

原包为 runtime，正文未确认直接运行时状态或辅助符号依赖

AMD64 SYSCALL、ARM64 SVC，依赖内核系统调用 ABI

原始平台条件见 `sys_linux_amd64.s；sys_linux_arm64.s；// +build !nacl；// +build !plan9；// +build !solaris；// +build !windows`。

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 mit-pdos/biscuit, zboya/golang_runtime_reading。
- ARM64 项目包括 mit-pdos/biscuit, zboya/golang_runtime_reading。

## `linux_tango_and_cloudflare_go` · `read`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/read/v_0cf39fcc4a5cb9be/) · [来源元数据](../../archive/amd64_arm64/read/v_0cf39fcc4a5cb9be/meta.json)

原始签名 `func(int32,unsafe.Pointer,int32)(int32) unsafe=unsafe`，归档平台 `linux`。后续建议为按依赖环境单列。

bytedance/tango, cloudflare/go

AMD64 符号 `read`，7 条指令。上游文件 `src/runtime/sys_linux_amd64.s`。

ARM64 符号 `read`，7 条指令。上游文件 `src/runtime/sys_linux_arm64.s`。

原包为 runtime，正文未确认直接运行时状态或辅助符号依赖

AMD64 SYSCALL、ARM64 SVC，依赖内核系统调用 ABI

原始平台条件见 `sys_linux_amd64.s；sys_linux_arm64.s；//go:build !aix && !darwin && !js && !openbsd && !plan9 && !solaris && !wasip1 && !windows`。

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 bytedance/tango, cloudflare/go, golang/go, seccome/Ehoney。
- ARM64 项目包括 bytedance/tango, cloudflare/go, golang/go, seccome/Ehoney。

## 功能测试和性能基准

进入当前函数目录后可运行以下命令。各版本的平台和验证结果见本页及语料首页。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

[分版本入口](versions_test.go) 仅运行当前系统对应的已接入版本。每个版本在独立模块内计时。要单独运行一个版本，可进入下方测试文件所在目录。

- `linux_tango_and_cloudflare_go` [用例](linux_tango_and_cloudflare_go/isolated/function_test.go)，来源 [nbpipe_test.go](../../../../go-asm-corpus-extracted/projects/bytedance/tango/src/src/runtime/nbpipe_test.go)。提取 TestNonblockingPipe 的单字节读回断言。基准从 /dev/zero 读取，避免把写入与等待计入读性能。 通过本包符号加载原汇编，避免与宿主 Runtime 重名。

## 同名实现补充用例

[Linux 验证记录](../../../reports/linux-only-20261222/README.md) · [按实现查看结果](../../../reports/linux-only-20261222/index.html)

- [`linux_biscuit`](linux_biscuit/isolated/function_test.go)　使用隔离模块将 runtime·read 绑定到本地汇编。管道验证零长度、短读、EOF 和两侧哨兵，基准从 /dev/zero 读 1 字节。 Linux 双架构 功能通过并已产出基准。
