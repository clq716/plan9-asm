# 按汇编输出消除跨项目重复实现

[语料首页](../../README.md) · [正文清单](../../upstream/assemblies.csv) · [本轮正文合并](body-mapping.csv) · [累计实现映射](merged.csv) · [来源和声明](sources.json) · [附加用例](test-contexts.csv) · [定向编译](builds.csv) · [历史验证](index.html) · [统计](summary.json)

## 结果

2026-12-22，在[上轮源码去重](../dedup-20261222/README.md)的基础上，按架构、原始函数符号和实际汇编输出来比较不同项目中的实现。全部 1,080 个原函数名及 67 个已标注的指令集变体家族保留。

| 架构 | 上轮汇编正文 | 本轮合并 | 现有正文 |
|---|---:|---:|---:|
| AMD64 | 1,452 | 135 | 1,317 |
| ARM64 | 590 | 104 | 486 |
| 合计 | 2,042 | 239 | 1,803 |

本轮将 1,528 条实现记录合并为 1,348 条。其中 19 条原先已经共用整套正文，155 条在比较汇编输出后合并，6 条只有 AMD64 的来源并入对应的双端版本。单端来源仍只列入 AMD64。另有一些版本只在一个架构上重复，现共用该端的正文，保留另一端的不同实现。

## 判定依据

1. 对同架构同符号的 306 组、885 份候选，在入口目录中使用 Go 1.26.10 的 `asm -S` 解析实际头文件并展开宏。使用归档 GOOS 和目标架构，AMD64 基线为 v1。对照指令及操作数、栈帧属性、代码和数据字节、重定位符号。忽略源文件位置和 FP 参数名，保留栈偏移。
2. 对输出相同的 Linux 候选增加 `-shared` 复核。主文件含额外 GOOS 条件时，另行定义相应宏比较分支。以上均为静态汇编检查，未在这些操作系统上运行测试。
3. 两个架构独立归并。不同项目的 Go 包名、参数类型、构建标签、全局常量和参考实现仍按来源记录。同一段汇编在不同包中可以使用不同的外部数据，判断源码可移植性时还需核对原包。合并后的入口沿用代表版本的条件。
4. 仅处理跨项目重复。未依据相似度、指令条数或函数名直接删减。新索引中的汇编输出指纹覆盖同符号候选，空值表示未进入本轮比对。上轮及更早报告保留当时的路径。

| 示例 | 处理依据 |
|---|---|
| [cpuid](../../upstream/amd64/cpuid/) | 5 份源码的参数名和显式 NOSPLIT 标记存在差异。汇编器最终输出的栈属性和指令相同，保留带测试的 1 份。 |
| [getg](../../upstream/amd64_arm64/getg/) | 不同项目在默认构建时可产生相同代码，部分实现的共享构建输出不同。仅归并两种构建都一致的版本。 |
| [xgetbv](../../upstream/amd64/xgetbv/) | 一个版本另有 GOOS_nacl 分支，保留该差异。 |
| [Xadd](../../upstream/amd64_arm64/Xadd/) | 共用 AMD64 正文，保留两份不同的 ARM64 正文。 |
| [stmxcsr](../../upstream/amd64/stmxcsr/) | 两个包均来自同一 gVisor 项目，保留各自入口及实现。 |

## 核验

对照本地首次去重前的 ZIP，原 1,849 条实现对应 2,610 条架构关系。1,470 条的汇编输出逐项相同，另外 1,140 条的原文件相同。未发现原有指令变体丢失。合并前后的 ID、来源及当前位置见[对应表](merged.csv)。附加测试由 `index.json` 的 `test_contexts` 记录，按 `implementation_id` 找到正文。复制独立用例时请保留整个函数目录。

原 472 条可测记录中有 23 条与其他实现重复。8 套用例和参考代码也重复，另 15 套保留在各自函数目录的 `testdata/` 下，可在[附加测试目录](test-contexts.csv)中独立运行。已对受影响的入口和叶目录执行 103 项定向编译，AMD64 73 项和 ARM64 交叉编译 30 项全部通过。未重跑功能测试和性能基准。

当前 449 个不同实现保留[历史功能记录](implementations.csv)和[历史基准](benchmarks.csv)，其中 168 个具有双架构记录。还有 899 个实现没有测试入口。上轮原始数据仍在[历史报告](../dedup-20261222/README.md)中。

| 历史执行端 | 实现数 | 基准行数 |
|---|---:|---:|
| shanghai AMD64 | 449 | 473 |
| 920B ARM64 | 168 | 172 |

## 《Go 语言高级编程》配套示例

本地采集版本为 chai2010/advanced-go-programming-book 的 4447d098。已从第二轮移除 vector 包中的两个实现。Find 多读一个元素，SumVec 把整数位模式按浮点数相加。

