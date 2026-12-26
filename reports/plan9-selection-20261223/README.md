# 迁移工具的对照基线

[证据总览](../README.md) · [项目和版本](sources.csv) · [十项基线](plan9-baselines.zip) · [两个小型替换项目](plan9-replacements.zip)

这批基线用于单独评估迁移工具。A 组对照上游 ARM64 汇编，B 组对照项目在 ARM64 上实际使用的 Go 回退。表中的输入和结论限于 2026-12-23 的基线包。当前语料的测速请查[项目首页](../../README.md)。

## 十项原始基线

用 `sources.csv` 的 `variant` 在[通用语料](../../index.json)定位切片。需要调用方和上游类型时，按 `project` 与 `commit` 查询对应源码。按单个入口测量，避免把整包构建、调度和其他算法的成本算进结果。

| 编号 | 项目与 AMD64 入口 | 输入和核对要点 |
|---|---|---|
| A1 | fzf · `IndexByteTwo` | 1 KiB，命中末字节。另查首字节、未命中和 31/32/33 字节 |
| A2 | xxhash · `Sum64` | 1 KiB，零种子，保留汇编分派 |
| A3 | solana-go · `decodeMatMul32` | 9 个输入与 8 个输出，只计矩阵运算 |
| A4 | MatrixOne · `crc32Int64BatchHash` | 256 个独立的 64 位字，要求 CRC32。核对每字的初值和高位保留 |
| A5 | magpie · `mix32` | 128 行各 32 个 float32。注意累加与浮点舍入 |
| B1 | Milvus · `IP` | 两个 1,024 维 float32 向量，对照 `IPImplPure` |
| B2 | sift · `countNewlines` | 4 KiB，另查 2,048 字节附近的分支 |
| B3 | golang/image · `fixedAccumulateOpSrcSIMD` | 1,024 个定点增量，对照 `fixedAccumulateOpSrc`，避开空桩 |
| B4 | parquet-go · `decodeFloat` | 4 KiB，按字节比较，保留 NaN 位型 |
| B5 | TcNo · `swizzleKeepAlphaAVX2` | 1,024 个像素，对照 SWAR。非整块时两边都计入尾部处理 |

## 两个小型替换项目

补充包保留两个独立基线。Nebula 用来对比上游 ARM64 汇编，FastGo 用来对比 ARM64 纯 Go 回退。编号沿用原选型清单。

