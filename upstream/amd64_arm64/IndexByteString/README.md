# `IndexByteString`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，0 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_cloudflare_go`](linux_cloudflare_go/) | `bytealg` | [IndexByteString_amd64.s](linux_cloudflare_go/IndexByteString_amd64.s) | [IndexByteString_arm64.s](linux_cloudflare_go/IndexByteString_arm64.s) | 未标注 | 否 | 仅源码 |

## `linux_cloudflare_go` · `IndexByteString`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/IndexByteString/v_e75290223339f47b/) · [来源元数据](../../archive/amd64_arm64/IndexByteString/v_e75290223339f47b/meta.json)

原始签名 `func(string,byte)(int)`，归档平台 `linux`。后续建议为优先静态评估。

cloudflare/go

AMD64 符号 `IndexByteString`，5 条指令。上游文件 `src/internal/bytealg/indexbyte_amd64.s`。

ARM64 符号 `IndexByteString`，5 条指令。上游文件 `src/internal/bytealg/indexbyte_arm64.s`。

原始平台条件见 `//go:build !plan9；//go:build 386 || (amd64 && !plan9) || s390x || arm || arm64 || loong64 || ppc64 || ppc64le || mips || mipsle || mips64 || mips64le || riscv64 || wasm`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- AMD64 与 ARM64，mit-pdos/biscuit，原包 `bytealg`，原实现 `v_132949fc7c2d5079`。
- AMD64 与 ARM64，seccome/Ehoney，原包 `bytealg`，原实现 `v_359bcfd2aa6e5327`。
