# 同名函数用例补齐与验证

[语料首页](../../README.md) · [筛选结果](index.html) · [32 个函数](completed-functions.csv) · [49 个新增用例目录](added.csv) · [失败和待实测](exceptions.csv) · [新增基准数据](added-benchmarks.csv)

按原函数名区分大小写统计。同一名称下有部分实现缺用例时，逐一核对签名、来源、操作系统与汇编入口。双架构配对计为一个实现。原有 50 个实现已接入，本次为其余 49 个实现补齐 51 个功能测试入口和 62 个性能基准入口。未修改已有汇编正文、声明或头文件。

## 本轮验证

| 平台 | 版本与架构组合 | 编译通过 | 功能通过 | 功能失败 | 完成基准 | 基准数据行 |
|---|---:|---:|---:|---:|---:|---:|
| Linux AMD64，shanghai | 45 | 45 | 45 | 0 | 45 | 58 |
| Linux ARM64，920B | 35 | 35 | 33 | 2 | 33 | 33 |
| Darwin AMD64 | 4 | 4 | 未运行 | 未运行 | 未运行 | 0 |
| Darwin ARM64 | 4 | 4 | 未运行 | 未运行 | 未运行 | 0 |

10 个仅 AMD64 实现和 33 个双架构实现通过全部适用平台的功能测试和基准。2 个双架构实现仅在 AMD64 通过。另有 4 个 Darwin 实现缺少实机验证。共 33 个入口目录，其中 3 个直接运行用例，30 个含子版本，后者按平台和架构进行的 56 次入口编译全部通过。

- [sub 的 ARM64 汇编](../../amd64_arm64/sub/sub_arm64.s) 将 x、y 分别读入 R0、R1，`SUB R0, R1, R0` 得到 y − x。[测试](../../amd64_arm64/sub/function_test.go)要求 x − y。输入 13、5，实测 −8，预期 8。
- [Yaklang 的 ARM64 汇编](../../amd64_arm64/RaceUncheckedAtomicCompareAndSwapUintptr/linux_yaklang/RaceUncheckedAtomicCompareAndSwapUintptr_arm64.s) 把 old 和 new 都读入 R1，`STLXR` 使用的 R2 未装入新值。[用例](../../amd64_arm64/RaceUncheckedAtomicCompareAndSwapUintptr/linux_yaklang/case.go)在旧值 0 匹配时未能交换。需要 `-race`。
- Darwin 的 [RawSyscall](../../amd64_arm64/RawSyscall/) 有两个版本，[read](../../amd64_arm64/read/darwin/isolated/) 和 [usleep](../../amd64_arm64/usleep/darwin/isolated/) 各一个版本。两种架构均交叉编译，并用 `go tool nm` 确认测试二进制包含目标汇编符号。功能及耗时仍需在对应平台确认。

## 复现

从[新增清单](added.csv)选择“用例目录”，在目标系统的对应架构执行。也可在上层函数目录执行同一组命令，运行本平台已接入的多个版本。同一函数目录内可能共用汇编正文，复制时请保留整个目录。

~~~bash
go test -count=1 -v
go test -run '^$' -bench=. -benchmem -benchtime=300ms -count=1
~~~

`RaceUncheckedAtomicCompareAndSwapUintptr` 需要启用竞态检测。

~~~bash
go test -race -count=1 -v
go test -race -run '^$' -bench=. -benchmem -benchtime=300ms -count=1
~~~

真机使用 Go 1.26.10。先用 `go test -c` 构建，再分别执行功能测试和基准，`GOMAXPROCS=1`。基准固定单核，每个用例运行一轮，目标计时 300 ms。功能失败时不运行该架构对应基准。数据用于确认基准可执行，单轮数据不支持推断优化收益。

[目标编译](builds.csv) · [分组入口编译](parents.csv) · [本轮真机命令与输出](evidence.json) · [统计](summary.json)

按日志编号关联输出。临时可执行文件路径统一显示为 `./bin.test`。目标版本的参考用例来源、断言范围及适配说明见[语料索引](../../index.json)中的 `test_sources` 和 `test_note`。

## 累计覆盖

| 范围 | 实现数 | 功能及基准已接入 | 缺失 |
|---|---:|---:|---:|
| 仅 AMD64 | 800 | 291 | 509 |
| AMD64 和 ARM64 | 548 | 207 | 341 |
| 合计 | 1,348 | 498 | 850 |

1,080 个原函数名中，397 个全部接入，683 个没有用例，部分接入的函数从 32 个降到 0 个。[amd64/block](../../amd64/block/) 目录还包含 6 个不同原函数名的实现，分别属于 `blockAMD64`、`blockAVX2` 和 `blockSHANI`，均不属于本轮目标。

[全部函数覆盖](functions.csv) · [仍缺用例的 850 个实现](uncovered.csv) · [已有用例的 498 个实现](implementations.csv) · [累计基准数据](benchmarks.csv)

原有 449 个实现沿用[上一轮记录](../cross-project-20261222/README.md)，本轮未重测。合并后有 492 个实现在所有适用架构均有通过记录，2 个有失败记录，4 个仅完成交叉编译。覆盖只统计用例是否存在，不代表已通过。