| 编号与原项目 | 新项目 | 含 .git / 去掉 .git | AMD64 迁移入口 | ARM64 对照 | 主要验证点 |
|---|---|---:|---|---|---|
| A4 · MatrixOne | [slackhq/nebula](https://github.com/slackhq/nebula/tree/de4321eabc69b0b4a72c750fd76250878425a5f6/overlay/checksum) | 14.03 / 6.14 MiB | `checksumAVX2` · 89 条 | `checksumNEON` · 81 条 | 网络校验和、NEON 扩宽累加、水平归约和尾部进位 |
| B1 · Milvus | [intel/fastgo](https://github.com/intel/fastgo/tree/9dafba17efe288bcf30e19ced1d8ea4e7b77f1ea/compress/flate/internal/deflate) | 1.21 / 0.84 MiB | `lz77Asm4kL12V1` · 358 条 | `level1context.generate` → Go `lz77` | LZ77 压缩匹配、CRC32C 哈希和并行字节比较 |

表中体积来自本地 `du -sk` 统计，第二个数扣除了 `.git`。两个项目合计约 15.24 MiB，去掉 Git 历史后约 6.98 MiB。

### 保留原有验证场景

**CRC32C 转到纯 Go 对照组。** 当前工作集的汇编切片中，含 CRC32 指令的来源只有 MatrixOne 和 FastGo。FastGo 的目标函数有 14 处 `CRC32L`，用于计算匹配表索引。鲲鹏上先核对 `crc32` 特性，再检查生成版是否使用 32 位输入的 Castagnoli 指令 `CRC32CW`。Nebula 计算 RFC 1071 反码和，和 CRC32C 是两种算法。

**向量测试保留整数计算、重排和归约，失去原来的浮点点积和乘加。** 若还需要单独对比生成版与上游的 CRC32C 性能，工作集已有 [crc32Int64BatchHash](../../corpus/crc32int64batchhash/matrixone_hashtable/)，含两端汇编和测试。可单独留用，无需克隆 MatrixOne，也不计入这两个替换项目。

### 推荐测试顺序

1. **先跑 Nebula。** 仅选 `overlay/checksum` 中的 `checksum_amd64.s` 和 `checksum_arm64.s`，每次处理 1,448 字节。覆盖奇数尾部、31/32/33、63/64/65 字节和非零初始值。Skill 匹配为通道 C。分析器标出 `ATOMIC_LOCK`，人工核对两处 `XCHGB AH, AL` 都只交换寄存器的高低字节，没有内存加锁。
2. **再跑 FastGo。** 仅选 `compress/flate/internal/deflate/lz77_amd64.s` 内 4 KiB 窗口、Level 1 的 V1 入口。该函数有 51 个基本块，规模明显高于 Nebula，Skill 为通道 C。它声明 8 字节栈帧，迁移时需核对状态写回和返回值。无需迁移整份文件中另外 11 个变体。

### FastGo 怎样避免测出虚高的加速比

按 `level1context.generate` 统计处理完 16 KiB 输入的总时间。基线沿用 [level_other.go](https://github.com/intel/fastgo/blob/9dafba17efe288bcf30e19ced1d8ea4e7b77f1ea/compress/flate/internal/deflate/level_other.go) 的纯 Go 分支。候选版参考 [level_amd64.go](https://github.com/intel/fastgo/blob/9dafba17efe288bcf30e19ced1d8ea4e7b77f1ea/compress/flate/internal/deflate/level_amd64.go)，计入生成的汇编主循环和 Go 续算。保留 `maxToken-4` 的安全余量和 `1<<12` 的历史窗口。工作集原切片的基准在续算处传入 `12`，补充包已按上游使用 `1<<c.windowLevel`，即 4,096 字节。

Go 回退用乘法 `hash4`，汇编版用 CRC32C，合法的匹配结果可能不同。基线包检查每条路径的消费长度、输入完整性、距离范围、直方图和逐字节还原结果。最终可补测压缩率。两条路径的耗时差包含匹配策略及续算成本，不能全部归因于 CRC32C 指令。

## 复测

解压原始包后进入 `plan9-baselines/`，或按下面的命令进入补充包。两个包使用相同的测试与计时命令。

补充包 `plan9-replacements.zip` 包含两个独立子包、共同的 `go.mod`、各项目许可和定长基准。保留了两个 AMD64 入口、一个上游 ARM64 入口以及 FastGo 的 Go 回退。测试和基准直接调用指定实现，省去完整项目依赖。使用 Go 1.24 或更高版本，在 Linux/ARM64 上执行以下命令。

```bash
unzip plan9-replacements.zip
cd plan9-replacements
export GOWORK=off CGO_ENABLED=0
go list -f '{{.ImportPath}} {{.GoFiles}} {{.SFiles}}' ./...
go test -p 1 -count=1 ./...
go test -p 1 -cpu=1 -run '^$' -bench=. -benchmem -benchtime=200ms -count=5 ./... > ../baseline.txt
```

在单独副本接入生成版。A 组替换 ARM64 函数并让 `entry_arm64.go` 指向新符号。B 组让生成版走与包内 `level_amd64.go` 相同的主循环加续算路径，并排除原 `level_other.go` 的同名定义。核实调用命中后，以同机同核和相同输入再跑一次。各项加速比按基线 `ns/op` 中位数除以生成版中位数计算。迁移工具需要上游调用上下文，建议按下方版本定位原包，再指定单个 AMD64 入口。

## 版本与验证范围

```bash
git clone https://github.com/slackhq/nebula.git
git -C nebula checkout --detach de4321eabc69b0b4a72c750fd76250878425a5f6
git clone https://github.com/intel/fastgo.git
git -C fastgo checkout --detach 9dafba17efe288bcf30e19ced1d8ea4e7b77f1ea
```

- 两个 AMD64 入口在上游默认 `repo-callstack` 分析中均为 `in-scope`、`complete`、0 个静态分析缺口，无 `CALL`、跨函数跳转、间接跳转或不透明控制流。指令数按工作集和分析器统计。用 `go tool asm -S` 核对了两个源入口和一个上游 ARM64 入口，补充包与上游的指令序列一致。静态分析通过不保证自动迁移成功。
- 本机 Go 1.26.10 已通过 AMD64 功能测试和基准试跑，另测了 FastGo 的 `-tags=noasmtest` 回退。补充包在 AMD64 上直调专用指令，Nebula 需要 AVX2，FastGo 需要 SSE4.2 和 BMI2。完整 Nebula 仓库的 `go.mod` 要求 Go 1.27.3。
- 已通过两端 `go vet` 和 Linux/ARM64 测试程序交叉编译。反汇编确认 Nebula 基准调用 `checksumNEON`，FastGo 的 `generate` 调用纯 Go `lz77`。选型时尚未生成候选 ARM64 汇编，也未在鲲鹏上计时。
