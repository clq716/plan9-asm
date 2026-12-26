# 按架构去重与测试记录

[语料首页](../../README.md) · [唯一正文](../../upstream/assemblies.csv) · [合并明细](merged.csv) · [原始信息](sources.json) · [定向编译](builds.csv) · [历史验证筛选](index.html) · [功能结果](implementations.csv) · [基准](benchmarks.csv) · [统计](summary.json)

2026-12-22，按架构检查单函数汇编及递归引用的头文件。去重后保留 1,080 个原函数名、1,528 条实现记录、2,042 份主汇编正文。入口、构建条件、原有辅助汇编及测试文件不计为正文。

| 架构 | 原主文件 | 逐字节重复 | 仅规范化后重复 | 保留正文 |
|---|---:|---:|---:|---:|
| AMD64 | 1,849 | 126 | 271 | 1,452 |
| ARM64 | 729 | 53 | 86 | 590 |
| 合计 | 2,578 | 179 | 357 | 2,042 |

## 实现与正文的区别

同一函数、平台、索引标签、Go 签名及配对符号下，先合并主汇编和引用头文件逐字节一致的 75 组，减去 79 条。再忽略注释、空白和构建标签写法，额外合并 211 条。两步共涉及 222 组，合计 290 条。另有 31 条单端记录的 AMD64 正文与已有双端记录一致，合并到相应的双端目录。原单端项目只计为 AMD64 来源。

逐架构比较保留引号内文本、指令边界、宏及其参数、操作数、标签、数据、预处理分支和递归头文件内容。不同架构独立计数。不同架构的正文不互相替代。一个架构相同、另一架构不同，或声明与标签不同的实现可以共享一个正文文件。原有 32 条 ARM64 共享引用没有计入本轮减少数。

[合并表](merged.csv) 的本步对应 ID 记录直接合并对象，保留 ID 指向最终目录。原项目、原包、Go 声明、构建条件、原始文件摘要、许可证和测试位置见[来源记录](sources.json)。版本目录使用保留项目的名称。原始签名中同名的外部类型、全局常量及数据仍以所属项目为准，正文相同不代表包可互换。

## 浏览和构建

- [initialize](../../crypto/amd64/initialize/README.md) 保留 AVX2、SSE4 各一份。[addMulVVW](../../upstream/amd64_arm64/addMulVVW/README.md) 保留 AMD64、ARM64 各一份。[Xadd](../../upstream/amd64_arm64/Xadd/README.md) 保留一份 AMD64 正文和两份不同的 ARM64 正文。
- [正文清单](../../upstream/assemblies.csv) 每行一份正文。不同入口通过相对路径引用共用正文。汇编入口仍在各版本原位置，保留该版本构建条件。需要拆出标签时，原文件名的正文放在版本下的 `body/`。头文件按入口目录和 Go 工具链的 include 目录查找。
- 在完整函数目录树中构建，单独复制一个来源子目录可能缺少其他版本提供的共享正文。只取一个版本时，按索引同时带上引用路径、头文件及 Go 入口。切换原项目时核对来源记录。比如 `!purego` 与 `!noasm` 在自定义标签下有区别，合并后默认采用保留包的标签。
- 第一轮 `archive/` 未随本语料提供。原始路径保留用于溯源。原项目配对信息以来源记录为准。

## 验证范围

检查所有 1,849 条原始实现的 2,610 条架构关联，逐项核对正文、依赖和路径。检查 472 个保留实现的测试入口。106 个已合并的测试记录均对应保留的可测实现，未发现独有测试向量或基准尺寸丢失。采用 Go 1.26.10 在 Linux AMD64 上对受影响的测试目录执行定向编译，AMD64 179 项、ARM64 交叉编译 65 项全部通过。需要 race 的两个 AMD64 入口按原条件加 `-race`。未重新执行功能或性能测试。

按保留 ID 从[上次双机记录](../retained-20261222-1527/README.md)中筛选 472 条历史通过记录，含 180 条双架构记录。另有 1,056 条尚无测试入口。历史报告继续保留原批次路径与数据。

| 历史执行端 | 有功能及基准记录的实现 | 基准行数 |
|---|---:|---:|
| shanghai AMD64 | 472 | 496 |
| 920B ARM64 | 180 | 184 |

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
