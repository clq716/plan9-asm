# `p256OrdMul`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 4 个实现，1 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_ehoney_elliptic`](linux_ehoney_elliptic/) | `elliptic` | [p256OrdMul_amd64.s](linux_ehoney_elliptic/p256OrdMul_amd64.s) | [p256OrdMul_arm64.s](linux_ehoney_elliptic/p256OrdMul_arm64.s) | 未标注 | 否 | [测试与基准](linux_ehoney_elliptic/function_test.go) |
| [`linux_gmsm_sm2ec`](linux_gmsm_sm2ec/) | `sm2ec` | [p256OrdMul_amd64.s](linux_gmsm_sm2ec/p256OrdMul_amd64.s) | [p256OrdMul_arm64.s](linux_gmsm_sm2ec/p256OrdMul_arm64.s) | 未标注 | 是 | [测试与基准](linux_gmsm_sm2ec/function_test.go) |
| [`linux_cloudflare_go_nistec`](linux_cloudflare_go_nistec/) | `nistec` | [p256OrdMul_amd64.s](linux_cloudflare_go_nistec/p256OrdMul_amd64.s) | [p256OrdMul_arm64.s](linux_cloudflare_go_nistec/p256OrdMul_arm64.s) | 未标注 | 否 | [测试与基准](linux_cloudflare_go_nistec/function_test.go) |
| [`linux_tango_nistec`](linux_tango_nistec/) | `nistec` | [p256OrdMul_amd64.s](linux_tango_nistec/p256OrdMul_amd64.s) | [p256OrdMul_arm64.s](linux_cloudflare_go_nistec/p256OrdMul_arm64.s) · [入口](linux_tango_nistec/p256OrdMul_arm64.s) | 未标注 | 否 | [测试与基准](linux_tango_nistec/function_test.go) |

表中正文可由多个版本共用。“入口”链接指向保留本版本构建条件的汇编文件。头文件按各自入口所在目录查找。

## `linux_ehoney_elliptic` · `p256OrdMul`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/p256OrdMul/v_3eee4adc108256b6/) · [来源元数据](../../archive/amd64_arm64/p256OrdMul/v_3eee4adc108256b6/meta.json)

原始签名 `func([]uint64,[]uint64,[]uint64)()`，归档平台 `linux`。后续建议为优先静态评估。

seccome/Ehoney

AMD64 符号 `p256OrdMul`，239 条指令。上游文件 `tool/go/src/crypto/elliptic/p256_asm_amd64.s`。

ARM64 符号 `p256OrdMul`，162 条指令。上游文件 `tool/go/src/crypto/elliptic/p256_asm_arm64.s`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，mit-pdos/biscuit, zboya/golang_runtime_reading，原包 `elliptic`，原实现 `v_08afbe8b6cd908a7`。

## `linux_gmsm_sm2ec` · `p256OrdMul`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/p256OrdMul/v_479230945470b191/) · [来源元数据](../../archive/amd64_arm64/p256OrdMul/v_479230945470b191/meta.json)

原始签名 `func(*p256OrdElement,*p256OrdElement,*p256OrdElement)()`，归档平台 `linux`。后续建议为优先静态评估。

emmansun/gmsm

AMD64 符号 `p256OrdMul`，370 条指令。上游文件 `internal/sm2ec/p256_common_amd64.s`。

ARM64 符号 `p256OrdMul`，162 条指令。上游文件 `internal/sm2ec/p256_asm_arm64.s`。

## `linux_cloudflare_go_nistec` · `p256OrdMul`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/p256OrdMul/v_6296f44b92802b59/) · [来源元数据](../../archive/amd64_arm64/p256OrdMul/v_6296f44b92802b59/meta.json)

原始签名 `func(*p256OrdElement,*p256OrdElement,*p256OrdElement)()`，归档平台 `linux`。后续建议为优先静态评估。

cloudflare/go

AMD64 符号 `p256OrdMul`，239 条指令。上游文件 `src/crypto/internal/nistec/p256_asm_amd64.s`。

ARM64 符号 `p256OrdMul`，162 条指令。上游文件 `src/crypto/internal/nistec/p256_asm_arm64.s`。

## `linux_tango_nistec` · `p256OrdMul`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/p256OrdMul/v_fc0ce0a2afacaf65/) · [来源元数据](../../archive/amd64_arm64/p256OrdMul/v_fc0ce0a2afacaf65/meta.json)

原始签名 `func(*p256OrdElement,*p256OrdElement,*p256OrdElement)()`，归档平台 `linux`。后续建议为优先静态评估。

bytedance/tango

AMD64 符号 `p256OrdMul`，239 条指令。上游文件 `src/crypto/internal/fips140/nistec/p256_asm_amd64.s`。

ARM64 符号 `p256OrdMul`，162 条指令。上游文件 `src/crypto/internal/fips140/nistec/p256_asm_arm64.s`。

## 功能测试和性能基准

进入当前函数目录后可运行以下命令。各版本的平台和验证结果见本页及语料首页。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

[分版本入口](versions_test.go) 仅运行当前系统对应的已接入版本。每个版本在独立模块内计时。要单独运行一个版本，可进入下方测试文件所在目录。

- `linux_gmsm_sm2ec` [用例](linux_gmsm_sm2ec/function_test.go)，来源 [p256_asm_ord_test.go](../../../../go-asm-corpus-extracted/projects/emmansun/gmsm/src/internal/sm2ec/p256_asm_ord_test.go)。移植 上游大整数对照和群阶减一用例，以标准库核对目标汇编输出。

## 同名实现补充用例

[Linux 验证记录](../../../reports/linux-only-20261222/README.md) · [按实现查看结果](../../../reports/linux-only-20261222/index.html)

- [`linux_cloudflare_go_nistec`](linux_cloudflare_go_nistec/function_test.go)　数组指针接口。采用标准库 P-256 的 N 参数和 math/big 计算参考值，核对零、边界值、固定种子样本、输入不变及原地运算。 Linux 双架构 功能通过并已产出基准。
- [`linux_ehoney_elliptic`](linux_ehoney_elliptic/function_test.go)　切片接口。采用标准库 P-256 的 N 参数和 math/big 计算参考值，核对零、边界值、固定种子样本、输入不变及原地运算。 Linux 双架构 功能通过并已产出基准。
- [`linux_tango_nistec`](linux_tango_nistec/function_test.go)　数组指针接口。采用标准库 P-256 的 N 参数和 math/big 计算参考值，核对零、边界值、固定种子样本、输入不变及原地运算。 Linux 双架构 功能通过并已产出基准。
