# `testSPWrite`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 1 个实现，1 个关联原始直接测试或基准。本轮未运行测试。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`当前目录`](./) | `runtime` | [testSPWrite_amd64.s](testSPWrite_amd64.s) | 无 | 未标注 | 是 | [测试与基准](function_test.go) |

## `testSPWrite`

[第一轮切片、配置及关联测试](../../archive/amd64/testSPWrite/v_370462f0da81bf7a/) · [来源元数据](../../archive/amd64/testSPWrite/v_370462f0da81bf7a/meta.json)

原始签名 `func()()`，归档平台 `linux`。后续建议为优先静态评估。

bytedance/tango, cloudflare/go, golang/go

AMD64 符号 `testSPWrite`，4 条指令。上游文件 `src/runtime/test_amd64.s`。

原包为 runtime，正文未确认直接运行时状态或辅助符号依赖

## 功能测试和性能基准

本次补充的实现适用于 linux。进入当前函数目录后，可分别执行以下两条命令。仅完成静态整理，未编译或运行。

```bash
go test -v
go test -run '^$' -bench=. -benchmem
```

- `当前目录` [用例](function_test.go)，来源 [tracebackx_test.go](../../../../go-asm-corpus-extracted/projects/bytedance/tango/src/src/runtime/tracebackx_test.go)。保留上游新 goroutine 启动及返回同步，基准单独计量目标汇编。
