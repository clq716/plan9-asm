# 官方 arm64 汇编在鲲鹏 920B 上的复核与替换

`amd64_arm64/` 收录了 484 个 x86 和 arm64 都有官方汇编的实现，整理成 452 个目录。本目录逐个回答一个问题：官方的 arm64 汇编，在鲲鹏 920B（支持 256 位 SVE 的 arm64 服务器处理器）上是不是最快的写法？

- **250 个目录（282 个实现）不是**，换成了更快的新实现，全部在 920B 上对拍、测速后才收录。
- **202 个目录（202 个实现）保留官方代码**，汇编正文与官方相同。保留不等于证明了最优，理由分三种，见“保留官方的目录”。

查某个函数用 [index.csv](index.csv)：每个实现一行，列出结论、倍数、需要的 CPU 特性、做法或保留的理由。每种输入的耗时在 [results.csv](results.csv)。写之前先把处理器测了一遍，指令延迟、执行口分工这些结论在 [hardware.md](hardware.md)。

本目录只针对 arm64，没有做任何 x86 侧的测试。

## 速度

都是在 920B 上与官方 arm64 汇编比较，倍数 = 官方耗时 ÷ 新实现耗时。每个目录测多种输入：“最好的输入”取提升最大的一种，“各种输入的中位数”取中间值，表里是各目录的中位数，只统计换掉的目录。

| 领域 | 目录 | 换成新实现 | 保留官方 | 最好的输入 | 各种输入的中位数 |
|---|---:|---:|---:|---:|---:|
| 大整数 | 34 | 32 | 2 | 1.25× | 1.18× |
| 椭圆曲线 P-256、SM2、P-384 | 37 | 21 | 16 | 1.35× | 1.28× |
| 双线性配对 BN256、SM9 | 28 | 13 | 15 | 1.12× | 1.11× |
| 同源密码 SIDH/SIKE | 18 | 15 | 3 | 1.20× | 1.19× |
| AES-GCM、POLYVAL 与 CRC64 | 15 | 15 | 0 | 2.07× | 1.43× |
| AES 分组与 CTR | 14 | 10 | 4 | 1.55× | 1.26× |
| 国密 SM3、SM4、ZUC | 11 | 10 | 1 | 9.79× | 7.33× |
| 内存、字节查找与 JSON | 23 | 23 | 0 | 3.37× | 1.34× |
| 哈希与数学函数 | 22 | 15 | 7 | 1.67× | 1.40× |
| S2、Snappy、LZ4 压缩 | 33 | 33 | 0 | 1.90× | 1.28× |
| zstd 序列解码 | 23 | 23 | 0 | 2.88× | 1.94× |
| Huffman 解码与 FSE 建表 | 18 | 18 | 0 | 2.06× | 1.59× |
| 原子操作与屏障 | 61 | 22 | 39 | 2.28× | 1.35× |
| 系统调用与运行时小函数 | 115 | 0 | 115 | — | — |
| 合计 | 452 | 250 | 202 | 1.87× | 1.35× |

换掉的目录里，有 106 个在最好的输入上快了一倍以上。

表里是交付前最后一次测速的数字。与开发时的测速相比，1,736 种输入中有 35 种的倍数相差超过 8%，主要是多线程争用和数据超出 L2 缓存的输入，这两类数字只看大概。

## 用到了哪些硬件特性

