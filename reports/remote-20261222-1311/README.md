# 614 个 Plan 9 汇编实现的双机测试

2026-12-22 · Linux · Go 1.26.10 · [可筛选报告](index.html) · [全部实现](implementations.csv) · [未通过及不适用](exceptions.csv) · [逐项基准](benchmarks.csv) · [统计和机器信息](summary.json) · [原始证据](evidence.tar.gz)

## 首轮结果

按实现 ID 去重。仅 AMD64 的实现只计 shanghai，双架构实现须在两台机器均通过功能测试并产出该实现的所有基准数据。614 个实现中，574 个满足上述条件，占 Linux 适用范围的 96.63%。另有 18 个构建失败，2 个功能断言失败，20 个平台不适用。

| 平台 | 适用实现 | 两项均完成且功能通过 | 构建失败 | 功能断言失败 | 产出基准的实现 | 基准数据行 |
|---|---:|---:|---:|---:|---:|---:|
| shanghai · AMD64 | 594 | 574 | 18 | 2 | 576 | 603 |
| 920B · ARM64 | 245 | 243 | 2 | 0 | 243 | 250 |

两个平台有重叠，不能将通过数相加。349 个仅 AMD64 的实现中有 332 个通过，265 个双架构实现中有 242 个双端通过。双架构中有 20 个 BSD 版本不适用。首轮没有额外的用例跳过、超时或单独基准失败。

| 来源 | 目标数 | 两项均通过 | 构建失败 | 断言失败 | 平台不适用 |
|---|---:|---:|---:|---:|---:|
| 原有 | 420 | 403 | 15 | 2 | 0 |
| 新补齐 | 194 | 171 | 3 | 0 | 20 |

## 失败归因

| 影响的实现 | 数量 | 证据和原因 |
|---|---:|---|
| [Find](../../amd64/Find/) | 1 | AMD64 日志 0071。长度 8 的切片查找 9，期望 false，得到 true。汇编以 JG 结束遍历，在索引等于切片长度时仍读下一项。 |
| [SumVec](../../amd64/SumVec/) | 1 | AMD64 日志 0127。第 0 个元素的两个 int32 输入均为 134217728，期望 268435456，得到 142606336。原实现使用 ADDPS 浮点加法，与接口要求的整数加法不符。 |
| [SparseNeighbors32](../../amd64/SparseNeighbors32/) | 3 | AMD64 日志 0114。AVX、AVX512 和 AVX512VL 共用一个构建失败的包。 |
| popcntAndSlice、popcntMaskSlice、popcntOrSlice、popcntSlice、popcntXorSlice | 10 | AMD64 日志 0267 至 0271。每组的 AVX2 文件被包含时触发构建标签报错，同包 AVX512 也被阻断。 |
| [__sparseDot32Scalar_AVX](../../amd64/__sparseDot32Scalar_AVX/) 和 [amd64TrampolineBase](../../amd64/amd64TrampolineBase/) | 2 | AMD64 日志 0130、0142。入口包含带构建标签的汇编后，汇编器拒绝标签位置。 |
| [PtrStaticText](../../amd64_arm64/PtrStaticText/) | 2 | 两个来源均遇到相同构建标签问题。AMD64 日志 0345、0346，ARM64 日志 0034、0035。 |
| [RaceUncheckedAtomicCompareAndSwapUintptr](../../amd64_arm64/RaceUncheckedAtomicCompareAndSwapUintptr/) | 1 | AMD64 日志 0347。启用 -race 和 CGO 构建时，多个工具报告 open /dev/null: no such file or directory。ARM64 日志 0036 两项均通过。 |

首轮 AMD64 共 10 个包、17 个实现因 `misplaced //go:build comment` 被阻断，ARM64 中 2 个版本也在这 17 个中。构建失败按整个包计，不能据此认定所有同包汇编都有缺陷。此前受本地 AVX-512 条件限制的 17 个实现中，shanghai 实测 10 个通过，7 个受上述构建问题阻断，没有因指令集不足跳过。

### 平台不适用

FreeBSD 与 NetBSD 各 10 个实现，分别为 pipe 1 个、pipe2 3 个、read 3 个、sigprocmask 3 个。没有将 BSD 系统调用在 Linux 上执行。349 个仅 AMD64 的实现不计入 ARM64 分母。

### 隔离复测

只在远端临时副本中把被包含文件内的构建条件移到入口文件顶部，未改汇编指令。920B 两个 PtrStaticText 版本均通过功能测试及基准。shanghai 的 10 个包在复测构建阶段均无法打开 /dev/null，未能验证该调整在 AMD64 上的效果。复测未覆盖首轮结论，没有将调整写回本地数据集。

## 执行方法与数据口径

- 将所需源文件按相对路径单独打包到两台机器，核对 SHA-256。按独立用例所在包执行，跳过只负责转调的父套件。Sum64 的父调度文件在远端测试包中排除，原有 SSE、AVX 和两个 xxhash 版本均单独计数。未验证父目录调度本身。
- 在 556 个 AMD64 包及 245 个 ARM64 包中运行 `go test -c -p=2 -mod=readonly -buildvcs=false`。普通包禁用 CGO，唯一需要竞态检测的包启用 CGO 及 `-race`。本轮未下载依赖。
- 功能和基准分两次启动同一测试二进制。功能参数为 `-test.count=1 -test.v -test.timeout=45s`，基准参数为 `-test.count=1 -test.v -test.timeout=100s -test.run=^$ -test.bench=. -test.benchmem -test.benchtime=300ms`。按实际 Test 名、每个 Benchmark 名及其 ns/op 结果匹配，不从包退出码推断所有版本都通过。
- GOMAXPROCS 为 1。基准在各机单核运行，分别绑定逻辑 CPU 3 和 7，构建和功能测试使用其他 CPU。首轮 853 行基准加 ARM64 复测 2 行，共 855 行。功能断言失败的两行也已标出，不应用于性能比较。
- 本次未设性能门槛，基准完成只表示正常产出计时。每项仅测一次，两台机器的处理器、调度和系统环境不同。测试未穷尽所有输入和指令分支，不能从这些数据直接推断迁移提速。AddrOf 系列仅核对地址。pipe 和 pipe2 包括关闭描述符的时间，usleep 包含等待。竞态检测有额外开销。
- 原始证据中的 mapping.json 按实现 ID 映射测试和基准名称。按 CSV 日志编号查找架构目录下 evidence/编号.build.log、.test.log、.bench.log 和 .json，复测见 check-tags。每台机器还包含文件摘要、实际命令、硬件特性及资源采样记录。
- 两台机器的首轮执行都已结束，原始日志均已取回。shanghai 首轮结束时磁盘可用 21118 MiB，内存可用 9526 MiB。随后新建 SSH 连接被重置或关闭，无法核实 /dev/null 出错的根因和 SSH 中断的关系。920B 已清理本轮临时文件，shanghai 待清理的位置为 `/root/kunpeng-devkit/.plan9-remote-1Y8wAZt2`。
