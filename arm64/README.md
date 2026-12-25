# amd64 汇编函数的 arm64 实现

`amd64/` 收录的 705 个汇编实现只有 x86 版本。本目录给其中 653 个写了 arm64 汇编，分布在 573 个目录，按鲲鹏 920B（支持 256 位 SVE 的 arm64 服务器处理器）优化。其余 52 个离开 x86 没有意义（例如 CPUID 和 AVX 状态检测），没有移植，逐条原因见 [not-ported.csv](not-ported.csv)。

按函数查找用 [index.csv](index.csv)：每个 amd64 实现一行，列出对应的 arm64 目录和函数、需要的 CPU 特性、相对纯 Go 的倍数、来源和差别说明。`运算` 一列相同的，做的是同一种计算。

全部目录都在 920B 上验证过：同一份测试先在 x86 上跑原汇编并记录结果，再在 920B 上回放比较。做法见“怎么验证的”。

## 速度

在 920B 上与纯 Go 比较。每个目录取提升最大的那种输入，再按领域取中位数；没有纯 Go 对照的目录不计入。最后一列是去掉最低和最高各 10% 的目录后的范围。

| 领域 | 目录 | 提升中位数 | 中间 80% 的目录 |
|---|---:|---:|---|
| Parquet 编码与统计 | 89 | 5.8× | 2.2–17.4× |
| 大整数与椭圆曲线 | 87 | 1.5× | 1.2–2.4× |
| 后量子密码与 Keccak | 71 | 11.0× | 3.5–20.3× |
| 哈希与对称密码 | 47 | 3.4× | 1.5–8.6× |
| 非密码哈希与校验和 | 24 | 1.7× | 1.2–5.1× |
| 数值计算 | 77 | 5.1× | 1.7–18.3× |
| 字节、位图与 JSON | 83 | 6.4× | 2.6–21.8× |
| 压缩与图像 | 52 | 4.4× | 2.4–15.2× |
| 运行时与小函数 | 43 | 1.0× | 0.4–6.5× |
| 合计 | 573 | 4.0× | 1.4–16.4× |

每种输入的耗时见 [results.csv](results.csv)。其中 x86 一列是原汇编在一台支持 AVX-512 的 x86 服务器上的耗时，两种机器不同，只作参考。

有 30 个目录在测过的输入上最多只比纯 Go 快 5%，或者更慢。多数是只有几条指令的函数，编译器能把同样的 Go 代码内联，汇编却要多一次调用。能直接写 Go 就不必用它们（括号里是提升最大的那种输入的倍数）：

[Add2](Add2/)（0.98×）、[AsmAdd](AsmAdd/)（0.98×）、[AsmAddSlice__todo](AsmAddSlice__todo/)（0.13×）、[AsmIf](AsmIf/)（0.71×）、[AsmLoopAdd](AsmLoopAdd/)（0.97×）、[AsmMax](AsmMax/)（0.59×）、[AsmMin](AsmMin/)（0.59×）、[BSF](BSF/)（0.76×）、[BSF32](BSF32/)（0.77×）、[GetPkgValue](GetPkgValue/)（1.00×）、[MatchMetadata](MatchMetadata/)（0.80×）、[Store64](Store64/)（0.41×）、[Sum/linux_advanced_go_programming_book_sum](Sum/linux_advanced_go_programming_book_sum/)（0.97×）、[add/linux_scion_hub](add/linux_scion_hub/)（0.97×）、[adlP434/linux_circl](adlP434/linux_circl/)（0.99×）、[archHypot/linux_golang_go](archHypot/linux_golang_go/)（0.81×）、[asmFunTwiceClosureBody](asmFunTwiceClosureBody/)（1.00×）、[divmod](divmod/)（0.75×）、[finalize/linux_psiphon_tunnel_core](finalize/linux_psiphon_tunnel_core/)（0.82×）、[finalize_structurals](finalize_structurals/)（0.63×）、[lzcnt](lzcnt/)（0.81×）、[mul128](mul128/)（0.79×）、[mul512Amd64/linux_circl](mul512Amd64/linux_circl/)（0.91×）、[ptrToFunc](ptrToFunc/)（0.21×）、[storeRelease](storeRelease/)（0.39×）、[sulP434/linux_circl](sulP434/linux_circl/)（1.02×）、[sysMmap/linux_biscuit/standalone](sysMmap/linux_biscuit/standalone/)（1.00×）、[sysMunmap/linux_biscuit/standalone](sysMunmap/linux_biscuit/standalone/)（1.01×）、[sysSigaction/standalone](sysSigaction/standalone/)（1.02×）、[v2Sqrt](v2Sqrt/)（0.82×）。

另有 179 个目录在部分输入上比纯 Go 慢 5% 以上，多数是只有几个元素的短输入。每个目录最慢时的倍数见 [index.csv](index.csv) 的“相对纯 Go 最低倍数”。