| 硬件特性 | 官方的写法 | 函数和最好的提升 |
|---|---|---|
| SVE 谓词：一条读写处理 1–32 字节的尾部 | 按长度逐位分支，或逐字节循环 | [memmove](memmove/)、[memclr](memclr/)、[memclrNoHeapPointers](memclrNoHeapPointers/)、[memcpy](memcpy/) 3.4–5.3×；[xorBytes](xorBytes/)、[maskAsm](maskAsm/)、[emitLiteral](emitLiteral/) 2.2–4.0× |
| SVE 比较直接置标志，每次判断 32 字节或更多 | NEON 比较后合并掩码，再搬到通用寄存器 | [Index](Index/)、[IndexString](IndexString/) 13–25×；[IndexByte](IndexByte/)、[IndexByteString](IndexByteString/)、[IndexByteTwo](IndexByteTwo/)、[lastIndexByteTwo](lastIndexByteTwo/) 1.81–2.2×；[matchLen](matchLen/)、[extendMatch](extendMatch/) 2.5–3.2× |
| SVE 一次查三个位置的哈希表，表项里存一段哈希值，多数候选不用读内存就能排除 | 每个候选位置都读出来比较 | [encodeBlockAsm*](encodeBlockAsm/)、[encodeSnappyBlockAsm*](encodeSnappyBlockAsm/)、[calcBlockSize*](calcBlockSize/) 1.48–2.5×；[encodeBetterBlockAsm*](encodeBetterBlockAsm/)、[encodeSnappyBetterBlockAsm*](encodeSnappyBetterBlockAsm/) 1.49–2.1× |
| SM4E、SM3、PMULL、CRC32CX 专用指令 | 用 NEON 查表模拟，或每块单独归约一次 | [encryptSm4Ecb](encryptSm4Ecb/)、[encryptSm4Xts](encryptSm4Xts/)、[decryptSm4Xts](decryptSm4Xts/)、[decryptBlocksChain](decryptBlocksChain/) 21–49×；[gcmSm4Enc](gcmSm4Enc/)、[gcmSm4Dec](gcmSm4Dec/) 15–16×；[gcmAesData](gcmAesData/)、[polyvalBlocksUpdateAsm](polyvalBlocksUpdateAsm/) 3.1–3.6×；[eia256RoundTag8](eia256RoundTag8/)、[eiaRoundTag4](eiaRoundTag4/) 1.58–1.72×；[crc32Int64BatchHash](crc32Int64BatchHash/) 1.85× |
| 每周期两条改标志的加减：几条进位链同时推进 | 一条进位链每周期只前进一个字 | [addVV](addVV/)、[subVV](subVV/) 1.13–1.82×；[addMulVVW1024](addMulVVW1024/)、[addMulVVW1536](addMulVVW1536/)、[addMulVVW2048](addMulVVW2048/) 1.12–1.20×；[p256OrdMul](p256OrdMul/)、[p256OrdSqr](p256OrdSqr/)、[gfpMul](gfpMul/)、[gfpSqr](gfpSqr/) 1.07–1.42×；[fp384Mul](fp384Mul/) 2.1× |
| 整数口和 NEON 口同时干活 | 只用整数口，NEON 口空着 | [shlVU](shlVU/)、[shrVU](shrVU/)、[lshVU](lshVU/)、[rshVU](rshVU/) 1.63–1.75×；[addVW](addVW/)、[subVW](subVW/) 1.38–5.6× |
| MADD 合并乘法和下一步的加法，缩短依赖链 | 乘法和加法各算一次 | [writeBlocks](writeBlocks/)、[Sum64](Sum64/)、[update](update/) 1.68–1.92× |
| NEON 查表（TBL）和三路异或（EOR3） | 逐项读取、逐项按掩码选择 | [p256Select](p256Select/)、[p256SelectAffine](p256SelectAffine/)、[p256SelectBase](p256SelectBase/) 1.56–3.1×；[cvtLZ4*](cvtLZ4BlockAsm/) 2.6–2.8×；[decompress1x_4b_main_loop](decompress1x_4b_main_loop/)、[decompress4x_4b_main_loop](decompress4x_4b_main_loop/) 2.3–2.4× |
| 整数口很宽：几个互不依赖的步骤交错执行 | 一步接一步，处理器大半空着 | [sequenceDecs_decode](sequenceDecs_decode/)、[sequenceDecs_decode_56](sequenceDecs_decode_56/) 1.91–2.3×；[sequenceDecs_decodeSync](sequenceDecs_decodeSync/)、[sequenceDecs_decodeSync_safe](sequenceDecs_decodeSync_safe/) 2.6–3.6×；[sequenceDecs_executeSimple_amd64](sequenceDecs_executeSimple_amd64/)、[sequenceDecs_executeSimple_safe_amd64](sequenceDecs_executeSimple_safe_amd64/) 2.9–5.0×；[buildDtable_asm](buildDtable_asm/) 2.4–2.6× |
| LSE2：对齐的 16 字节 LDP 就是原子读 | LDAXP 独占读，多个读者互相抢缓存行 | [loadUint128](loadUint128/)、[loadUint128_](loadUint128_/) 18× |
| LSE 原子指令，先用 PRFM 取得缓存行的写权限 | LSE 指令单独用，缓存行不由本核独占时每次要 30–56 ns | 6 个目录，例如 [andUint32](andUint32/) 3.0–4.6× |
| ECV 自同步计数器 | ISB 加普通计数器 | [rdtsc](rdtsc/) 1.92× |

