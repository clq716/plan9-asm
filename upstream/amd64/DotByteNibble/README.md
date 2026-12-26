# `DotByteNibble`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `asm` | [dotByteNibbleAVX2Asm_amd64.s](dotByteNibbleAVX2Asm_amd64.s) | 无 | AVX2 | 否 | 函数组 |
| [`当前目录`](./) | `asm` | [dotByteNibbleVNNI512Asm_amd64.s](dotByteNibbleVNNI512Asm_amd64.s) | 无 | AVX512VNNI | 否 | 函数组 |

## `dotByteNibbleAVX2Asm`

[第一轮切片、配置及关联测试](../../archive/amd64/dotByteNibbleAVX2Asm/v_e83058d9a403e35f/) · [来源元数据](../../archive/amd64/dotByteNibbleAVX2Asm/v_e83058d9a403e35f/meta.json)

原始签名 `func(*byte,*byte,int)(uint32)`，归档平台 `linux`。后续建议为优先静态评估。

weaviate/weaviate

AMD64 符号 `dotByteNibbleAVX2Asm`，61 条指令。上游文件 `adapters/repos/db/vector/hnsw/distancer/asm/dot_byte_nibble_amd64.s`。

同一包 dot_byte_nibble_amd64.go 第 26–68 行，两端包装函数使用相同数据布局和实参，源注释明确给出变体关系。

## `dotByteNibbleVNNI512Asm`

[第一轮切片、配置及关联测试](../../archive/amd64/dotByteNibbleVNNI512Asm/v_a5f0df096e17f550/) · [来源元数据](../../archive/amd64/dotByteNibbleVNNI512Asm/v_a5f0df096e17f550/meta.json)

原始签名 `func(*byte,*byte,int)(uint32)`，归档平台 `linux`。后续建议为优先静态评估。

weaviate/weaviate

AMD64 符号 `dotByteNibbleVNNI512Asm`，76 条指令。上游文件 `adapters/repos/db/vector/hnsw/distancer/asm/dot_byte_nibble_amd64.s`。

同一包 dot_byte_nibble_amd64.go 第 26–68 行，两端包装函数使用相同数据布局和实参，源注释明确给出变体关系。
