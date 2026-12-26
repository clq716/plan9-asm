# 上游 Go Plan 9 汇编与独立测试

[项目首页](../README.md) · [仅 AMD64](amd64/) · [AMD64 与 ARM64](amd64_arm64/) · [ARM64 移植版](../arm64/) · [ARM64 优化版](../amd64_arm64_opt/) · [独立汇编正文](assemblies.csv) · [索引表](index.csv) · [JSON 索引](index.json) · [统计](statistics.json) · [筛选记录](筛选方案.md)

本目录保存两套 ARM64 成果所对应的上游源码和独立测试。Plan 9 指 Go 汇编语法。面向 Plan 9 操作系统的版本已经排除。支持 Linux 的多平台实现保留原始构建条件。

## 当前语料

本目录按上游实现 ID 计数，AMD64 与 ARM64 配对计一次。另有 374 个密码学相关实现单独收录在 [crypto/](../crypto/README.md)，可查阅其[独立索引](../crypto/index.csv)。

| 上游分类 | 函数目录 | 实现 | 直接关联测试或基准 | 功能与基准均已接入 | 仅功能测试（基准豁免） | 缺少用例 |
|---|---:|---:|---:|---:|---:|---:|
| [amd64](amd64/) | 382 | 468 | 131 | 468 | 0 | 0 |
| [amd64_arm64](amd64_arm64/) | 245 | 347 | 81 | 343 | 4 | 0 |
| 合计 | 627 | 815 | 212 | 811 | 4 | 0 |

按区分大小写的原函数名统计，共 681 个函数。另有 [424 个实现的 ARM64 移植版](../arm64/index.csv)和 [347 个实现的 ARM64 优化或复核版本](../amd64_arm64_opt/index.csv)，这两套目录与上游实现通过 ID 关联。

## 用例覆盖与验证

[分组前的验证记录](../reports/crypto-removal-20261226/README.md)列出了对这 815 个实现的检查范围。所有实现都有功能测试入口，其中 4 个终止进程或线程的系统调用（`exit` 两个版本、`sys_exit` 和 `exitThread`）豁免微基准。直接关联列只统计上游已有测试或基准的实现。

[2026-12-23 双机验证记录](../reports/validation-set-final-20261223/README.md)覆盖清理前的 1,189 个实现。`statistics.json` 的 `verification` 按当前实现 ID 筛选该批历史结果。历史报告中的数量、目录和测试结果对应各自生成时的版本。

## 筛选与汇编去重

第一轮共 3,145 个实现，排除 1,455 个，合并 501 个重复实现，得到 1,189 个实现。通用语料保留 815 个。其余 374 个在本目录的[排除表](excluded.csv)中标为 `cryptography`，源码与测试由 [crypto/](../crypto/) 单独管理。按独立正文取样使用 [assemblies.csv](assemblies.csv)，其中 AMD64 有 795 份、ARM64 有 303 份，共 1,098 份。按项目和测试入口取样使用 [index.csv](index.csv)。同一正文可由不同配对或 Go 入口共用，详见[去重规则](../reports/cross-project-20261222/README.md)。

## 独立测试

[直接关联用例整理说明](直接关联测试整理.md) · [直接关联用例的 36 个保留候选](direct-tests.csv)

进入已有入口的函数目录，执行 `go test -v` 或 `go test -run '^$' -bench=. -benchmem`。多来源函数优先从索引标出的入口目录运行，只执行当前平台已接入的版本。按版本运行时使用“用例所在目录”。标记为 `race` 的版本需要在两条命令中加入 `-race`。直接关联用例清单和统计中的 direct_extraction 记录当前保留候选的整理状态。

`dispatch_test.go` 逐条打开汇编里的 CPU 特性开关，在每条分派路径上重跑同一组检查；机器缺少对应特性时该路径跳过，完整验证 amd64 需要支持 AVX-512（含 VBMI）和 GFNI 的机器。`boundary_test.go` 补充阈值、尾部和特殊值输入，并用独立参考核对结果。

已知上游缺陷：`minBE128`、`maxBE128` 的 AVX-512 路径不比较第 9 字节（从 0 计），原因是上游 parquet-go 的 `bswap128lo` 常量写错。汇编保持原样，由 `TestKnownUpstreamDefect` 记录。