下表列出该项目在第二轮语料中保留的 25 个 AMD64 实现。9 个有通过记录，16 个未接入。BinarySearch 的右侧分支未缩短查找范围，原用例已单独存放，详见[整理说明](../../upstream/直接关联测试整理.md)。

| 函数 | 包 | 既有结果 | 上游文件 |
|---|---|---|---|
| [`AsmAdd`](../../upstream/amd64/AsmAdd/) | add | 两项均通过 | `examples/ch3.x/add/add_asm_amd64.s` |
| [`AsmIf`](../../upstream/amd64/AsmIf/) | ifelse | 两项均通过 | `examples/ch3.x/ifelse/ifelse_ams_amd64.s` |
| [`AsmLoopAdd`](../../upstream/amd64/AsmLoopAdd/) | loop | 两项均通过 | `examples/ch3.x/loop/loop_asm_amd64.s` |
| [`AsmMax`](../../upstream/amd64/AsmMax/) | min | 两项均通过 | `examples/ch3.x/min/min_asm_amd64.s` |
| [`AsmMin`](../../upstream/amd64/AsmMin/) | min | 两项均通过 | `examples/ch3.x/min/min_asm_amd64.s` |
| [`AsmSumIntSlice`](../../upstream/amd64/AsmSumIntSlice/) | slice | 两项均通过 | `examples/ch3.x/slice/slice_asm_amd64.s` |
| [`AsmSumIntSliceV2`](../../upstream/amd64/AsmSumIntSliceV2/) | slice | 两项均通过 | `examples/ch3.x/slice/slice_asm_amd64.s` |
| [`Sum`](../../upstream/amd64/Sum/linux_advanced_go_programming_book_sum/) | sum | 两项均通过 | `examples/ch3.x/sum/sum_amd64.s` |
| [`Sum2`](../../upstream/amd64/Sum2/) | instr | 两项均通过 | `examples/ch3.x/instr/instr_amd64.s` |
| [`Add2`](../../upstream/amd64/Add2/) | instr | 未接入 | `examples/ch3.x/instr/instr_amd64.s` |
| [`AsmAddSlice__todo`](../../upstream/amd64/AsmAddSlice__todo/) | add | 未接入 | `examples/ch3.x/add/add_asm_amd64.s` |
| [`AsmSumInt16Slice`](../../upstream/amd64/AsmSumInt16Slice/) | slice | 未接入 | `examples/ch3.x/slice/slice_asm_amd64.s` |
| [`BSF`](../../upstream/amd64/BSF/) | instr | 未接入 | `examples/ch3.x/instr/instr_amd64.s` |
| [`BSF32`](../../upstream/amd64/BSF32/) | instr | 未接入 | `examples/ch3.x/instr/instr_amd64.s` |
| `BinarySearch` | bsearch | 未接入 | `examples/ch3.x/binary_search/binary_search_amd64.s` |
| [`CopySlice_AVX2`](../../upstream/amd64/CopySlice_AVX2/) | asmpkg | 未接入 | `examples/ch3.x/cfun/vendor/asmpkg/asmpkg_amd64.s` |
| `GetPkgInfo` | globalvar | 未接入 | `examples/ch3.x/globalvar/asm_amd64.s` |
| [`GetPkgValue`](../../upstream/amd64/GetPkgValue/) | globalvar | 未接入 | `examples/ch3.x/globalvar/asm_amd64.s` |
| [`LoopAdd`](../../upstream/amd64/LoopAdd/) | main | 未接入 | `errata/a_amd64.s` |
| `SyscallWrite_Darwin` | asmpkg | 未接入 | `examples/ch3.x/cfun/vendor/asmpkg/asmpkg_amd64.s` |
| `SyscallWrite_Linux` | asmpkg | 未接入 | `examples/ch3.x/cfun/vendor/asmpkg/asmpkg_amd64.s` |
| [`asmFunTwiceClosureAddr`](../../upstream/amd64/asmFunTwiceClosureAddr/) | main | 未接入 | `examples/ch3.6/closure-02/main_amd64.s` |
| [`asmFunTwiceClosureBody`](../../upstream/amd64/asmFunTwiceClosureBody/) | main | 未接入 | `examples/ch3.6/closure-02/main_amd64.s` |
| [`getg`](../../upstream/amd64/getg/linux_advanced_go_programming_book_main/) | main | 未接入 | `examples/ch3.8/ch3.8-4/main_amd64.s` |
| [`ptrToFunc`](../../upstream/amd64/ptrToFunc/) | main | 未接入 | `examples/ch3.6/closure-02/main_amd64.s` |
