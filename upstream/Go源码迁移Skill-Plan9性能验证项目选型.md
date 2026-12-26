# Go 源码迁移 Skill · Plan 9 汇编性能验证选型

2026-12-23 · Linux/ARM64 鲲鹏 · [基线源码包](../reports/plan9-selection-20261223/plan9-baselines.zip) · [版本、源码路径与分析记录](../reports/plan9-selection-20261223/sources.csv)

从[当前工作集](index.csv)的 1,299 条实现记录、133 个来源项目中选出 **10 个不同仓库，每仓只测 1 个计算入口**。5 个对比上游 ARM64 汇编，5 个对比项目在 ARM64 上实际采用的纯 Go 回退。待迁移的 AMD64 汇编合计 **704 条指令**，单个入口 38～132 条。

**建议先跑 B1 Milvus 和 A1 fzf，再跑 A4 MatrixOne。** B1 已匹配完整的浮点点积内核，适合先跑通生成和测量。A1 有现成的 NEON 对照，可以检验向量查找质量。A4 能检验 CRC32C 专用指令，但需要处理批量写回，适合单独安排。

目前已验证选型、基线源码和测试入口。**未生成候选 ARM64 汇编，未在鲲鹏计时，暂没有加速比。**

## 1. 双架构组 · 生成汇编与上游 ARM64 汇编对比

两端函数同名。点击函数名可查看工作集切片，点击项目名可查看本地上游源码。指令数按 AMD64 / ARM64 排列，文件数按全仓同架构的 `.s` 文件统计。

| 编号 | 来源项目与领域 | 迁移入口 | 指令数 | 全仓文件数 | 基线包每次调用 | 鲲鹏上重点观察 |
|---|---|---|---:|---:|---|---|
| A1 | [junegunn/fzf](../../go-asm-beyond-500-20261208/repo/junegunn/fzf/src/algo/) · 文本检索 | [IndexByteTwo](amd64_arm64/IndexByteTwo/) | 111 / 70 | 1 / 1 | 1 KiB，末字节命中 | NEON 同时比较两个字节，合并掩码并定位首次命中 |
| A2 | [cespare/xxhash](../../go-asm-beyond-500-20261208/repo/cespare/xxhash/) · 非加密哈希 | [Sum64](amd64_arm64/Sum64/linux_xxhash_and_5_more/) | 124 / 110 | 1 / 1 | 1 KiB，零种子 | 4 路整数累加、成对加载、乘加和循环移位。作为标量对照 |
| A3 | [solana-foundation/solana-go](../../go-asm-beyond-500-20261208/repo/solana-foundation/solana-go/base58/) · Base58 解码 | [decodeMatMul32](amd64_arm64/decodeMatMul32/) | 132 / 98 | 2 / 1 | 一条 32 字节结果的 9×8 矩阵乘法 | 固定系数表、整数 MADD、寄存器复用和完全展开 |
| A4 | [matrixorigin/matrixone](../../go-asm-beyond-500-20261208/repo/matrixorigin/matrixone/pkg/container/hashtable/) · 数据库哈希表 | [crc32Int64BatchHash](amd64_arm64/crc32Int64BatchHash/) | 47 / 47 | 1 / 1 | 256 个 uint64，共 2 KiB | 8 路独立 CRC32CX、NEON 批量搬运和尾部处理 |
| A5 | [yetone/magpie](../../go-asm-beyond-500-20261208/repo/yetone/magpie/internal/pii/guard/) · 模型推理 | [mix32](amd64_arm64/mix32/) | 53 / 24 | 1 / 1 | 128 行 × 32 个 float32 | 权重广播、8 个向量累加器和 VFMLA，检查浮点舍入 |

### 如何保证测到上游实现