倍数取每个目录最好的输入，范围是这几个函数各目录的最小和最大值。典型输入的提升要小一些，见 [index.csv](index.csv) 的“中位倍数”。

国密这几个函数的倍数要打折扣看：gmsm 在有 SM3、SM4 指令的 CPU 上默认走自己的另一套函数，只有关掉硬件加速时才会调用 `decryptBlocksChain`、`encryptSm4Ecb`、`encryptSm4Xts`、`decryptSm4Xts`、`gcmSm4Enc`、`gcmSm4Dec` 和 `blockMultBy4`。与 gmsm 默认用的 SM4 指令版本相比，处理 16 KiB 数据时，新的 XTS 快到 1.9 倍，GCM 快到 1.2–1.3 倍；想用上要把调用接过去，数字和说明在各目录的 `notes` 里。

## 哪些输入会变慢

替换的门槛是：最好的输入至少快 5%，没有输入慢 3% 以上。下面 25 个目录有输入慢了 5% 以上，因为其他输入的收益明显更大，仍然替换；另有 9 个目录最慢的输入慢 3%–5%。每个目录的取舍写在 `notes` 里。如果你的调用正好集中在变慢的那种输入，就继续用官方版本。

| 目录 | 最慢的输入 | 倍数 | 同一目录最好的输入 |
|---|---|---:|---:|
| [IndexString/linux_ehoney](IndexString/linux_ehoney/) | 8 字节的子串，就在开头 | 0.61× | 13.46× |
| [IndexString/linux_biscuit](IndexString/linux_biscuit/) | 8 字节的子串，就在开头 | 0.62× | 25.16× |
| [Index/linux_ehoney](Index/linux_ehoney/) | 8 字节的子串，就在开头 | 0.66× | 13.30× |
| [Index/linux_biscuit](Index/linux_biscuit/) | 8 字节的子串，就在开头 | 0.66× | 24.87× |
| [emitRepeat](emitRepeat/) | 每次都是 offset 4096、length 8 | 0.79× | 1.71× |
| [sha256Blocks](sha256Blocks/) | 128 字节 | 0.82× | 1.14× |
| [emitCopy/linux_snappy_and_huatuo](emitCopy/linux_snappy_and_huatuo/) | 每次都是 offset 4096、length 100 | 0.84× | 1.76× |
| [emitCopy/linux_compress_s2](emitCopy/linux_compress_s2/) | 每次都是 offset 100、length 8 | 0.85× | 1.85× |
| [emitCopyNoRepeat](emitCopyNoRepeat/) | 每次都是 offset 4096、length 8 | 0.85× | 1.89× |
| [Lookup/linux_asm](Lookup/linux_asm/) | 32 个键，要找的是第 1 个 | 0.87× | 1.97× |
| [compareAndSwapUint32/linux_gvisor_and_clash_legacy_safecopy](compareAndSwapUint32/linux_gvisor_and_clash_legacy_safecopy/) | 没有竞争，连续成功交换 | 0.89× | 1.68× |
| [Cas/linux_ehoney](Cas/linux_ehoney/) | 没有竞争，连续成功交换 | 0.89× | 1.64× |
| [CompareAndSwapUint32](CompareAndSwapUint32/) | 没有竞争，连续成功交换 | 0.90× | 1.83× |
| [encodeSnappyBetterBlockAsm8B](encodeSnappyBetterBlockAsm8B/) | 150 个零字节 | 0.91× | 1.90× |
| [encodeBlocks](encodeBlocks/) | 16 字节 | 0.91× | 1.83× |
| [encodeBetterBlockAsm8B](encodeBetterBlockAsm8B/) | 150 个零字节 | 0.91× | 1.90× |
| [Cas64/linux_biscuit_and_golang_runtime_reading](Cas64/linux_biscuit_and_golang_runtime_reading/) | 没有竞争，连续成功交换 | 0.92× | 1.70× |
| [RaceUncheckedAtomicCompareAndSwapUintptr/linux_gvisor_and_clash_legacy](RaceUncheckedAtomicCompareAndSwapUintptr/linux_gvisor_and_clash_legacy/) | 没有竞争，连续成功交换 | 0.92× | 1.65× |
| [encodeBlockAsm8B](encodeBlockAsm8B/) | 150 个零字节 | 0.92× | 1.53× |
| [memclr/linux_gvisor](memclr/linux_gvisor/) | 允许用 DC ZVA 时清零 4 MiB | 0.92× | 4.65× |
| [CompareAndSwapUint64](CompareAndSwapUint64/) | 没有竞争，连续成功交换 | 0.92× | 1.61× |
| [encodeSnappyBlockAsm8B](encodeSnappyBlockAsm8B/) | 150 个零字节 | 0.94× | 1.53× |
| [extendMatch](extendMatch/) | 平均匹配长度 25 字节 | 0.95× | 3.16× |
| [IndexByteString/linux_cloudflare_go](IndexByteString/linux_cloudflare_go/) | 空字符串 | 0.95× | 1.81× |
| [loadUint128](loadUint128/) | 只有一个线程在读 | 0.95× | 18.40× |

