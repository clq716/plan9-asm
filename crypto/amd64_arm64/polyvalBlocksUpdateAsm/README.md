# `polyvalBlocksUpdateAsm`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，1 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `cipher` | [polyvalBlocksUpdateAsm_amd64.s](polyvalBlocksUpdateAsm_amd64.s) | [polyvalBlocksUpdateAsm_arm64.s](polyvalBlocksUpdateAsm_arm64.s) | 未标注 | 是 | [测试与基准](function_test.go) |

## `polyvalBlocksUpdateAsm`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/polyvalBlocksUpdateAsm/v_4a3f8763aee5aab8/) · [来源元数据](../../archive/amd64_arm64/polyvalBlocksUpdateAsm/v_4a3f8763aee5aab8/meta.json)

原始签名 `func(*polyvalAsmTable,*[16]byte,[]byte)()`，归档平台 `linux`。后续建议为优先静态评估。

emmansun/gmsm

AMD64 符号 `polyvalBlocksUpdateAsm`，158 条指令。上游文件 `internal/cipher/gcmsiv/gcmsiv_amd64.s`。

ARM64 符号 `polyvalBlocksUpdateAsm`，144 条指令。上游文件 `internal/cipher/gcmsiv/gcmsiv_arm64.s`。

## 功能测试和性能基准

本次补充的实现适用于 linux。进入当前函数目录后，可分别执行以下两条命令。仅完成静态整理，未编译或运行。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

- `当前目录` [用例](function_test.go)，来源 [gcmsiv_asm_test.go](../../../../go-asm-corpus-extracted/projects/emmansun/gmsm/src/internal/cipher/gcmsiv/gcmsiv_asm_test.go)。使用上游已知表和两次连续更新的期望值，初始化不计入基准。
