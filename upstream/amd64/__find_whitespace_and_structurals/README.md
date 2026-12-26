# `__find_whitespace_and_structurals`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `simdjson` | [__find_whitespace_and_structurals_amd64.s](__find_whitespace_and_structurals_amd64.s) | 无 | Default | 否 | 仅源码 |
| [`当前目录`](./) | `simdjson` | [__find_whitespace_and_structurals_avx512_amd64.s](__find_whitespace_and_structurals_avx512_amd64.s) | 无 | AVX512 | 否 | 仅源码 |

## `__find_whitespace_and_structurals`

[第一轮切片、配置及关联测试](../../archive/amd64/__find_whitespace_and_structurals/v_3026ba239eb8f6d3/) · [来源元数据](../../archive/amd64/__find_whitespace_and_structurals/v_3026ba239eb8f6d3/meta.json)

原始签名 `func()()`，归档平台 `linux`。后续建议为优先静态评估。

minio/simdjson-go

AMD64 符号 `__find_whitespace_and_structurals`，40 条指令。上游文件 `find_whitespace_and_structurals_amd64.s`。

projects/minio/simdjson-go/src/find_subroutines_amd64.go:201，两个结构扫描流程分别引用对应的内部辅助符号。无参声明不包含寄存器传参约定。

## `__find_whitespace_and_structurals_avx512`

[第一轮切片、配置及关联测试](../../archive/amd64/__find_whitespace_and_structurals_avx512/v_83f6577670650419/) · [来源元数据](../../archive/amd64/__find_whitespace_and_structurals_avx512/v_83f6577670650419/meta.json)

原始签名 `func()()`，归档平台 `linux`。后续建议为优先静态评估。

minio/simdjson-go

AMD64 符号 `__find_whitespace_and_structurals_avx512`，12 条指令。上游文件 `find_whitespace_and_structurals_amd64.s`。

projects/minio/simdjson-go/src/find_subroutines_amd64.go:214，两个结构扫描流程分别引用对应的内部辅助符号。无参声明不包含寄存器传参约定。
