# `dot4`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 2 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `guard` | [dot4avx2_amd64.s](dot4avx2_amd64.s) | 无 | AVX2 | 否 | 函数组 |
| [`当前目录`](./) | `guard` | [dot4sse_amd64.s](dot4sse_amd64.s) | 无 | SSE2 | 否 | 函数组 |

## `dot4avx2`

[第一轮切片、配置及关联测试](../../archive/amd64/dot4avx2/v_7a3743692e5f0d51/) · [来源元数据](../../archive/amd64/dot4avx2/v_7a3743692e5f0d51/meta.json)

原始签名 `func(*int8,*int8,int,*[4]int32)()`，归档平台 `linux`。后续建议为优先静态评估。

yetone/magpie

AMD64 符号 `dot4avx2`，73 条指令。上游文件 `internal/pii/guard/kernel_amd64.s`。

projects/yetone/magpie/src/internal/pii/guard/kernel_amd64.go:56,58,73,76,78，pickKernels 对同一函数变量 dot4fast 按 useAVX2 绑定同签名实现，调用实参一致。

## `dot4sse`

[第一轮切片、配置及关联测试](../../archive/amd64/dot4sse/v_1c3ab931c055333e/) · [来源元数据](../../archive/amd64/dot4sse/v_1c3ab931c055333e/meta.json)

原始签名 `func(*int8,*int8,int,*[4]int32)()`，归档平台 `linux`。后续建议为优先静态评估。

yetone/magpie

AMD64 符号 `dot4sse`，88 条指令。上游文件 `internal/pii/guard/kernel_amd64.s`。

projects/yetone/magpie/src/internal/pii/guard/kernel_amd64.go:56,58,73,76,78，pickKernels 对同一函数变量 dot4fast 按 useAVX2 绑定同签名实现，调用实参一致。
