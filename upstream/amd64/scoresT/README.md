# `scoresT`

[第二轮首页](../../README.md) · [完整索引](../../index.csv) · [另一分类中的同名目录](../../amd64_arm64/scoresT/README.md)

分类 `amd64`，共 1 个实现，0 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `guard` | [scoresAVX2_amd64.s](scoresAVX2_amd64.s) | 无 | AVX2 | 否 | 函数组 |

## `scoresAVX2`

[第一轮切片、配置及关联测试](../../archive/amd64/scoresAVX2/v_c19d46693309ca27/) · [来源元数据](../../archive/amd64/scoresAVX2/v_c19d46693309ca27/meta.json)

原始签名 `func(*float32,*float32,int,*float32)()`，归档平台 `linux`。后续建议为优先静态评估。

yetone/magpie

AMD64 符号 `scoresAVX2`，56 条指令。上游文件 `internal/pii/guard/kernel_amd64.s`。

projects/yetone/magpie/src/internal/pii/guard/kernel_amd64.go:60,62,73,80,82，pickKernels 对同一函数变量 scoresFast 按 useAVX2 绑定同签名实现，调用实参一致。
