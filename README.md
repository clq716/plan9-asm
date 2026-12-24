# Linux 上的 Go Plan 9 汇编函数

[仅 AMD64](amd64/) · [AMD64 与 ARM64](amd64_arm64/) · [1,582 份独立汇编正文](assemblies.csv) · [索引表](index.csv) · [JSON 索引](index.json) · [统计](statistics.json) · [筛选记录](筛选方案.md)

本目录仅收录 Linux 下的 AMD64 实现及其对应的 ARM64 实现。Plan 9 指 Go 汇编语法。面向 Plan 9 操作系统的版本已经排除。支持 Linux 的多平台实现保留原始构建条件。

| 分类 | 函数目录 | 实现 | 直接关联测试或基准 | 功能与基准均已接入 | 仅功能测试（基准豁免） | 缺少用例 |
|---|---:|---:|---:|---:|---:|---:|
| [amd64](amd64/) | 544 | 705 | 225 | 705 | 0 | 0 |
| [amd64_arm64](amd64_arm64/) | 335 | 484 | 152 | 480 | 4 | 0 |
| 合计 | 879 | 1,189 | 377 | 1,185 | 4 | 0 |

## 用例覆盖与验证

最终收口报告与六门禁审计位于 `reports/validation-set-final-20261223/`（最终验收生成） · [上一轮验证集清理与验收报告](reports/validation-set-20261223/README.md) · [上一轮双远程独立验收](reports/validation-set-20261223/verify.md) · [Linux 筛选说明](reports/linux-only-20261222/README.md) · [筛选测试结果](reports/linux-only-20261222/index.html) · [全部函数覆盖](reports/linux-only-20261222/functions.csv) · [仍缺用例的实现](reports/linux-only-20261222/uncovered.csv) · [基准数据](reports/linux-only-20261222/benchmarks.csv)

按原函数名区分大小写，942 个函数全部接入本地用例入口。直接关联列表示上游测试关系。全部 1,189 个实现均具备本地用例入口（1,185 个功能测试与微基准双接入，4 个终止类系统调用仅功能测试、微基准豁免），0 个未接入。历史 Linux 筛选阶段完成 18 项定向编译，功能与基准沿用历史记录。

**当前测试结果（2026-12-23）**：在全量收口（最终再移除 11 项、修复补齐 41 项，并进行双机全量复核）后，保留的 **1,189 个实现功能测试 100% 通过（1,189/1,189）**；其中 **1,185 项功能测试与微基准双闭环**，4 项进程/线程终止类系统调用（`exit`×2、`sys_exit`、`exitThread`）功能闭环、微基准按语义豁免（`BENCH_EXEMPT: process/thread-terminating syscall`）。清理前快照（1,299 项：passed 1,175 / blocked 117 / failed 5 / 未决 2）与 159 条优化范围记录保留在 [remaining-issues.md](reports/optimize-20261223/remaining-issues.md) 与 [优化最终报告](reports/optimize-20261223/README.md)（只读历史报告）；上一轮的 20 个受影响目录在 shanghai（AMD64）与 920B（ARM64）的 37 次干净副本运行、48 个补齐组合的目标命中证据与基准中位数见 [上一轮验证集清理报告](reports/validation-set-20261223/README.md)，本轮最终收口与六门禁审计见 `reports/validation-set-final-20261223/`。

## 筛选与汇编去重

第一轮共 3,145 个实现。累计排除 1,455 个并合并 501 条重复记录；2026-12-22 Linux 筛选后保留 1,299 个实现，2026-12-23 高质量验证集清理再移除 99 个（95 个整目录 + 3 个局部目录），最终收口再移除 11 个无法合法覆盖的实现（10 个整目录：`amd64` 9 个 + `amd64_arm64` 1 个），当前保留 1,189 个实现。详见[Linux 筛选移除清单](reports/linux-only-20261222/removed.csv)、[上一轮清理移除明细](reports/validation-set-20261223/removed.csv)、[累计排除清单](excluded.csv)和[历史合并对应表](reports/linux-only-20261222/merged.csv)；最终收口移除明细见 `reports/validation-set-final-20261223/removed.csv`。

当前独立正文包括 AMD64 1,159 份和 ARM64 423 份（合计 1,582 份）。同一架构正文可被不同配对或不同 Go 入口共用。按独立正文取样使用 [assemblies.csv](assemblies.csv)，按项目和测试入口取样使用 [index.csv](index.csv)。另有 [15 套附加测试](reports/cross-project-20261222/test-contexts.csv) 共用正文。[去重规则](reports/cross-project-20261222/README.md)及其他历史报告保留各自生成时的范围。

## 独立测试

[直接关联用例整理说明](直接关联测试整理.md) · [直接关联用例的 139 个保留候选](direct-tests.csv)