- **A1、A2** 直接调用指定符号。fzf 同文件还有 `cpuHasAVX2` 探测函数，仅迁移搜索函数。正式补测首字节命中、完全未命中和 31/32/33 字节。xxhash 选定 cespare 上游版本，工作集的共享目录只计一次。不要加 `purego` 标签。
- **A3** [Decode32](../../go-asm-beyond-500-20261208/repo/solana-foundation/solana-go/base58/decode.go) 在 AMD64 上可能走另一个 AVX2 整体实现。两边都直测矩阵函数，使用归一化后的 9 个输入，每个小于 58⁵，校验 8 个输出和最终还原的 32 字节。不要把完整编解码耗时算进来。
- **A4** 确认目标机有 `crc32` 特性。[上游分派](../../go-asm-beyond-500-20261208/repo/matrixorigin/matrixone/pkg/container/hashtable/hash_arm64.go) 在 Linux 上受 `HasCRC32` 控制。每个 64 位字独立计算 Castagnoli CRC，初值全 1，保留原高 32 位，低 32 位写入未做最终取反的结果。重点测 7/8/9 个元素。禁止用整个切片的单个 CRC 值代替批量输出。
- **A5** [上游 ARM64 分派](../../go-asm-beyond-500-20261208/repo/yetone/magpie/internal/pii/guard/kernel_arm64.go) 将 `mixFast` 绑定到 `mix32`。函数会累加到已有输出，基准采用成对抵消的权重避免数值持续增长。另用普通非整数权重检查融合乘加的舍入误差。

## 2. 纯 Go 组 · 生成汇编与 ARM64 默认回退对比

以下 5 个快照的 Go 汇编均只有 AMD64 版本。回退列链接到实际计算函数所在的上游文件。基线包保留这些函数体，单独提取所需类型、常量和导入。

| 编号 | 项目与领域 | AMD64 迁移入口 | 指令数 / 全仓 .s 数 | ARM64 纯 Go 对照 | 基线包每次调用 | 鲲鹏上重点观察 |
|---|---|---|---:|---|---|---|
| B1 | milvus-io/milvus · 向量检索 | [IP](amd64/IP/) | 40 / 2 | [IPImplPure](../../go-asm-beyond-500-20261208/repo/milvus-io/milvus/pkg/util/distance/calc_distance.go) | 两个 1,024 维 float32 向量 | NEON 多路浮点乘加和水平归约 |
| B2 | svent/sift · 日志扫描 | [countNewlines](amd64/countNewlines/) | 53 / 1 | [countNewlines](../../go-asm-beyond-500-20261208/repo/svent/sift/matching_other.go) | 4 KiB，约 1/16 为换行 | 字节并行比较、分组累加和归约 |
| B3 | golang/image · 矢量图形 | [fixedAccumulateOpSrcSIMD](amd64/fixedAccumulateOpSrcSIMD/) | 49 / 1 | [fixedAccumulateOpSrc](../../go-asm-beyond-500-20261208/repo/golang/image/vector/raster_fixed.go) | 1,024 个定点覆盖率增量 | 向量前缀和、跨块进位、饱和窄化为 8 位 Alpha |
| B4 | parquet-go/parquet-go · 列式存储编码 | [decodeFloat](amd64/decodeFloat/) | 57 / 26 | [decodeFloat](../../go-asm-beyond-500-20261208/repo/parquet-go/parquet-go/encoding/bytestreamsplit/bytestreamsplit_purego.go) | 4 KiB，1,024 个值 | 4 个字节平面交织，比较 NEON 重排与交织存储 |
| B5 | TCNOco/TcNo-Acc-Switcher · 图像格式转换 | [swizzleKeepAlphaAVX2](amd64/swizzleKeepAlpha/) | 38 / 1 | [swizzleKeepAlphaSWAR](../../go-asm-beyond-500-20261208/repo/TCNOco/TcNo-Acc-Switcher/internal/pixelconv/pixelconv.go) | 4 KiB，1,024 个像素 | BGRA 转 RGBA，交换红蓝并保留 Alpha，比较 NEON 字节重排与 Go 整字处理 |

### 容易测错的回退路径

