# Linux 汇编语料筛选与验证

[语料首页](../../README.md) · [本次移除清单](removed.csv) · [当前实现](../../upstream/index.csv) · [独立汇编正文](../../upstream/assemblies.csv) · [汇总](summary.json)

## 本次移除

从 1,348 个实现中移除 49 个，保留 1,299 个，包含 782 个仅 AMD64 实现及 517 个 AMD64 与 ARM64 配对。移除 35 个完整函数目录，在另外 12 个目录中仅移除 13 个 Darwin 版本。独立汇编正文减少 79 份，保留 AMD64 1,268 份和 ARM64 456 份。

| 原归档 GOOS | 实现 | 依据 |
|---|---:|---|
| darwin | 32 | Darwin 的系统调用、运行时、平台接口及特性探测版本 |
| plan9 | 14 | 依赖 Plan 9 操作系统。Linux 版本继续使用 Go 的 Plan 9 汇编语法 |
| linux | 1 | `SyscallWrite_Darwin` 使用 Darwin write 调用号 `0x2000004`，上游 Go 代码仅在 Darwin 调用。保留 SyscallWrite_Linux |
| linux | 2 | `asmDarwinHasAVX512` 和 `darwinSupportsAVX512` 仅在 Darwin 读取系统能力，Linux 路径固定返回 false。上游按运行平台分支调用 |

保留 [getg](../../upstream/amd64_arm64/getg/)、[goidAt](../../upstream/amd64_arm64/goidAt/)、[gptr](../../upstream/amd64_arm64/gptr/) 等兼容 Linux 的共用实现及原始构建条件。Linux 仍可能要求特定 CPU 指令、Runtime、系统权限或构建标签。

[当前合并映射](merged.csv)收录 471 条仍有保留目标的记录。[当前来源信息](sources.json)按保留实现筛选。清理前的合并记录、原始归档路径和历史测试报告保留作追溯，其中可能包含已移除的系统及旧路径。

## 验证范围

清理了 [RawSyscall](../../upstream/amd64_arm64/RawSyscall/versions_test.go)、[read](../../upstream/amd64_arm64/read/versions_test.go) 和 [usleep](../../upstream/amd64_arm64/usleep/versions_test.go) 的 Darwin 分派。使用 Go 1.26.10 对 3 个入口和 6 个实际 Linux 用例目录分别执行 AMD64 和 ARM64 测试编译，[18 项编译](builds.csv)全部通过。

核对 Linux 的平台构建条件、汇编和头文件引用、用例入口、正文校验值及索引一致性。原名以下划线开头的文件单独核查平台条件，Go 默认忽略这些文件，已接入测试的版本通过同目录 load 文件引用。静态检查不代表所有样本均可独立运行。

## Linux 测试覆盖

[筛选验证结果](index.html) · [已接入的 494 个实现](implementations.csv) · [缺失用例的 805 个实现](uncovered.csv) · [按原函数名汇总](functions.csv) · [基准数据](benchmarks.csv)

| 分类 | 实现 | 已有功能测试和基准 | 缺少用例 |
|---|---:|---:|---:|
| 仅 AMD64 | 782 | 291 | 491 |
| AMD64 与 ARM64 | 517 | 203 | 314 |
| 合计 | 1,299 | 494 | 805 |

1,045 个原函数名中，397 个覆盖全部实现，648 个没有用例。移除了 4 个仅交叉编译的 Darwin 用例。Linux 的功能和性能记录沿用[上次报告](../partial-coverage-20261222/README.md)，本次未重跑。492 个实现已有全部适用架构通过记录，[另 2 个](exceptions.csv)在 ARM64 功能测试中失败，分别为 sub 和 Yaklang 的 RaceUncheckedAtomicCompareAndSwapUintptr。
