# 保留语料的验证记录

[语料首页](../../README.md) · [筛选 612 个实现](index.html) · [功能结果](implementations.csv) · [基准数据](benchmarks.csv) · [平台不适用](exceptions.csv) · [统计](summary.json)

2026-12-22，按实现 ID 从[上次双机结果](../build-tags-20261222-1429/README.md) 中剔除 Find 和 SumVec 及其两条计时。历史记录仍为 614 个实现，包含这两项失败。本次只更新范围，未改动其余实现或重新测试。

保留 2,237 个实现，612 个具备功能测试和性能基准入口。592 个适用于 Linux，均有功能通过与基准记录，其中 245 个在 AMD64 与 ARM64 上都验证过。另 20 个仅适用 BSD，1,625 个未接入独立测试。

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
