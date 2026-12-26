# `__find_quote_mask_and_bits`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `simdjson` | [__find_quote_mask_and_bits_amd64.s](__find_quote_mask_and_bits_amd64.s) | 无 | Default | 否 | 仅源码 |
| [`当前目录`](./) | `simdjson` | [__find_quote_mask_and_bits_avx512_amd64.s](__find_quote_mask_and_bits_avx512_amd64.s) | 无 | AVX512 | 否 | 仅源码 |

## `__find_quote_mask_and_bits`

[第一轮切片、配置及关联测试](../../archive/amd64/__find_quote_mask_and_bits/v_5c47e2226d2af84d/) · [来源元数据](../../archive/amd64/__find_quote_mask_and_bits/v_5c47e2226d2af84d/meta.json)

原始签名 `func()()`，归档平台 `linux`。后续建议为优先静态评估。

minio/simdjson-go

AMD64 符号 `__find_quote_mask_and_bits`，34 条指令。上游文件 `find_quote_mask_and_bits_amd64.s`。

projects/minio/simdjson-go/src/find_subroutines_amd64.go:55，两个结构扫描流程分别引用对应的内部辅助符号。无参声明不包含寄存器传参约定。

## `__find_quote_mask_and_bits_avx512`

[第一轮切片、配置及关联测试](../../archive/amd64/__find_quote_mask_and_bits_avx512/v_b18036d0dd45e111/) · [来源元数据](../../archive/amd64/__find_quote_mask_and_bits_avx512/v_b18036d0dd45e111/meta.json)

原始签名 `func()()`，归档平台 `linux`。后续建议为优先静态评估。

minio/simdjson-go

AMD64 符号 `__find_quote_mask_and_bits_avx512`，19 条指令。上游文件 `find_quote_mask_and_bits_amd64.s`。

projects/minio/simdjson-go/src/find_subroutines_amd64.go:69，两个结构扫描流程分别引用对应的内部辅助符号。无参声明不包含寄存器传参约定。
