# 鲲鹏 920B 上的 ARM64 汇编优化与复核

[项目首页](../README.md) · [函数索引与替换结论](../index.csv) · [逐项测速](../results.csv) · [硬件测量](hardware.md) · [从 AMD64 移植的汇编](port.md)

这里复核了[上游配对语料](../corpus/)中已有 ARM64 汇编的 347 个实现，共 315 个目录。**154 个目录采用新汇编**，对应 186 个上游实现。其余 [161 个目录保留官方汇编](#保留官方的目录)。

**替换目录相对官方 ARM64 汇编的加速倍数中位数为 1.48×**。按 2026-12-26 在鲲鹏 920B 上实测的 1,419 组输入，用纳秒数计算“官方耗时 ÷ 新实现耗时”，先对每个目录的各组输入取中位数，再对 154 个替换目录取中位数。

## 运行示例

在 Linux ARM64 上安装 Go 1.24 或更高版本后，从仓库根目录运行 [xxHash 的 Sum64](../corpus/sum64/xxhash_and_5_more/arm64/) 功能测试和基准。这个例子无需可选 CPU 特性。

```bash
go test -count=1 -v ./corpus/sum64/xxhash_and_5_more/arm64
go test -run '^$' -bench=. ./corpus/sum64/xxhash_and_5_more/arm64
```

输入为 1,024 字节时，920B 上记录的官方版本耗时为 85.67 ns，新实现为 63.31 ns（1.35×）。选择实现时，也请核对[哪些输入会变慢](#哪些输入会变慢)。

[函数索引](../index.csv)每个上游实现占一行，按“状态”筛选 `optimized` 或 `retained`，列出结论、倍数、需要的 CPU 特性、做法或保留的理由。通用区路径从仓库根目录起算。元数据中的本地语料路径从分区根目录起算。复核只测试 ARM64，处理器的指令延迟、执行口分工等测量结果见 [hardware.md](hardware.md)。

## 速度

下表的两列倍数仅统计替换目录。“最好的输入”先取每个目录的最高倍数，再取各目录的中位数，合计 **2.03×**。“各种输入的中位数”按开头的方式计算，合计 **1.48×**。

| 领域 | 目录 | 换成新实现 | 保留官方 | 最好的输入 | 各种输入的中位数 |
|---|---:|---:|---:|---:|---:|
| 大整数 | 24 | 22 | 2 | 1.72× | 1.36× |
| CRC32 与 CRC64 校验和 | 2 | 2 | 0 | 1.69× | 1.56× |
| 内存、字节查找与 JSON | 22 | 22 | 0 | 3.22× | 1.37× |
| 哈希与数学函数 | 19 | 12 | 7 | 1.69× | 1.51× |
| S2、Snappy、LZ4 压缩 | 33 | 33 | 0 | 1.90× | 1.28× |
| zstd 序列解码 | 23 | 23 | 0 | 2.88× | 1.94× |
| Huffman 解码与 FSE 建表 | 18 | 18 | 0 | 2.06× | 1.59× |
| 原子操作与屏障 | 61 | 22 | 39 | 2.28× | 1.35× |
| 系统调用与运行时小函数 | 113 | 0 | 113 | — | — |
| 合计 | 315 | 154 | 161 | 2.03× | 1.48× |

154 个替换目录共记录了 1,419 组输入，其中 80 个目录在最好的输入上达到官方版本速度的两倍以上。表中倍数由 [results.csv](../results.csv) 的两列耗时直接相除后汇总，最后保留两位小数。单项耗时和倍数分别舍入，用显示的耗时复算个别倍数可能相差 0.01。多线程争用和数据超出 L2 缓存时，测速波动较大。

## 用到了哪些硬件特性

| 硬件特性 | 官方的写法 | 函数和最好的提升 |
|---|---|---|
| SVE 谓词：一条读写处理 1–32 字节的尾部 | 按长度逐位分支，或逐字节循环 | [memmove](../corpus/memmove/runtime_shared/arm64/)、[memclr](../corpus/memclr/safecopy_shared/arm64/)、[memclrNoHeapPointers](../corpus/memclrnoheappointers/golang_runtime_reading_runtime/arm64/)、[memcpy](../corpus/memcpy/safecopy_shared/arm64/) 3.4–5.3×；[maskAsm](../corpus/maskasm/websocket/arm64/)、[emitLiteral](../corpus/emitliteral/compress_s2/arm64/) 2.2–3.1× |
| SVE 比较直接置标志，每次判断 32 字节或更多 | NEON 比较后合并掩码，再搬到通用寄存器 | [Index](../corpus/index/bytealg_shared/arm64/)、[IndexString](../corpus/indexstring/bytealg_shared/arm64/) 13–25×；[IndexByte](../corpus/indexbyte/cloudflare_go/arm64/)、[IndexByteString](../corpus/indexbytestring/cloudflare_go/arm64/)、[IndexByteTwo](../corpus/indexbytetwo/fzf_algo/arm64/)、[lastIndexByteTwo](../corpus/lastindexbytetwo/fzf_algo/arm64/) 1.81–2.2×；[matchLen](../corpus/matchlen/compress_s2/arm64/)、[extendMatch](../corpus/extendmatch/snappy_shared/arm64/) 2.5–3.2× |
| SVE 一次查三个位置的哈希表，表项里存一段哈希值，多数候选不用读内存就能排除 | 每个候选位置都读出来比较 | [encodeBlockAsm*](../corpus/encodeblockasm/compress_s2/arm64/)、[encodeSnappyBlockAsm*](../corpus/encodesnappyblockasm/compress_s2/arm64/)、[calcBlockSize*](../corpus/calcblocksize/compress_s2/arm64/) 1.48–2.5×；[encodeBetterBlockAsm*](../corpus/encodebetterblockasm/compress_s2/arm64/)、[encodeSnappyBetterBlockAsm*](../corpus/encodesnappybetterblockasm/compress_s2/arm64/) 1.49–2.1× |
| CRC32CX 与 PMULL 分担校验和计算 | 单独写出每个结果，或依次合并各路校验值 | [crc32Int64BatchHash](../corpus/crc32int64batchhash/matrixone_hashtable/arm64/) 1.85×、[updateAsm](../corpus/updateasm/psiphon_tunnel_core_crc64nvme/arm64/) 1.53× |
| 每周期两条改标志的加减指令，几条进位链同时推进 | 一条进位链每周期只前进一个字 | [addVV](../corpus/addvv/big_shared/arm64/)、[subVV](../corpus/subvv/big_shared/arm64/) 1.13–1.82× |
| 整数口和 NEON 口同时干活 | 只用整数口，NEON 口空着 | [shlVU](../corpus/shlvu/big_shared/arm64/)、[shrVU](../corpus/shrvu/big_shared/arm64/)、[lshVU](../corpus/lshvu/big_shared/arm64/)、[rshVU](../corpus/rshvu/big_shared/arm64/) 1.63–1.75×；[addVW](../corpus/addvw/big_shared/arm64/)、[subVW](../corpus/subvw/big_shared/arm64/) 1.38–5.6× |
| MADD 合并乘法和下一步的加法，缩短依赖链 | 乘法和加法各算一次 | [writeBlocks](../corpus/writeblocks/xxhash_shared_98c27671/arm64/)、[Sum64](../corpus/sum64/xxhash_and_5_more/arm64/)、[update](../corpus/update/lz4_xxh32/arm64/) 1.68–1.92× |
| 查表选择编码或一次解出两个符号 | 按标记逐项分支或逐个解码 | [cvtLZ4*](../corpus/cvtlz4blockasm/compress_s2/arm64/) 2.6–2.8×；[decompress1x_4b_main_loop](../corpus/decompress1x_4b_main_loop/huff0_shared/arm64/)、[decompress4x_4b_main_loop](../corpus/decompress4x_4b_main_loop/huff0_shared/arm64/) 2.3–2.4× |
| 整数口很宽：几个互不依赖的步骤交错执行 | 一步接一步，处理器大半空着 | [sequenceDecs_decode](../corpus/sequencedecs_decode/zstd_shared/arm64/)、[sequenceDecs_decode_56](../corpus/sequencedecs_decode_56/zstd_shared/arm64/) 1.91–2.3×；[sequenceDecs_decodeSync](../corpus/sequencedecs_decodesync/zstd_shared/arm64/)、[sequenceDecs_decodeSync_safe](../corpus/sequencedecs_decodesync_safe/zstd_shared/arm64/) 2.6–3.6×；[sequenceDecs_executeSimple_amd64](../corpus/sequencedecs_executesimple_amd64/zstd_shared/arm64/)、[sequenceDecs_executeSimple_safe_amd64](../corpus/sequencedecs_executesimple_safe_amd64/zstd_shared/arm64/) 2.9–5.0×；[buildDtable_asm](../corpus/builddtable_asm/zstd_shared/arm64/) 2.4–2.6× |
| LSE2：对齐的 16 字节 LDP 就是原子读 | LDAXP 独占读，多个读者互相抢缓存行 | [loadUint128](../corpus/loaduint128/gopkg_lscq/arm64/)、[loadUint128_](../corpus/loaduint128_/vitess_atomic2/arm64/) 18× |
| LSE 原子指令，先用 PRFM 取得缓存行的写权限 | LSE 指令单独用，缓存行不由本核独占时每次要 30–56 ns | 6 个目录，例如 [andUint32](../corpus/anduint32/atomicbitops_shared/arm64/) 3.0–4.6× |
| ECV 自同步计数器 | ISB 加普通计数器 | [rdtsc](../corpus/rdtsc/main_shared/arm64/) 1.92× |

倍数取每个目录最好的输入，范围是这几个函数各目录的最小和最大值。典型输入的提升要小一些，见 [index.csv](../index.csv) 的“中位倍数”。

## 哪些输入会变慢

原定替换条件是最好倍数至少 1.05，最低倍数不低于 0.97。部分目录在其他输入上收益较大，仍采用了新汇编。其中 24 个目录的最低倍数低于 0.95，另有 9 个目录介于 0.95 和 0.97 之间。下表按未舍入的倍数选出前一组。各目录的 `notes` 记录了取舍。如果你的输入集中在这些较慢的情况，可以继续用官方版本。

| 目录 | 最慢的输入 | 倍数 | 同一目录最好的输入 |
|---|---|---:|---:|
| [IndexString/linux_ehoney](../corpus/indexstring/bytealg_shared/arm64/ehoney/) | 8 字节的子串，就在开头 | 0.61× | 13.46× |
| [IndexString/linux_biscuit](../corpus/indexstring/bytealg_shared/arm64/biscuit/) | 8 字节的子串，就在开头 | 0.62× | 25.16× |
| [Index/linux_ehoney](../corpus/index/bytealg_shared/arm64/ehoney/) | 8 字节的子串，就在开头 | 0.66× | 13.30× |
| [Index/linux_biscuit](../corpus/index/bytealg_shared/arm64/biscuit/) | 8 字节的子串，就在开头 | 0.66× | 24.87× |
| [emitRepeat](../corpus/emitrepeat/compress_s2/arm64/) | 每次都是 offset 4096、length 8 | 0.79× | 1.71× |
| [emitCopy/linux_snappy_and_huatuo](../corpus/emitcopy/shared/arm64/snappy_and_huatuo/) | 每次都是 offset 4096、length 100 | 0.84× | 1.76× |
| [emitCopy/linux_compress_s2](../corpus/emitcopy/shared/arm64/compress_s2/) | 每次都是 offset 100、length 8 | 0.85× | 1.85× |
| [emitCopyNoRepeat](../corpus/emitcopynorepeat/compress_s2/arm64/) | 每次都是 offset 4096、length 8 | 0.85× | 1.89× |
| [Lookup/linux_asm](../corpus/lookup/asm/arm64/) | 32 个键，要找的是第 1 个 | 0.87× | 1.97× |
| [compareAndSwapUint32/linux_gvisor_and_clash_legacy_safecopy](../corpus/compareandswapuint32/shared/arm64/gvisor_and_clash_legacy_safecopy/) | 没有竞争，连续成功交换 | 0.89× | 1.68× |
| [Cas/linux_ehoney](../corpus/cas/ehoney/arm64/) | 没有竞争，连续成功交换 | 0.89× | 1.64× |
| [CompareAndSwapUint32](../corpus/compareandswapuint32/atomic_shared/arm64/) | 没有竞争，连续成功交换 | 0.90× | 1.83× |
| [encodeSnappyBetterBlockAsm8B](../corpus/encodesnappybetterblockasm8b/compress_s2/arm64/) | 150 个零字节 | 0.91× | 1.90× |
| [encodeBlocks](../corpus/encodeblocks/erigon_hexutil/arm64/) | 16 字节 | 0.91× | 1.83× |
| [encodeBetterBlockAsm8B](../corpus/encodebetterblockasm8b/compress_s2/arm64/) | 150 个零字节 | 0.91× | 1.90× |
| [Cas64/linux_biscuit_and_golang_runtime_reading](../corpus/cas64/biscuit_and_golang_runtime_reading/arm64/) | 没有竞争，连续成功交换 | 0.92× | 1.70× |
| [RaceUncheckedAtomicCompareAndSwapUintptr/linux_gvisor_and_clash_legacy](../corpus/raceuncheckedatomiccompareandswapuintptr/gvisor_and_clash_legacy/arm64/) | 没有竞争，连续成功交换 | 0.92× | 1.65× |
| [encodeBlockAsm8B](../corpus/encodeblockasm8b/compress_s2/arm64/) | 150 个零字节 | 0.92× | 1.53× |
| [memclr/linux_gvisor](../corpus/memclr/safecopy_shared/arm64/gvisor/) | 允许用 DC ZVA 时清零 4 MiB | 0.92× | 4.65× |
| [CompareAndSwapUint64](../corpus/compareandswapuint64/atomic_shared/arm64/) | 没有竞争，连续成功交换 | 0.92× | 1.61× |
| [encodeSnappyBlockAsm8B](../corpus/encodesnappyblockasm8b/compress_s2/arm64/) | 150 个零字节 | 0.94× | 1.53× |
| [extendMatch](../corpus/extendmatch/snappy_shared/arm64/) | 平均匹配长度 25 字节 | 0.95× | 3.16× |
| [IndexByteString/linux_cloudflare_go](../corpus/indexbytestring/cloudflare_go/arm64/) | 空字符串 | 0.95× | 1.81× |
| [loadUint128](../corpus/loaduint128/gopkg_lscq/arm64/) | 只有一个线程在读 | 0.95× | 18.40× |

变慢的主要原因：

- `Index`、`IndexString`：子串就在开头时，官方比较一次就返回，新实现要先把向量准备好。子串在第 8 个字节时大致持平，再往后就更快。
- `emit*`：每次参数都相同时，官方的分支全部预测正确；压缩真实数据时参数不断变化，新实现更快。
- 比较并交换：新实现先读一次，值不同就直接返回，不去抢缓存行。没有竞争又一直成功时，这次读取是多余的。
- `maskAsm`：反复处理同一个不足 32 字节的缓冲区时，要等上一次带谓词的写入完成，慢约 1.7 ns。上表的测法不包含这种用法。

## 保留官方的目录

| 理由 | 目录 | 函数 |
|---|---:|---|
| 系统调用封装、取符号地址、读字段、单条浮点指令等，经代码审查判断优化空间很小 | 113 | `access`、`addrOfCompareAndSwapUint32`、`addrOfDieTrampoline`、`AddrOfGetpid`、`addrOfHobAddr`、`addrOfInitStubProcess`、`addrOfLoadUint32`、`addrOfMemclr`、`addrOfMemcpy`、`addrOfSignalHandler`、`addrOfSigsysHandler`、`AddrOfSpinLoop`、`addrOfStackTop`、`addrOfStart`、`addrOfStub`、`addrOfSwapUint32`、`addrOfSwapUint64`、`AddrOfSyscallLoop`、`AddrOfTouch`、`AddrOfTwiddleRegsFault`、`AddrOfTwiddleRegsSyscall`、`archCeil`、`archFloor`、`archTrunc`、`asmFunc`、`Ceil`、`closefd`、`closeonexec`、`connect`、`Current`、`epollcreate`、`epollcreate1`、`epollctl`、`epollwait`、`exit`×2、`exitThread`、`FloatingPointWorks`、`Floor`、`futex`×2、`g0LayoutOK`、`GetCaller`、`GetCallerSkip1`、`getFP`、`GetG`、`getG`、`getg`×2、`Getpid`、`getpid`、`getrlimit`、`gettid`、`goid`、`goidAt`、`gptr`、`madvise`×3、`mincore`、`nativecall`、`open`、`pipe`、`pipe2`、`raise`×2、`raiseproc`、`RawSyscall`×2、`RawSyscall6`、`RawSyscallNoError`、`rawSyscallNoError`、`rawVforkSyscall`×2、`read`×2、`RewindAndSetgid`、`rt_sigaction`×2、`rtsigprocmask`×2、`runtimeEnableWriteBarrier`、`sbrk0`、`sched_getaffinity`、`secretEraseRegisters`、`setitimer`×2、`setNonblock`、`sigaltstack`×3、`signalHandler`、`socket`、`Sqrt`×2、`stubCall`、`sys_clock_gettime`、`sys_exit`、`sys_getrandom`、`sys_write`、`sysMmap`、`sysMunmap`、`tgkill`、`timer_create`、`timer_delete`、`timer_settime`、`TrailingZeros64`、`Trunc`、`usleep`×2、`write`×2、`write1` |
| 写过候选，或测过可替代的指令，没有稳定快 5% 以上的写法 | 48 | `add`、`AddUint32`、`AddUint64`、`And`、`archMax`、`archMin`、`atomicTestAndSetFirstBit`、`atomicTestAndSetSecondBit`、`Full`、`LoadPointer`、`LoadUint16`、`LoadUint32`、`loadUint32`、`LoadUint64`、`Max`、`MemoryFenceReads`、`Min`、`MostSignificantOne64`、`Move`、`mulAddVWW`、`mulWW`、`Or`、`publicationBarrier`、`Read`、`Read8`、`resetNode`、`Store`、`Store64`、`Store8`、`StorepNoWB`、`StoreUint32`、`StoreUint64`、`SwapUint32`、`swapUint32`、`SwapUint64`、`swapUint64`、`Write`×2、`Write64`、`Write8`、`Xadd`×2、`Xadd64`×2、`Xchg`×2、`Xchg64`×2 |

`×2` 表示同名函数有两个目录。

## 使用

每个目录可以单独拿走：复制 `.s` 文件和不带 `_test` 的 `.go` 文件，改掉包名即可。函数签名、参数布局和栈上的约定与官方相同，可以直接换掉原项目里的同名文件。同一个包的几个目录合到一起时，重复的声明只留一份，类型用原项目里的定义。

- **CPU 特性**见各目录的 `opt.json`。154 个替换目录中，70 个无需可选特性。其余目录用到 `sve`（62）、`atomics`（17）、`uscat`（3）、`pmull`（2）、`crc32`（1）、`ecv`（1）。一个目录可以要求多种特性，920B 全部具备。
- **回退**由调用方处理。新汇编不检测 CPU 特性。在其他处理器上运行前可用 `golang.org/x/sys/cpu` 的 `cpu.ARM64.HasSVE` 等标志检查，缺少所需特性时使用官方版本。
- **SVE 向量长度**可变。62 个使用 SVE 的目录都在 920B 上测过 128 位和 256 位，在 QEMU 中测过 512、1024 和 2048 位。
- **栈**：huff0 的解码函数、FSE 建表（`buildDtable_asm`）和 zstd 的 `sequenceDecs_decodeSync*` 在栈上放表或缓冲区，每次调用要 0.9–8.2 KB 栈空间，空间不够时由 Go 自动扩栈。
- **前置条件**：写在 `decl_arm64.go` 的注释和 `opt.json` 的 `notes` 里。要特别留意 [shlVU/linux_biscuit](../corpus/shlvu/big_shared/arm64/biscuit/)：新实现从高位往低位处理，`z` 不能从下方与 `x` 重叠。
- **操作系统**：只在 Linux 上编译和运行过。

## 怎么验证的

官方代码和新实现编译进同一个测试程序，在 920B 上用同样的输入各跑一遍，结果必须相同，也要与测试里独立写的 Go 参考一致。`tools/opt.py check <目录>` 完成下面几步，全部通过才打印 `RESULT: PASS`：

1. 换 8 组随机种子运行。输入输出紧贴不可访问的内存页，越界读写会直接报错；调用前把寄存器填满随机值，漏掉的初始化也会暴露。
2. 用到 SVE 的，再以 128 位向量跑一遍。
3. 把每个基本块轮流换成陷阱指令，确认测试执行得到它。少数执行不到的在 `opt.json` 的 `survivors` 里写了原因，例如栈不够时才会执行的扩栈代码。
4. 检查反汇编：没有占用 Go 保留的寄存器，用到的可选 CPU 特性与 `cpu` 一致。
5. 绑核测速，官方与新实现轮流执行，取多轮最小值。主频偏离 2.9 GHz 时折算到 2.9 GHz。

2026-12-26 的原始验收覆盖了当时的全部目录，以下为历史记录。清理语料后未重新进行硬件验收。

- 两台 920B 上每个新实现目录换 40 组随机种子，结果全部一致。对输入敏感的目录还做了限时追加测试。
- 逐条修改新实现的机器指令，检查测试能否发现变化。未发现的只抽查了一部分，多数只影响快慢。原子操作里有几处涉及内存次序，这类测试无法检出。
- 部分不需要较新指令的目录也通过了 QEMU 的 Cortex-A53 或 A76 测试。
- 整个目录在一台 920B 上用 `go test ./corpus/...` 直接编译运行，全部通过。
- 保留的目录逐个核对，汇编正文与官方文件相同，没有重复测试。

浮点函数的结果与官方逐位相同。原子操作用多个线程对同一个字反复操作来检查，不能覆盖所有的内存次序。没有把新实现接进原项目跑它们自己的测试。

核对时发现的官方代码问题列在 [opt-defects.md](opt-defects.md)。

## 重新运行

在 arm64 Linux 上可以直接跑测试，需要 Go 1.24 或更高版本（1.24.0、1.26.10、1.27.5 都能编译，测试和测速用的是 1.26.10）。处理器缺少所需特性时，会跳过并说明缺哪一项：

```bash
go test ./corpus/extendmatch/snappy_shared/arm64
```

测速：

```bash
go test -run '^$' -bench . ./corpus/extendmatch/snappy_shared/arm64
```

完整检查用 `tools/opt.py`。它在本机交叉编译，经免密 SSH 传到测试机上运行。本机需要 Go 和 python3，测试机需要 python3 和 binutils（`nm`、`objdump`），不需要 Go。环境变量 `OPT_HOSTS` 指向一个写有登录方式的 JSON 文件，格式见 `tools/opt.py` 开头。

```bash
OPT_HOSTS=hosts.json python3 tools/opt.py check extendMatch
```

154 个替换目录中，75 个由 `csrc/` 里的 Python 脚本生成。改脚本后用 `opt.py gen <目录>` 重新生成。其余 79 个目录的汇编为手写。

原始验收时，`go vet ./...` 报出的参数名和声明等提示都来自官方原文（`upstream/` 和保留的目录）。

## 版本目录里有什么

| 文件 | 内容 |
|---|---|
| `*_arm64.s` | 汇编：新实现，或官方原文 |
| `decl_arm64.go` 或 `interface_arm64.go` | Go 声明和前置条件。[epollctl](../corpus/epollctl/ehoney/arm64/) 和两个 [RawSyscall](../corpus/rawsyscall/syscall_shared/arm64/) 版本沿用 `interface_arm64.go` |
| `opt.json` | 结论、需要的 CPU 特性、来源、做法、注意事项；保留的写理由 |
| `csrc/` | 生成汇编的脚本，手写的没有 |
| `opt_arm64_test.go` | 替换目录的测试和基准 |
| `upstream/` | 官方代码，用来对拍和测速，只有换掉的目录才有 |

测试共用的代码在 `internal/check/`，处理器测量程序是 `tools/probe.py`。

## 许可证

保留的文件和 `arm64/upstream/` 下的对照取自官方（Go 文件按 ARM64 约束命名，展开了 `#include` 的正文、统一了换行符，竞态检测专用的几个文件去掉了 `race` 编译条件），许可证以原项目为准，来源项目见 [index.csv](../index.csv)，目录里有 `LICENSE` 的一并保留。新实现的来源写在 `opt.json` 的 `source`：`written for this port` 和“为本移植编写”表示新写，其余注明了改自哪个项目。用到的上游代码和许可证见 [opt-licenses.md](opt-licenses.md)，全文在 [licenses/](../licenses/)。