变慢的主要原因：

- `Index`、`IndexString`：子串就在开头时，官方比较一次就返回，新实现要先把向量准备好。子串在第 8 个字节时大致持平，再往后就更快。
- `emit*`：每次参数都相同时，官方的分支全部预测正确；压缩真实数据时参数不断变化，新实现更快。
- 比较并交换：新实现先读一次，值不同就直接返回，不去抢缓存行。没有竞争又一直成功时，这次读取是多余的。
- `maskAsm`：反复处理同一个不足 32 字节的缓冲区时，要等上一次带谓词的写入完成，慢约 1.7 ns。上表的测法不包含这种用法。

## 保留官方的目录

| 理由 | 目录 | 函数 |
|---|---:|---|
| 看代码就能判断没有可优化的计算：系统调用封装、取符号地址、读一个字段、单条浮点指令、几条指令的小函数 | 119 | `access`、`addrOfCompareAndSwapUint32`、`addrOfDieTrampoline`、`AddrOfGetpid`、`addrOfHobAddr`、`addrOfInitStubProcess`、`addrOfLoadUint32`、`addrOfMemclr`、`addrOfMemcpy`、`addrOfSignalHandler`、`addrOfSigsysHandler`、`AddrOfSpinLoop`、`addrOfStackTop`、`addrOfStart`、`addrOfStub`、`addrOfSwapUint32`、`addrOfSwapUint64`、`AddrOfSyscallLoop`、`AddrOfTouch`、`AddrOfTwiddleRegsFault`、`AddrOfTwiddleRegsSyscall`、`archCeil`、`archFloor`、`archTrunc`、`asmFunc`、`Ceil`、`closefd`、`closeonexec`、`connect`、`Current`、`epollcreate`、`epollcreate1`、`epollctl`、`epollwait`、`exit`×2、`exitThread`、`FloatingPointWorks`、`Floor`、`fp384Cmov`、`futex`×2、`g0LayoutOK`、`GetCaller`、`GetCallerSkip1`、`getFP`、`GetG`、`getG`、`getg`×2、`Getpid`、`getpid`、`getrlimit`、`gettid`、`goid`、`goidAt`、`gptr`、`madvise`×3、`mincore`、`nativecall`、`open`、`p256BigToLittle`×3、`pipe`、`pipe2`、`PtrStaticData`、`PtrStaticText`、`raise`×2、`raiseproc`、`RawSyscall`×2、`RawSyscall6`、`RawSyscallNoError`、`rawSyscallNoError`、`rawVforkSyscall`×2、`read`×2、`RewindAndSetgid`、`rt_sigaction`×2、`rtsigprocmask`×2、`runtimeEnableWriteBarrier`、`sbrk0`、`sched_getaffinity`、`secretEraseRegisters`、`setitimer`×2、`setNonblock`、`sigaltstack`×3、`signalHandler`、`socket`、`Sqrt`×2、`stubCall`、`sys_clock_gettime`、`sys_exit`、`sys_getrandom`、`sys_write`、`sysMmap`、`sysMunmap`、`tgkill`、`timer_create`、`timer_delete`、`timer_settime`、`TrailingZeros64`、`Trunc`、`usleep`×2、`write`×2、`write1` |
| 写过候选，或测过可替代的指令，没有稳定快 5% 以上的写法 | 63 | `add`、`AddUint32`、`AddUint64`、`adlP503`、`adlP751`、`And`、`archMax`、`archMin`、`atomicTestAndSetFirstBit`、`atomicTestAndSetSecondBit`、`copyResultsBy4`、`cswapP751`、`curvePointMovCond`、`decryptBlockAsm`×2、`encryptBlockAsm`×2、`Full`、`gfp12Copy`、`gfP12MovCond`、`gfp6Copy`、`gfpCopy`、`gfpMarshal`、`LoadPointer`、`LoadUint16`、`LoadUint32`、`loadUint32`、`LoadUint64`、`Max`、`MemoryFenceReads`、`Min`、`MostSignificantOne64`、`Move`、`mulAddVWW`、`mulWW`、`Or`、`publicationBarrier`、`Read`、`Read8`、`resetNode`、`Store`、`Store64`、`Store8`、`StorepNoWB`、`StoreUint32`、`StoreUint64`、`SwapUint32`、`swapUint32`、`SwapUint64`、`swapUint64`、`twistPointMovCond`、`Write`×2、`Write64`、`Write8`、`Xadd`×2、`Xadd64`×2、`Xchg`×2、`Xchg64`×2 |
| 只量了官方的耗时，没有写候选。按指令数估计余地不大，但没有证实 | 20 | `fp384Add`、`fp384Neg`、`fp384Sub`、`gfpAdd`×3、`gfpDouble`、`gfpNeg`×3、`gfpTriple`、`p256FromMont`×4、`p256NegCond`×4、`p256OrdReduce` |