| 编号 | 分派证据与比较边界 |
|---|---|
| B1 | ARM64 不构建 `distance/asm` 子包。上层 `IPImpl` 默认指向 `IPImplPure`，仅 [calc_distance_amd64.go](../../go-asm-beyond-500-20261208/repo/milvus-io/milvus/pkg/util/distance/calc_distance_amd64.go) 在支持 AVX2 时切换到 `asm.IP`。只比较点积，排除批调度、余弦归一化。 |
| B2 | `matching_other.go` 的 `!amd64` 选择同名 Go 循环。2,048 字节处会切换源汇编的累加方式，补测 2,047/2,048/2,049 字节及全换行输入。 |
| B3 | [acc_other.go](../../go-asm-beyond-500-20261208/repo/golang/image/vector/acc_other.go) 的 SIMD 同名函数是空桩。[vector.go](../../go-asm-beyond-500-20261208/repo/golang/image/vector/vector.go) 在 `haveAccumulateSIMD=false` 时调用表中的定点 Go 函数。逐像素精确比较。 |
| B4 | 全仓 26 份汇编，首轮只取 `encoding/bytestreamsplit` 的这一个函数。源和目标切片等长，长度为 4 的倍数，按字节校验，包括 NaN 位型。这里测列式编码的逆变换，不包含解压。 |
| B5 | [pixelconv_noasm.go](../../go-asm-beyond-500-20261208/repo/TCNOco/TcNo-Acc-Switcher/internal/pixelconv/pixelconv_noasm.go) 选择每次处理多个像素的 SWAR 版本。AMD64 内核只做完整的 32 字节块，所以主测用整块。测非整块时双方都要计入[尾部补齐](../../go-asm-beyond-500-20261208/repo/TCNOco/TcNo-Acc-Switcher/internal/pixelconv/pixelconv_amd64.go)。 |

## 3. Skill 的适配工作量

用上游快照的 Go 声明和调用方重跑了 [plan9-analyzer](../../../kunpeng-devkit_dev/tools/plan9-analyzer/README.md) 默认的 `repo-callstack` 分析和 [plan9_match.py](../../../kunpeng-devkit_dev/migration/source-migration/go-kunpeng-migration/scripts/plan9_match.py)。下表的通道字母来自 [Skill 通道说明](../../../kunpeng-devkit_dev/migration/source-migration/go-kunpeng-migration/source-migration-scan/references/plan9/plan9-channels.md)，与前面的对照组编号独立。

| 建议顺序 | 入口 | 匹配结果和需要做的工作 |
|---|---|---|
| 首先验证 | B1 | 通道 A，`fused-dot-f32` 整核匹配为 `full`。先验证生成、调用、数值和性能链路。 |
| 然后扩展 | A1、A2、A3、B2、B3、B4 | 通道 B，有可用 Go 参考。需要据此实现和优化 ARM64 计算逻辑，A 组的性能对照仍是上游汇编。 |
| 专项验证 | A4、A5、B5 | 通道 C。需要根据指令行为实现并验证标量逻辑，再优化。A4 的入参和写回与现有 `crc32c` 内核不符，不能直接套用。B5 有真实回退，但只处理整块的汇编与处理完整输入的 Go 实现边界不同。 |

**范围按单函数控制。** 以工作集指令数衡量规模，优先保留有向量循环、固定规模展开或专用指令的入口，排除只做转发、探测和简单搬运的短函数。实际交给 Skill 分析时保留关联的 Go 调用方、声明、类型和数据表。直接对整个上游仓库发起全量迁移会扩大工作量，尤其是 B4。单独把切片目录当成完整项目也可能丢失调用方证据。

## 4. 在鲲鹏上复测

[下载基线源码包](../reports/plan9-selection-20261223/plan9-baselines.zip)。解压后是一个只依赖标准库的 Go 模块，含 10 个子包、每包一条基准、功能测试、上游许可和 `sources.csv`。建议统一使用 Go 1.26.10。基线包仅供对照，B 组只含提取的纯 Go 实现。迁移输入使用表中链接的 AMD64 入口和对应上游源码。

在 Linux/ARM64 主机执行以下命令。A4 需要能从 `/proc/cpuinfo` 读到 `crc32`。如果只想先跑三项，把 `./...` 换成 `./B1-milvus ./A1-fzf ./A4-crc32c`。