2 个目录没有纯 Go 版本，只与标准库里作用相近的函数比较（倍数取提升最大的输入，小于 1 表示更慢）：[Copy](Copy/)（0.93×）、[GetTSCStart/linux_svr_info](GetTSCStart/linux_svr_info/)（1.56×）。

13 个目录没有可比的纯 Go 写法（例如内存屏障、读取 g 指针、取函数地址），没有倍数，results.csv 里只有自身耗时：[Lfence](Lfence/)、[Mfence](Mfence/)、[Sfence](Sfence/)、[addrOfSpinning/linux_clash_legacy](addrOfSpinning/linux_clash_legacy/)、[addrOfSpinning/linux_yaklang](addrOfSpinning/linux_yaklang/)、[afterGoFunctionCallEntrypoint](afterGoFunctionCallEntrypoint/)、[asmFunTwiceClosureAddr](asmFunTwiceClosureAddr/)、[cpuArchLevel](cpuArchLevel/)、[entrypoint](entrypoint/)、[getg/linux_advanced_go_programming_book_main](getg/linux_advanced_go_programming_book_main/)、[getg/linux_eggos_kernel](getg/linux_eggos_kernel/)、[lfence/linux_atmanos](lfence/linux_atmanos/)、[testSPWrite](testSPWrite/)。

## 使用

每个目录可以单独拿走：复制其中的 `.s` 文件和不带 `_test` 的 `.go` 文件，改掉包名即可。许可证也要一并带上：目录里有 `LICENSE` 的直接复制；没有、但文件头提到 LICENSE 的，全文在 [licenses/](licenses/)。

- **函数名**：原名带 x86 指令集的，换成 NEON 或 SVE，或者去掉，例如 `AddAVX32` 变成 `AddSVE32`，`mulADX` 变成 `mul`。同一目录里原有的多个指令集版本合成一个。把同一个包的几个目录合到一起时，重复的声明只留一份，类型改用原项目里的定义。
- **前置条件**：写在 `decl_arm64.go` 的英文注释里，包括允许的长度、能否重叠、NaN 怎么处理。
- **CPU 特性**：`port.json` 的 `cpu` 列出需要的可选特性，名字与 `/proc/cpuinfo` 相同。有 361 个目录的列表为空，ARMv8.0 就能运行；其余的在调用前要自己检测（例如用 `golang.org/x/sys/cpu` 的 `cpu.ARM64.HasSVE`），汇编里没有检测。
- **SVE 向量长度**：170 个目录用到 SVE，都在 128 位和 256 位向量上实测过，512 到 2048 位在 QEMU 里跑过同样的测试。
- **操作系统**：只在 Linux 上运行过。Linux、macOS 和 Windows 的 arm64 都能编译，汇编不使用平台寄存器 R18。[sysMmap](sysMmap/linux_biscuit/standalone/)、[sysMunmap](sysMunmap/linux_biscuit/standalone/)、[sysSigaction](sysSigaction/standalone/) 直接发起 Linux 系统调用，[cpuArchLevel](cpuArchLevel/) 依赖 Linux 内核提供的 ID 寄存器读取，这四个加了构建约束，只能用于 Linux。

## 与 amd64 原版的差别

差别写在每个目录 `port.json` 的 `notes` 里，常见的有四类：

- 原版会读写切片以外的几个字节，arm64 版本不会。少数函数仍要求输出多留空间，与原版一样写在声明的注释里，例如 [decodeHuffmanAsmArchV3](decodeHuffmanAsmArchV3/)。
- 浮点求和与点积的分组方式不同，还用了融合乘加，末位可能不一样，测试按误差界判断。逐元素运算逐位一致，只有 NaN 的符号和载荷可能不同。
- 原版有错的地方按正确语义实现，个别照原版保留的在 `notes` 里写明。发现的上游问题列在 [upstream-defects.md](upstream-defects.md)。
- 原版在 NaN、负零等输入上各条路径结果不一致的，选用文档写明的语义。

## 怎么验证的

`tools/port.py check <目录>` 完成下面几步，全部通过才打印 `RESULT: PASS`：

1. 在 x86 上跑原汇编的每条分派路径，结果必须互相一致，也与独立的 Go 参考一致，然后写入 `testdata/`。再给原汇编的每个基本块轮流放上断点，确认测试执行得到它；执行不到的，在 `port.json` 的 `amd64_not_executed` 里说明原因。
2. 在 920B 上生成同样的输入，结果与记录逐条比较。输入输出紧贴不可访问的内存页，越界读写会直接报错。用到 SVE 的再以 128 位向量跑一遍。
3. 逐条修改编译好的 arm64 汇编：先换成陷阱，确认每条指令都执行过；再换成空操作、改寄存器、反转分支条件，看测试能否发现。没被发现的改动必须逐条说明原因，写在 `port.json` 的 `survivors`。
4. 检查反汇编：没有占用 Go 保留的寄存器；用到的可选 CPU 特性记到 `cpu` 里。
5. 绑核测速，与纯 Go、标准库或已有的 arm64 汇编轮流执行，取多轮最小值。主频偏离 2.9 GHz 时，耗时折算到 2.9 GHz。

