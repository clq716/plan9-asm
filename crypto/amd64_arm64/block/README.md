# `block`

[第二轮首页](../../README.md) · [完整索引](../../index.csv) · [另一分类中的同名目录](../../amd64/block/README.md)

分类 `amd64_arm64`，共 2 个实现，2 个关联原始直接测试或基准。见[跨项目去重记录](../../../reports/cross-project-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_cloudflare_go_md5`](linux_cloudflare_go_md5/) | `md5` | [block_amd64.s](linux_cloudflare_go_md5/block_amd64.s) | [block_arm64.s](linux_ehoney_md5/block_arm64.s) · [入口](linux_cloudflare_go_md5/block_arm64.s) | 未标注 | 是 | [测试与基准](linux_cloudflare_go_md5/function_test.go) |
| [`linux_ehoney_md5`](linux_ehoney_md5/) | `md5` | [block_amd64.s](linux_ehoney_md5/block_amd64.s) | [block_arm64.s](linux_ehoney_md5/block_arm64.s) | 未标注 | 是 | [测试与基准](linux_ehoney_md5/function_test.go) |

共用正文的版本保留各自汇编入口。头文件按入口目录查找。复制时保留整个函数目录及其相对路径。

## `linux_ehoney_md5` · `block`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/block/v_6b3e68dce74cdd6a/) · [来源元数据](../../archive/amd64_arm64/block/v_6b3e68dce74cdd6a/meta.json)

原始签名 `func(*digest,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

seccome/Ehoney

AMD64 符号 `block`，630 条指令。上游文件 `tool/go/src/crypto/md5/md5block_amd64.s`。

ARM64 符号 `block`，655 条指令。上游文件 `tool/go/src/crypto/md5/md5block_arm64.s`。

## `linux_cloudflare_go_md5` · `block`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/block/v_cdf31caab7c222fa/) · [来源元数据](../../archive/amd64_arm64/block/v_cdf31caab7c222fa/meta.json)

原始签名 `func(*digest,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

cloudflare/go

AMD64 符号 `block`，677 条指令。上游文件 `src/crypto/md5/md5block_amd64.s`。

ARM64 符号 `block`，655 条指令。上游文件 `src/crypto/md5/md5block_arm64.s`。

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 bytedance/tango, cloudflare/go, zuoyebang/bitalostored。
- ARM64 项目包括 bytedance/tango, cloudflare/go, zuoyebang/bitalostored。

## 功能测试和性能基准

本次补充的实现适用于 linux。进入当前函数目录后，可分别执行以下两条命令。验证范围见语料首页。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

[分版本入口](versions_test.go) 仅运行当前系统对应的已接入版本。每个版本在独立模块内计时。要单独运行一个版本，可进入下方测试文件所在目录。

- `linux_cloudflare_go_md5` [用例](linux_cloudflare_go_md5/function_test.go)，来源 [md5_test.go](../../../../go-asm-corpus-extracted/projects/cloudflare/go/src/src/crypto/md5/md5_test.go)。移植 TestBlockGeneric 和原同包纯 Go 对照，保留 20 块输入并补充 1、2、3 块，基准仅调用汇编。

- `linux_ehoney_md5` [用例](linux_ehoney_md5/function_test.go)，来源 [md5_test.go](../../../../go-asm-corpus-extracted/projects/seccome/Ehoney/src/tool/go/src/crypto/md5/md5_test.go)。移植 TestBlockGeneric 和原同包纯 Go 对照，保留 20 块输入并补充 1、2、3 块，基准仅调用汇编。