`×2` 表示同名函数有两个目录。最后一类都是只有几纳秒的模运算小函数，可能还有提升空间。

## 使用

每个目录可以单独拿走：复制 `.s` 文件和不带 `_test` 的 `.go` 文件，改掉包名即可。函数签名、参数布局和栈上的约定与官方相同，可以直接换掉原项目里的同名文件。同一个包的几个目录合到一起时，重复的声明只留一份，类型用原项目里的定义。

- **CPU 特性**：`opt.json` 的 `cpu` 列出需要的可选特性，名字与 `/proc/cpuinfo` 相同；125 个目录的列表为空，ARMv8.0 就能运行。其余的是：`sve`（69）、`pmull`（20）、`sha3`（20）、`aes`（19）、`atomics`（17）、`sm4`（6）、`uscat`（3）、`sm3`（1）、`crc32`（1）、`ecv`（1）、`sha1`（1）、`sha2`（1），括号里是目录数。920B 全部具备。
- **没有回退**：除下一条的几个函数外，汇编里不检测 CPU，也去掉了官方原有的回退分支。要在别的处理器上运行，调用前自己检测（例如 `golang.org/x/sys/cpu` 的 `cpu.ARM64.HasSVE`），不满足时用官方版本。
- **自带检测的**：`blockMultBy4`、`encryptSm4Ecb`、`encryptSm4Xts`、`decryptSm4Xts`、`gcmSm4Enc`、`gcmSm4Dec` 会读取内核提供的特性位，没有 SM3 或 SM4 指令时执行官方代码。
- **SVE 向量长度**：69 个目录用到 SVE，都不依赖向量长度。128 位和 256 位在 920B 上实测，512、1024、2048 位在 QEMU 里跑过同样的测试。
- **栈**：huff0 的解码函数、FSE 建表（`buildDtable_asm`）和 zstd 的 `sequenceDecs_decodeSync*` 在栈上放表或缓冲区，每次调用要 0.9–8.2 KB 栈空间，空间不够时由 Go 自动扩栈。
- **前置条件**：写在 `decl_arm64.go` 的注释和 `opt.json` 的 `notes` 里。要特别留意 [shlVU/linux_biscuit](shlVU/linux_biscuit/)：新实现从高位往低位处理，`z` 不能从下方与 `x` 重叠。
- **操作系统**：只在 Linux 上编译和运行过。

## 怎么验证的

官方代码和新实现编译进同一个测试程序，在 920B 上用同样的输入各跑一遍，结果必须相同，也要与测试里独立写的 Go 参考一致。`tools/opt.py check <目录>` 完成下面几步，全部通过才打印 `RESULT: PASS`：

