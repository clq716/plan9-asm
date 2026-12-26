# `keccakF1600`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 1 个实现，1 个关联原始直接测试或基准。见[跨项目去重记录](../../../reports/cross-project-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_bytom_and_3_more_sha3`](linux_bytom_and_3_more_sha3/) | `sha3` | [keccakF1600_amd64.s](linux_bytom_and_3_more_sha3/body/keccakF1600_amd64.s) · [入口](linux_bytom_and_3_more_sha3/keccakF1600_amd64.s) | 无 | 未标注 | 是 | [测试与基准](linux_bytom_and_3_more_sha3/function_test.go) |

共用正文的版本保留各自汇编入口。头文件按入口目录查找。复制时保留整个函数目录及其相对路径。

下列来源的独立测试使用不同的 Go 参考实现，复用表中汇编正文，不单独计入实现数。

- [linux_bsc_and_go_ethereum_keccak](testdata/linux_bsc_and_go_ethereum_keccak/function_test.go) 使用 `linux_bytom_and_3_more_sha3` 的汇编。

## `linux_bytom_and_3_more_sha3` · `keccakF1600`

[第一轮切片、配置及关联测试](../../archive/amd64/keccakF1600/v_260a1975098f02ea/) · [来源元数据](../../archive/amd64/keccakF1600/v_260a1975098f02ea/meta.json)

原始签名 `func(*[25]uint64)()`，归档平台 `linux`。后续建议为优先静态评估。

BytomDAO/bytom, Golangltd/codeclass, Ptkatz/OrcaC2, eolinker/goku_lite

AMD64 符号 `keccakF1600`，5119 条指令。上游文件 `Go语言贪吃蛇/最新课节--课程代码/vender/src/github.com/tjfoc/gmsm/vendor/golang.org/x/crypto/sha3/keccakf_amd64.s`、`Orca_Puppet/pkg/go-engine/crypto/cryptonight/inter/sha3/keccakf_amd64.s`、`Orca_Server/pkg/go-engine/crypto/cryptonight/inter/sha3/keccakf_amd64.s`、`interface{}/src/golang.org/x/crypto/sha3/keccakf_amd64.s`、`lib/golang.org/x/crypto/sha3/keccakf_amd64.s`、`pkg/mod/golang.org/x/crypto@v0.0.0-20200221231518-2aa609cf4a9d/sha3/keccakf_amd64.s`、`第一季 从零开始写游戏服务器 第二期/最新课节--课程代码/vender/src/github.com/tjfoc/gmsm/vendor/golang.org/x/crypto/sha3/keccakf_amd64.s`。

全部来源按架构列出。原项目声明、签名和标签见[来源元数据](../../../reports/cross-project-20261222/sources.json)，旧 ID 见[合并明细](../../../reports/cross-project-20261222/merged.csv)。

- AMD64 项目包括 33cn/chain33, BytomDAO/bytom, Golangltd/codeclass, Psiphon-Labs/psiphon-tunnel-core, Ptkatz/OrcaC2, bnb-chain/bsc, bytedance/tango, cloudflare/go, eolinker/goku_lite, ethereum/go-ethereum, golang/go, nebulasio/go-nebulas, seccome/Ehoney。

## 功能测试和性能基准

本次补充的实现适用于 linux。进入当前函数目录后，可分别执行以下两条命令。验证范围见语料首页。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

[分版本入口](versions_test.go) 仅运行当前系统对应的已接入版本。每个版本在独立模块内计时。要单独运行一个版本，可进入下方测试文件所在目录。

- `linux_bytom_and_3_more_sha3` [用例](linux_bytom_and_3_more_sha3/function_test.go)，来源 [sha3_test.go](../../../../go-asm-corpus-extracted/projects/BytomDAO/bytom/src/lib/golang.org/x/crypto/sha3/sha3_test.go)。提取上游 BenchmarkPermutationFunction，用同版本 keccakf.go 对照零值与非零输入的完整状态。
