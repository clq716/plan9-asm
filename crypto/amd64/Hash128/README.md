# `Hash128`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 3 个实现，2 个关联原始直接测试或基准。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_gocoin_siphash`](linux_gocoin_siphash/) | `siphash` | [Hash128_amd64.s](linux_gocoin_siphash/Hash128_amd64.s) | 无 | 未标注 | 是 | [测试与基准](linux_gocoin_siphash/function_test.go) |
| [`linux_parquet_go_aeshash`](linux_parquet_go_aeshash/) | `aeshash` | [Hash128_amd64.s](linux_parquet_go_aeshash/Hash128_amd64.s) | 无 | 未标注 | 是 | [测试与基准](linux_parquet_go_aeshash/function_test.go) |
| [`linux_psiphon_tunnel_core_siphash`](linux_psiphon_tunnel_core_siphash/) | `siphash` | [Hash128_amd64.s](linux_psiphon_tunnel_core_siphash/Hash128_amd64.s) | 无 | 未标注 | 否 | [测试与基准](linux_psiphon_tunnel_core_siphash/function_test.go) |

## `linux_gocoin_siphash` · `Hash128`

[第一轮切片、配置及关联测试](../../archive/amd64/Hash128/v_2cab8c14e4ed73b2/) · [来源元数据](../../archive/amd64/Hash128/v_2cab8c14e4ed73b2/meta.json)

原始签名 `func(uint64,uint64,[]byte)(uint64,uint64)`，归档平台 `linux`。后续建议为优先静态评估。

piotrnar/gocoin

AMD64 符号 `Hash128`，248 条指令。上游文件 `lib/others/siphash/hash128_amd64.s`。

## `linux_parquet_go_aeshash` · `Hash128`

[第一轮切片、配置及关联测试](../../archive/amd64/Hash128/v_39413c26f21501f5/) · [来源元数据](../../archive/amd64/Hash128/v_39413c26f21501f5/meta.json)

原始签名 `func([16]byte,uintptr)(uintptr)`，归档平台 `linux`。后续建议为优先静态评估。

parquet-go/parquet-go

AMD64 符号 `Hash128`，15 条指令。上游文件 `hashprobe/aeshash/aeshash_amd64.s`。

## `linux_psiphon_tunnel_core_siphash` · `Hash128`

[第一轮切片、配置及关联测试](../../archive/amd64/Hash128/v_99fadba1705c033d/) · [来源元数据](../../archive/amd64/Hash128/v_99fadba1705c033d/meta.json)

原始签名 `func(uint64,uint64,[]byte)(uint64,uint64)`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core

AMD64 符号 `Hash128`，245 条指令。上游文件 `vendor/github.com/dchest/siphash/hash128_amd64.s`。

## 功能测试和性能基准

进入当前函数目录后可运行以下命令。各版本的平台和验证结果见本页及语料首页。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

[分版本入口](versions_test.go) 仅运行当前系统对应的已接入版本。每个版本在独立模块内计时。要单独运行一个版本，可进入下方测试文件所在目录。

- `linux_gocoin_siphash` [用例](linux_gocoin_siphash/function_test.go)，来源 [siphash_test.go](../../../../go-asm-corpus-extracted/projects/piotrnar/gocoin/src/lib/others/siphash/siphash_test.go)。提取上游已知结果和逐长度测试，保留对应汇编入口的多尺寸基准。

- `linux_parquet_go_aeshash` [用例](linux_parquet_go_aeshash/function_test.go)，来源 [aeshash_test.go](../../../../go-asm-corpus-extracted/projects/parquet-go/parquet-go/src/hashprobe/aeshash/aeshash_test.go)。沿用上游固定种子和已知结果，补齐单值汇编基准。要求 AES、SSSE3、SSE4.1。

## 同名实现补充用例

[Linux 验证记录](../../../reports/linux-only-20261222/README.md) · [按实现查看结果](../../../reports/linux-only-20261222/index.html)

- [`linux_psiphon_tunnel_core_siphash`](linux_psiphon_tunnel_core_siphash/function_test.go)　复用同签名 SipHash 的公开参考向量，覆盖 0 至 63 字节输入及不同尺寸基准。同时核对两个返回值。 Linux AMD64 功能通过并已产出基准。