进入已有入口的函数目录，执行 `go test -v` 或 `go test -run '^$' -bench=. -benchmem`。多来源函数优先从索引标出的入口目录运行，只执行当前平台已接入的版本。按版本运行时使用“用例所在目录”。标记为 `race` 的版本需要在两条命令中加入 `-race`。直接关联用例清单和统计中的 direct_extraction 记录当前保留候选的整理状态。

`dispatch_test.go` 逐条打开汇编里的 CPU 特性开关，在每条分派路径上重跑同一组检查；机器缺少对应特性时该路径跳过，完整验证 amd64 需要支持 AVX-512（含 VBMI）和 GFNI 的机器。`boundary_test.go` 补充阈值、尾部和特殊值输入，并用独立参考核对结果。

已知上游缺陷：`minBE128`、`maxBE128` 的 AVX-512 路径不比较第 9 字节（从 0 计），原因是上游 parquet-go 的 `bswap128lo` 常量写错。汇编保持原样，由 `TestKnownUpstreamDefect` 记录。

## 浏览函数

- 每个架构分类下按逻辑函数查找。跨类别共有 859 个不同目录名，20 个名称在两类都有来源，相关 README 互相链接。单端分类表示第一轮未确认对应的 ARM64 实现。
- 同一函数的指令集变体尽量并排放置。例见 [Add32](amd64/Add32/README.md) 的 SSE 和 AVX 实现。归组索引记录了 213 个实现对应的 67 个逻辑名称，不假定不同包的同名函数可以互换。
- 577 个目录直接平铺，302 个包含版本子目录，其中 166 个仅余一个实现。同一来源下可以共同放置的指令集变体仍在一起。
- 每个架构的汇编主文件保留第一轮单函数切片的文件名、符号和指令。之前修复的 14 份切片已将构建条件移至对应入口，详见[标签变更记录](reports/build-tags-20261222-1429/changes.json)。上游常把多个函数放在一个文件里，原项目文件路径列于各目录 README 和索引，完整来源见归档的 `meta.json`。使用区分大小写的文件系统。
- [双架构共用示例](amd64_arm64/sequenceDecs_decodeSync_56/README.md) 中，两个 AMD64 分支共用一份 ARM64 切片和声明。双架构共保留 484 条配对关系和 423 份 ARM64 主文件。各配对仍有独立实现 ID。

## 如何区分同名版本

[write](amd64_arm64/write/README.md) 下的两个 Linux 版本分别为 `linux_biscuit` 和 `linux_golang_runtime_reading`。同名仓库会带上所属组织。多个来源共享一个版本时，名称列出项目或用 `and_N_more` 表示还有 N 个来源。完整项目名单见函数目录的 README 和索引。

如果同一项目提供多个版本，优先补充包名，必要时再用上游路径中的父目录消歧，例如 [asmFunc](amd64_arm64/asmFunc/README.md)。[accum](amd64/accum/README.md) 沿用已有的两个包名。原始实现 ID 保留在索引、归档路径和来源元数据中。

## 索引与入口

`index.json` 的 `path`、`group_path`、`entry_path` 和 `archive_path` 均从本目录起算。`files` 中的文件名相对于 `path`。`source` 相对于 `archive_root`。`entry_path` 指向实际可运行的函数根目录入口（存在 `run_test.go`/`versions_test.go` 时）或用例模块目录；`test_path` 指向用例所在目录。`test_sources` 中以 `amd64/` 或 `amd64_arm64/` 开头的路径相对于本目录，其余路径相对于 `../go-asm-corpus-extracted/projects/`。多个实现可以共享目录，按 `variant` 唯一定位。索引和排除表中指向第一轮的根相对路径均含 `archive/`。

`direct` 表示原始测试文件或基准直接关联实现。全部 1,189 个实现已回填 `entry_path` 与 `test_path`：1,185 个具备功能测试与基准入口，4 个终止类系统调用仅有功能测试入口（微基准豁免），0 个未接入。组入口仅覆盖已接入的实现，不能从入口文件推断测试已通过。原名以下划线开头且有入口的汇编通过同目录的 `load*.s` 引用，避免 Go 默认忽略原文件。

`files` 中的 `file` 指向实际正文。`assembly_entry` 如存在则指向该版本的汇编入口，`include_base` 相对于版本目录。共用正文可能在同组其他版本目录中，复制时保留整个函数目录。合并前的标签和声明保存在[来源记录](reports/linux-only-20261222/sources.json)。`test_contexts` 保留不同来源的附加测试，按 `implementation_id` 关联保留实现。使用 `purego`、`noasm` 等自定义标签时请核对原项目条件。

本次清理前未在原位置找到第一轮 `archive/`。索引及各函数说明中指向第一轮的路径按原样保留，归档缺失时无法直接打开。分派证据中的 `projects/` 从 `../go-asm-corpus-extracted` 起算。
