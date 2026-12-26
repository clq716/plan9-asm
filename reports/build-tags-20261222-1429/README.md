# 构建标签修复与双机复测

2026-12-22 · [可筛选报告](index.html) · [17 个实现的结果](retested.csv) · [614 个实现汇总](implementations.csv) · [逐项基准](benchmarks.csv) · [例外清单](exceptions.csv) · [统计数据](summary.json)

17 个实现全部通过功能测试并产出基准。仅复测这 17 个实现，含两个双架构版本。shanghai 运行 17 个 AMD64 实现，920B 运行两个 ARM64 实现，共 19 次功能验证、19 条基准记录，无跳过。两台机器的临时目录已清理。

## 累计结果

按实现 ID 去重。双架构实现须在两个平台均通过功能测试并取得全部基准。614 个实现中，594 个适用 Linux，592 个通过，占 99.66%。仅 AMD64 的实现通过 347/349，Linux 双架构实现通过 245/245。

| 范围 | 功能通过且基准完整 | 构建失败 | 功能失败 | 平台不适用 |
|---|---:|---:|---:|---:|
| [上轮正式语料](../recheck-20261222-1416/README.md) | 575 | 17 | 2 | 20 |
| 本轮合并 | 592 | 0 | 2 | 20 |

Find 和 SumVec 未修改、未复测，保留[首轮](../remote-20261222-1311/README.md)功能失败结果。20 个未执行的实现分别适用 FreeBSD 和 NetBSD，各 10 个。

| 执行端 | Linux 适用 | 功能通过 | 有基准的实现 | 基准条数 |
|---|---:|---:|---:|---:|
| shanghai AMD64 | 594 | 592 | 594 | 621 |
| 920B ARM64 | 245 | 245 | 245 | 252 |

基准表沿用首轮 853 条和上轮原样补测 1 条，以本轮 19 条正式数据替换临时副本计时，合计 873 条。两条功能失败的计时仅供追溯，不用于性能比较。

## 本轮实测耗时

单位为 ns/op。使用 Go 1.26.10，基准固定单核，GOMAXPROCS 为 1，单次采样 300 ms。各项均为 0 B/op、0 allocs/op。未设置速度门槛，单次计时不能证明提速。

| 函数 | 来源版本 | shanghai AMD64 | 920B ARM64 |
|---|---|---:|---:|
| [`__sparseNeighbors32_AVX`](../../upstream/amd64/SparseNeighbors32/) | 单版本 | 1417 | 无此架构 |
| [`__sparseNeighbors32_AVX512`](../../upstream/amd64/SparseNeighbors32/) | 单版本 | 1227 | 无此架构 |
| [`__sparseNeighbors32_AVX512VL`](../../upstream/amd64/SparseNeighbors32/) | 单版本 | 1349 | 无此架构 |
| [`__sparseDot32Scalar_AVX`](../../upstream/amd64/__sparseDot32Scalar_AVX/) | 单版本 | 50.93 | 无此架构 |
| [`_popcntAndSliceAVX2`](../../upstream/amd64/popcntAndSlice/) | 单版本 | 207.1 | 无此架构 |
| [`popcntAndSliceAVX512`](../../upstream/amd64/popcntAndSlice/) | 单版本 | 79.09 | 无此架构 |
| [`_popcntMaskSliceAVX2`](../../upstream/amd64/popcntMaskSlice/) | 单版本 | 207.2 | 无此架构 |
| [`popcntMaskSliceAVX512`](../../upstream/amd64/popcntMaskSlice/) | 单版本 | 78.96 | 无此架构 |
| [`_popcntOrSliceAVX2`](../../upstream/amd64/popcntOrSlice/) | 单版本 | 206.9 | 无此架构 |
| [`popcntOrSliceAVX512`](../../upstream/amd64/popcntOrSlice/) | 单版本 | 79.26 | 无此架构 |
| [`_popcntSliceAVX2`](../../upstream/amd64/popcntSlice/) | 单版本 | 177.2 | 无此架构 |
| [`popcntSliceAVX512`](../../upstream/amd64/popcntSlice/) | 单版本 | 47.60 | 无此架构 |
| [`_popcntXorSliceAVX2`](../../upstream/amd64/popcntXorSlice/) | 单版本 | 207.3 | 无此架构 |
| [`popcntXorSliceAVX512`](../../upstream/amd64/popcntXorSlice/) | 单版本 | 79.22 | 无此架构 |
| [`amd64TrampolineBase`](../../upstream/amd64/amd64TrampolineBase/) | 单版本 | 0.8567 | 无此架构 |
| `PtrStaticText` | linux_golang_go | 0.9284 | 2.453 |
| [`PtrStaticText`](../../crypto/amd64_arm64/PtrStaticText/linux_tango/isolated/) | linux_tango | 0.9278 | 2.454 |

## 修复范围与原始记录

Go 在汇编入口展开 #include 时遇到片段内的构建标签，触发 misplaced //go:build comment。12 个实现涉及 14 对文件，构建条件已移至对应入口顶部，保留全部新旧标签、原指令和测试。另 5 个 popcnt AVX512 实现受同包 AVX2 影响，源码未改。

[变更明细](changes.json) 记录原始字节位置、移动前后的标签及文件摘要。两个 PtrStaticText 版本均从各自的 isolated 模块验证。测试按入口名筛选，逐项核对通过记录和计时。按架构与日志编号查阅 [shanghai 日志](amd64.jsonl) 和 [920B 日志](arm64.jsonl) 可见校验值、命令、退出状态和输出。