## 浏览函数

- 每个架构分类下按逻辑函数查找。跨类别共有 610 个不同目录名，17 个名称在两类都有来源，相关 README 互相链接。单端分类表示第一轮未确认对应的 ARM64 实现。
- 同一函数的指令集变体尽量并排放置。例见 [Add32](amd64/Add32/README.md) 的 SSE 和 AVX 实现。归组索引记录了 187 个实现对应的 61 个逻辑名称，不假定不同包的同名函数可以互换。
- 466 个目录直接平铺，161 个包含版本子目录，其中 94 个仅余一个实现。同一来源下可以共同放置的指令集变体仍在一起。
- 每个架构的汇编主文件保留第一轮单函数切片的文件名、符号和指令。之前修复的 14 份切片已将构建条件移至对应入口，详见[标签变更记录](../reports/build-tags-20261222-1429/changes.json)。上游常把多个函数放在一个文件里，原项目文件路径列于各目录 README 和索引，完整来源见归档的 `meta.json`。使用区分大小写的文件系统。
- [双架构共用示例](amd64_arm64/sequenceDecs_decodeSync_56/README.md) 中，两个 AMD64 分支共用一份 ARM64 切片和声明。双架构共保留 347 条配对关系和 303 份 ARM64 主文件。各配对仍有独立实现 ID。

## 如何区分同名版本

[write](amd64_arm64/write/README.md) 下的两个 Linux 版本分别为 `linux_biscuit` 和 `linux_golang_runtime_reading`。同名仓库会带上所属组织。多个来源共享一个版本时，名称列出项目或用 `and_N_more` 表示还有 N 个来源。完整项目名单见函数目录的 README 和索引。

如果同一项目提供多个版本，优先补充包名，必要时再用上游路径中的父目录消歧，例如 [asmFunc](amd64_arm64/asmFunc/README.md)。[accum](amd64/accum/README.md) 沿用已有的两个包名。原始实现 ID 保留在索引、归档路径和来源元数据中。

## 索引与入口

`index.json` 的 `path`、`group_path`、`entry_path` 和 `archive_path` 均从本目录起算。`files` 中的文件名相对于 `path`。`source` 相对于 `archive_root`。`entry_path` 指向实际可运行的函数根目录入口（存在 `run_test.go`/`versions_test.go` 时）或用例模块目录；`test_path` 指向用例所在目录。`test_sources` 中以 `amd64/` 或 `amd64_arm64/` 开头的路径相对于本目录，其余路径相对于 `../../go-asm-corpus-extracted/projects/`。多个实现可以共享目录，按 `variant` 唯一定位。索引和排除表中指向第一轮的根相对路径均含 `archive/`。

`direct` 表示原始测试文件或基准直接关联实现。全部 815 个实现已回填 `entry_path` 与 `test_path`：811 个具备功能测试与基准入口，4 个终止类系统调用仅有功能测试入口（微基准豁免），0 个未接入。组入口仅覆盖已接入的实现，不能从入口文件推断测试已通过。原名以下划线开头且有入口的汇编通过同目录的 `load*.s` 引用，避免 Go 默认忽略原文件。

`files` 中的 `file` 指向实际正文。`assembly_entry` 如存在则指向该版本的汇编入口，`include_base` 相对于版本目录。共用正文可能在同组其他版本目录中，复制时保留整个函数目录。合并前的标签和声明保存在[来源记录](../reports/linux-only-20261222/sources.json)。全部 15 套附加测试收录在 [crypto/index.json](../crypto/index.json) 的 `test_contexts` 中，本目录该字段为空。使用 `purego`、`noasm` 等自定义标签时请核对原项目条件。

本目录的索引和排除表均使用相对于 `upstream/` 的路径。仓库未包含第一轮 `archive/`。索引及各函数说明中指向第一轮的路径按原样保留，归档缺失时无法直接打开。分派证据中的 `projects/` 从 `../../go-asm-corpus-extracted` 起算。

## 设计记录

[独立测试与基准优化方案](159条用例独立测试与基准优化方案.md) · [性能验证项目选型](Go源码迁移Skill-Plan9性能验证项目选型.md) · [历史报告](../reports/README.md)