另外做了三项检查：

- **换随机输入**：`tools/port.py soak` 换随机种子在两台机器上各跑一遍，每个目录至少 60 组，结果全部一致。
- **CPU 特性**：在 QEMU 里换成只具备 `cpu` 所列特性的处理器型号回放，确认没有漏写。
- **上游项目**：把 571 个目录的函数接进 70 个上游项目，在 920B 上跑了项目自带的测试。不能整体构建的项目（例如内核），取出相关的包或按它的调用代码写最小调用；与别的项目代码相同的几处没有重复运行。其中 48 个目录的函数，从上游的公开接口走不到，由测试直接调用。没有接过的是 [mixBlocksSSE2/linux_goku_lite](mixBlocksSSE2/linux_goku_lite/)、[xorBlocksSSE2/linux_goku_lite](xorBlocksSSE2/linux_goku_lite/)。在公开接口上测了 331 项，相对纯 Go 构建的倍数中位数是 2.3×。各项目的结果和接入时要注意的地方见 [integration.md](integration.md)。

## 重新运行

在 arm64 Linux 上可以直接跑测试，与已记录的结果比较，需要 Go 1.24 或更高版本。处理器缺少所需特性时，测试会跳过并说明缺哪一项：

```bash
cd arm64 && go test ./Count
```

在 amd64 上不能直接对本目录运行 `go vet` 或 `go test`：测试要和 `amd64/` 里的原包一起编译，由 `tools/port.py` 完成。检查全部目录用 `go vet ./...`，不要用 `go build ./...`，因为有七个目录是没有 `main` 函数的 `package main`。

重新记录或重做全部检查用 `tools/port.py`。它通过免密 SSH 把源码传到测试机上编译运行，需要：

- 一台 x86（至少 4 核；要跑全原版的所有路径，还得支持 AVX-512（含 VBMI2、VNNI、VPOPCNTDQ）和 SHA-NI）和一台 arm64（至少 8 核），都是 Linux，装有 Go 1.24 或更高版本、python3、binutils（`nm`、`objdump`）和 `taskset`。
- 环境变量 `PORT_HOSTS` 指向一个写有登录方式的 JSON 文件，格式见 `tools/port.py` 开头，其中 `work` 是测试机上的工作目录，会自动创建。

```bash
PORT_HOSTS=hosts.json python3 arm64/tools/port.py check Count
```

汇编的来历看 `port.json` 的 `gen`：

- 有 `c` 的，由 clang 编译 `csrc/` 里的 C，再用 `c2plan9.py` 转成 Plan 9 汇编；
- 有 `cmd` 的，由 `csrc/` 里的 Python 或 Go 脚本生成；
- 为空的是手写。

`port.py gen <目录>` 重新生成，要用环境变量 `C2PLAN9` 指出 `c2plan9.py` 的路径。这个脚本不在本仓库，出自 Go 源码迁移 Skill（提交 032e29a9）。现有的 `.s` 用 clang 21 生成，重跑全部生成步骤，结果与目录里的文件完全一致。`check` 和 `bench` 发现 `csrc/` 里的文件比 `.s` 新时，会先重新生成，也就需要 clang 和 `C2PLAN9`；刚克隆的仓库文件时间不定，可能遇到。

## 目录里有什么

| 文件 | 内容 |
|---|---|
| `*_arm64.s` | 汇编 |
| `decl_arm64.go` | Go 声明和前置条件，有的还有一层很薄的 Go 包装 |
| `csrc/` | 生成汇编的 C 源码或脚本，手写的没有 |
| `port.json` | 对应的 amd64 实现、CPU 特性、来源、差别说明 |
| `port_test.go` | 测试和基准，两种架构共用；有的目录另有 `ref_test.go` 等文件放 Go 参考实现 |
| `impl_amd64_test.go`、`impl_arm64_test.go` | 两种架构各自要测的函数 |
| `testdata/*.golden` | x86 上记录的结果摘要 |
| `upstream/` | 上游已有的 arm64 汇编，只用于测速比较 |

测试共用的代码在 `internal/golden/`。

## 许可证

每个目录的 `port.json` 在 `source` 里写明来源，`written for this port` 表示为本仓库新写。原项目是 GPL、AGPL、LGPL 或 FSL 的，只按语义重写，没有翻译代码。用到哪些上游项目的代码、各是什么许可证、在哪些目录，见 [THIRD_PARTY.md](THIRD_PARTY.md)，许可证全文在 [licenses/](licenses/)。