1. 换 8 组随机种子运行。输入输出紧贴不可访问的内存页，越界读写会直接报错；调用前把寄存器填满随机值，漏掉的初始化也会暴露。
2. 用到 SVE 的，再以 128 位向量跑一遍。
3. 把每个基本块轮流换成陷阱指令，确认测试执行得到它。少数执行不到的在 `opt.json` 的 `survivors` 里写了原因，例如栈不够时才会执行的扩栈代码。
4. 检查反汇编：没有占用 Go 保留的寄存器，用到的可选 CPU 特性与 `cpu` 一致。
5. 绑核测速，官方与新实现轮流执行，取多轮最小值。主频偏离 2.9 GHz 时折算到 2.9 GHz。

交付前对全部目录又做了一次验收（2026-12-26）：

- 两台 920B 上每个目录换 40 组随机种子，结果全部一致。对输入敏感的 228 个目录（大整数、加解密、哈希、内存、压缩和解压）又限时多跑了一批，每个目录至少 58 组，中位数 942 组。
- 逐条修改新实现的机器指令（换成空操作、改寄存器、反转分支条件），共试了 62,617 处，99.0% 被测试发现。没被发现的只抽查了一部分：大多只影响快慢，例如走了另一条等价的路径；原子操作里有几处是去掉了保证内存次序的指令，这类测试看不出来。
- 156 个没有用到 SVE、SHA-3、SM4 这类较新指令的目录，在 QEMU 的 Cortex-A53 或 A76 型号上也通过了测试，较老的处理器可以用。
- 整个目录在一台 920B 上用 `go test ./...` 直接编译运行，全部通过。
- 保留的目录逐个核对，汇编正文与官方文件相同，没有重复测试。

浮点函数的结果与官方逐位相同。原子操作用多个线程对同一个字反复操作来检查，不能覆盖所有的内存次序。没有把新实现接进原项目跑它们自己的测试。

核对时发现的官方代码问题列在 [upstream-defects.md](upstream-defects.md)。

## 重新运行

在 arm64 Linux 上可以直接跑测试，需要 Go 1.24 或更高版本（1.24.0、1.26.10、1.27.5 都能编译，测试和测速用的是 1.26.10）。处理器缺少所需特性时，会跳过并说明缺哪一项：

```bash
cd amd64_arm64_opt && go test ./extendMatch
```

测速：

```bash
cd amd64_arm64_opt && go test -run '^$' -bench . ./extendMatch
```

完整检查用 `tools/opt.py`。它在本机交叉编译，经免密 SSH 传到测试机上运行。本机需要 Go 和 python3，测试机需要 python3 和 binutils（`nm`、`objdump`），不需要 Go。环境变量 `OPT_HOSTS` 指向一个写有登录方式的 JSON 文件，格式见 `tools/opt.py` 开头。

```bash
OPT_HOSTS=hosts.json python3 amd64_arm64_opt/tools/opt.py check extendMatch
```

151 个目录的汇编由 `csrc/` 里的 Python 脚本生成，改脚本后用 `opt.py gen <目录>` 重新生成；其余 99 个是手写的。

`go vet ./...` 会报 41 条参数名、声明之类的提示，都出在官方原文里（`upstream/` 和保留的目录），新实现没有。

## 目录里有什么

| 文件 | 内容 |
|---|---|
| `*_arm64.s` | 汇编：新实现，或官方原文 |
| `decl_arm64.go` | Go 声明和前置条件 |
| `opt.json` | 结论、需要的 CPU 特性、来源、做法、注意事项；保留的写理由 |
| `csrc/` | 生成汇编的脚本，手写的没有 |
| `opt_arm64_test.go` | 测试和基准 |
| `upstream/` | 官方代码，用来对拍和测速，只有换掉的目录才有 |

测试共用的代码在 `internal/check/`，处理器测量程序是 `tools/probe.py`。

## 许可证

保留的文件和 `upstream/` 里的是官方原文（只展开了 `#include` 的正文、统一了换行符，竞态检测专用的几个文件去掉了 `race` 编译条件），许可证以原项目为准，来源项目见 [index.csv](index.csv)，目录里有 `LICENSE` 的一并保留。新实现的来源写在 `opt.json` 的 `source`：`written for this port` 和“为本移植编写”表示新写，其余注明了改自哪个项目。用到的上游代码和许可证见 [THIRD_PARTY.md](THIRD_PARTY.md)，全文在 [licenses/](licenses/)。
