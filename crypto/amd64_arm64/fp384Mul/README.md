# `fp384Mul`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，1 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_circl_and_cloudflare_go`](linux_circl_and_cloudflare_go/) | `p384` | [fp384Mul_amd64.s](linux_circl_and_cloudflare_go/fp384Mul_amd64.s) | [fp384Mul_arm64.s](linux_circl_and_cloudflare_go/fp384Mul_arm64.s) | 未标注 | 是 | [测试与基准](linux_circl_and_cloudflare_go/function_test.go) |

## `linux_circl_and_cloudflare_go` · `fp384Mul`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/fp384Mul/v_e678b5b403138b15/) · [来源元数据](../../archive/amd64_arm64/fp384Mul/v_e678b5b403138b15/meta.json)

原始签名 `func(*fp384,*fp384,*fp384)()`，归档平台 `linux`。后续建议为优先静态评估。

cloudflare/circl, cloudflare/go

AMD64 符号 `fp384Mul`，1011 条指令。上游文件 `ecc/p384/arith_amd64.s`、`src/vendor/github.com/cloudflare/circl/ecc/p384/arith_amd64.s`。

ARM64 符号 `fp384Mul`，534 条指令。上游文件 `ecc/p384/arith_arm64.s`、`src/vendor/github.com/cloudflare/circl/ecc/p384/arith_arm64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- AMD64 与 ARM64，qtgolang/SunnyNet，原包 `p384`，原实现 `v_9c10785cb49b9a49`。

## 功能测试和性能基准

本次补充的实现适用于 linux。进入当前函数目录后，可分别执行以下两条命令。验证范围见语料首页。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

[分版本入口](versions_test.go) 仅运行当前系统对应的已接入版本。每个版本在独立模块内计时。要单独运行一个版本，可进入下方测试文件所在目录。

- `linux_circl_and_cloudflare_go` [用例](linux_circl_and_cloudflare_go/function_test.go)，来源 [arith_test.go](../../../../go-asm-corpus-extracted/projects/cloudflare/circl/src/ecc/p384/arith_test.go)。移植 TestFp 的标准库大整数对照，独立计时原汇编。