~~~bash
unzip plan9-baselines.zip
cd plan9-baselines
export GOWORK=off CGO_ENABLED=0
go env GOOS GOARCH GOVERSION GOARM64
go test -p 1 -count=1 ./...
go test -p 1 -cpu=1 -run '^$' -bench=. -benchmem -benchtime=200ms -count=5 ./... > ../baseline.txt
~~~

1. **隔离对照。** 保留基线目录。另建候选副本，A 组只让生成版 ARM64 入口参与构建，保留需要的常量表。B 组把测试和基准调用一起切到生成入口，特别注意 B1、B3、B5 的回退名和汇编名不同。不要用一个全局 `purego` 标签替代两组分派。
2. **确认命中。** 用 `go list -f '{{.GoFiles}} {{.SFiles}}' ./...` 检查选中的源码和汇编，用 `go tool nm` 或反汇编核对目标符号。另在功能测试中记录实际调用次数，确认生成入口命中后，移除计数再计时。对 A4 再检查生成代码是否使用 CRC32C 指令。浮点组在固定样本外补普通随机值和抵消输入，报告误差。
3. **同机比较。** 在候选副本中用相同命令写入 `../generated.txt`。两次保持同一台机器、同一 CPU 核、Go 版本、编译参数、数据和基准名。`-p 1` 串行运行各包，`-cpu=1` 限制 Go 并行度。要绑定物理核，可在两次命令前加相同的 `taskset -c <核编号>`。核对每项各有 5 行有效样本。结果接近时交替复跑，避免温度或频率变化左右结论。

按每个入口分别取 `ns/op` 中位数。**加速比 = 基线耗时 ÷ 生成版耗时**。A 组基线是官方 ARM64，B 组基线是纯 Go。1.00× 表示持平，1.25× 表示耗时减少 20%。同时保留 `B/op` 和 `allocs/op`。按上述参数，每个版本的名义计时为 10 秒，另有编译、校准和进程启动开销。

## 5. 已核验的证据和排除项

- **来源与分组。** 按[上游项目索引](../../go-asm-corpus-extracted/index.csv)核对提交和全仓跟踪的汇编文件，使用 Go 1.27.3 的 `go list -find` 复核 Linux 两端文件选择，结合 Go 分派代码判定真实回退。完整项目各有版本要求，例如 MatrixOne 为 Go 1.27.1，Milvus 的 pkg 模块为 1.26.11，TcNo 为 1.27.3。
- **指令检查。** 对 10 个仓库跟踪的全部 42 份汇编运行 `go tool asm -S`，未发现汇编调用指令。逐个比对 10 份 AMD64 和 5 份 ARM64 目标函数，去除位置后的汇编指令清单与上游一致。10 个 AMD64 入口均为 `in-scope`、`complete`、0 缺口，无跨函数跳转、间接跳转或不透明控制流。这些结论只覆盖选定入口。
- **执行验证。** Go 1.26.10 本机通过 10 个原始 AMD64 入口的功能和基准试跑，另在临时副本打开 fzf 和 Parquet 的 AVX2 分支复验。最终 ZIP 解压后，10 个基线包的本机功能测试通过，10 条基准各跑 5 次，AMD64 和 ARM64 的 `go vet`、ARM64 测试二进制交叉编译通过。A 组 5 个 ARM64 目标均核对到 `.abi0` 符号。交叉编译不能证明目标机上的运行结果。
- **未入选的代表项目。** Snappy 的编解码和 LZ4 的解码汇编含 `runtime·memmove` 调用。FastGo 的 Huffman 汇编只处理部分输入，还要比较 Go 续写和位缓冲状态。为控制首轮时间，保留了 Base58 与 Parquet 两类编码。WebSocket 掩码也不适合作为解密样本，且 [coder/websocket 当前分派](../../go-asm-beyond-500-20261208/repo/coder/websocket/mask_asm.go) 直接调用 `maskGo`。另测的 tonutils-go SHA-256 切片在本机缺少 SHA-NI，触发非法指令，未计入十项。
