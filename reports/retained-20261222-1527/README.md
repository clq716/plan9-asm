# 保留语料的验证记录

[语料首页](../../README.md) · [筛选 578 个实现](index.html) · [功能结果](implementations.csv) · [基准数据](benchmarks.csv) · [平台不适用](exceptions.csv) · [统计](summary.json)

2026-12-22，移除 193 个只适用于 BSD 的实现，涉及 51 个原函数名，保留同名的其他系统版本。按原始汇编文件名和构建条件核对，排除原因在 [excluded.csv](../../excluded.csv) 中标为 bsd_only。

[上轮统计](../retained-20261222-1510/README.md) 中的 596 个测试实现包含 18 个 BSD 专用版本。清理后剩余 1,849 个实现，其中 578 个具备独立测试入口，均有功能通过和基准记录。其余 1,271 个未接入。沿用 845 条历史基准数据。

| 执行端 | 保留的 Linux 实现 | 基准行数 |
|---|---:|---:|
| shanghai AMD64 | 578 | 605 |
| 920B ARM64 | 233 | 240 |

ARM64 行是双架构实现，已计入 AMD64 行。历史报告仍按各批次当时的范围保留。本次更新 pipe、pipe2 和 read 三个组的测试入口。三个组及六个独立版本在 Linux 的 AMD64 和 ARM64 下均完成依赖检查与编译，共 18 项。未重跑功能测试或性能基准。

## 《Go 语言高级编程》配套示例

本地采集版本为 chai2010/advanced-go-programming-book 的 4447d098。已从第二轮移除 vector 包中的两个实现。Find 多读一个元素，SumVec 把整数位模式按浮点数相加。

下表列出该项目在第二轮语料中保留的 25 个 AMD64 实现。9 个有通过记录，16 个未接入。BinarySearch 的右侧分支未缩短查找范围，原用例已单独存放，详见[整理说明](../../直接关联测试整理.md)。

| 函数 | 包 | 既有结果 | 上游文件 |
|---|---|---|---|
| [`AsmAdd`](../../amd64/AsmAdd/) | add | 两项均通过 | `examples/ch3.x/add/add_asm_amd64.s` |
| [`AsmIf`](../../amd64/AsmIf/) | ifelse | 两项均通过 | `examples/ch3.x/ifelse/ifelse_ams_amd64.s` |
| [`AsmLoopAdd`](../../amd64/AsmLoopAdd/) | loop | 两项均通过 | `examples/ch3.x/loop/loop_asm_amd64.s` |
| [`AsmMax`](../../amd64/AsmMax/) | min | 两项均通过 | `examples/ch3.x/min/min_asm_amd64.s` |
| [`AsmMin`](../../amd64/AsmMin/) | min | 两项均通过 | `examples/ch3.x/min/min_asm_amd64.s` |
| [`AsmSumIntSlice`](../../amd64/AsmSumIntSlice/) | slice | 两项均通过 | `examples/ch3.x/slice/slice_asm_amd64.s` |
| [`AsmSumIntSliceV2`](../../amd64/AsmSumIntSliceV2/) | slice | 两项均通过 | `examples/ch3.x/slice/slice_asm_amd64.s` |
| [`Sum`](../../amd64/Sum/linux_advanced_go_programming_book_sum/) | sum | 两项均通过 | `examples/ch3.x/sum/sum_amd64.s` |
| [`Sum2`](../../amd64/Sum2/) | instr | 两项均通过 | `examples/ch3.x/instr/instr_amd64.s` |
| [`Add2`](../../amd64/Add2/) | instr | 未接入 | `examples/ch3.x/instr/instr_amd64.s` |
| [`AsmAddSlice__todo`](../../amd64/AsmAddSlice__todo/) | add | 未接入 | `examples/ch3.x/add/add_asm_amd64.s` |
| [`AsmSumInt16Slice`](../../amd64/AsmSumInt16Slice/) | slice | 未接入 | `examples/ch3.x/slice/slice_asm_amd64.s` |
| [`BSF`](../../amd64/BSF/) | instr | 未接入 | `examples/ch3.x/instr/instr_amd64.s` |
| [`BSF32`](../../amd64/BSF32/) | instr | 未接入 | `examples/ch3.x/instr/instr_amd64.s` |
| [`BinarySearch`](../../amd64/BinarySearch/) | bsearch | 未接入 | `examples/ch3.x/binary_search/binary_search_amd64.s` |
| [`CopySlice_AVX2`](../../amd64/CopySlice_AVX2/) | asmpkg | 未接入 | `examples/ch3.x/cfun/vendor/asmpkg/asmpkg_amd64.s` |
| [`GetPkgInfo`](../../amd64/GetPkgInfo/) | globalvar | 未接入 | `examples/ch3.x/globalvar/asm_amd64.s` |
| [`GetPkgValue`](../../amd64/GetPkgValue/) | globalvar | 未接入 | `examples/ch3.x/globalvar/asm_amd64.s` |
| [`LoopAdd`](../../amd64/LoopAdd/) | main | 未接入 | `errata/a_amd64.s` |
| [`SyscallWrite_Darwin`](../../amd64/SyscallWrite_Darwin/) | asmpkg | 未接入 | `examples/ch3.x/cfun/vendor/asmpkg/asmpkg_amd64.s` |
| [`SyscallWrite_Linux`](../../amd64/SyscallWrite_Linux/) | asmpkg | 未接入 | `examples/ch3.x/cfun/vendor/asmpkg/asmpkg_amd64.s` |
| [`asmFunTwiceClosureAddr`](../../amd64/asmFunTwiceClosureAddr/) | main | 未接入 | `examples/ch3.6/closure-02/main_amd64.s` |
| [`asmFunTwiceClosureBody`](../../amd64/asmFunTwiceClosureBody/) | main | 未接入 | `examples/ch3.6/closure-02/main_amd64.s` |
| [`getg`](../../amd64/getg/linux_advanced_go_programming_book_main/) | main | 未接入 | `examples/ch3.8/ch3.8-4/main_amd64.s` |
| [`ptrToFunc`](../../amd64/ptrToFunc/) | main | 未接入 | `examples/ch3.6/closure-02/main_amd64.s` |
