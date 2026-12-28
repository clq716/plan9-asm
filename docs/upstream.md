# 上游汇编与独立测试

[项目首页](../README.md) · [AI 查询指南](../AGENTS.md) · [CSV 索引](../index.csv) · [JSON 索引](../index.json) · [独立正文](../assemblies.csv) · [统计](../statistics.json)

这里收录支持 Linux 的 Go Plan 9 汇编。按实现 ID 计数，AMD64 与 ARM64 配对计一次。密码学语料在 [crypto/](../crypto/README.md)，两区使用相同的上游索引格式。

| 分类 | 来源版本 | 实现 | 有直接关联用例 | 功能与基准均接入 | 仅功能测试 |
|---|---:|---:|---:|---:|---:|
| 初始未配对 | 382 | 468 | 131 | 468 | 0 |
| 初始配对 | 245 | 347 | 81 | 343 | 4 |
| 合计 | 627 | 815 | 212 | 811 | 4 |

## 定位源码

从仓库根目录执行 `python3 tools/corpus.py Sum64` 查看不同包、版本和实现 ID。查询结果中的文件路径都相对仓库根。直接解析 [index.json](../index.json) 时，按下表读取每条 `variants[]`。

| 字段 | 读法 |
|---|---|
| `variant`、`logical`、`function` | 唯一实现 ID、逻辑函数组、原函数名。681 个区分大小写的原函数名归入 610 个逻辑组，按小写归组后有 596 个目录 |
| `bundle_path`、`group_path`、`path` | 版本目录、上游函数组和源码所在目录，均相对本索引目录。按组复制，避免遗漏相邻版本共享的正文或头文件 |
| `files[架构]` | `file` 是按 `sha256` 校验的正文，`interface` 是声明，`symbol` 是汇编符号。文件名相对 `path`，可能含 `../` |
| `assembly_entry`、`include_base` | 版本的汇编入口与头文件搜索目录，相对 `path`。省略时入口取 `file`。Go 会跳过下划线开头的文件，实际入口可能是 `load*.s`、`entry*.s` 或 `isolated/` 中的副本。存在 `original_entry` 时可回查原包装文件 |
| `projects`、`upstream_files`、`merged_ids` | 项目、上游原文件和已合并 ID。配对两端的来源可能不同，优先看各架构记录。签名、构建条件与来源映射见[历史证据](../reports/README.md) |
| `entry_path`、`test_path` | 测试入口目录、实际用例目录。用例可能使用独立模块，编译时以该目录的 `go list` 输出为准 |
| `test_note`、`test_sources` | 已记录的断言范围、适配和用例来源。以 `corpus/` 开头的路径相对本索引目录，其余相对外部的 `go-asm-corpus-extracted/projects/` |

[独立正文清单](../assemblies.csv)按架构和正文去重，含 AMD64 795 份、ARM64 303 份。例见 [sequenceDecs_decodeSync_56](../corpus/sequencedecs_decodesync_56/compress_zstd/upstream/)，两个 AMD64 分支共用一份 ARM64 汇编。该清单的“头文件搜索目录”对应正文持有者，使用其他版本时按该版本的入口解析。

## 官方实现、处理结果与对照

`origins_by_package` 逐项记录原项目、提交、包目录和证据。`paired` 是本次语料保存的配对，`same_package_reference` 表示该项目对应包有已核对的 ARM64 对照。`amd64_only_package` 指选定包的采集快照仅有 AMD64 汇编，`go_fallback` 有 Go 回退证据，`unresolved` 表示尚未确定该函数的对应关系。结论限定在该提交和包内。

CSV 的“官方 ARM64”和 JSON 的 `upstream_arm64_status` 使用相同口径。`all` 为所有来源均确认有，`partial` 为仅部分来源确认有，`none` 为均确认无，`unknown` 为没有已确认的对应实现且仍有待核实来源。`has_upstream_arm64` 汇总为 true、false 或 null。最初配对状态与当前确认结果独立，`comparison_arm64` 是额外对照的来源。

判断单位是**固定提交中该包的 Linux ARM64 函数入口**。同一操作由不同架构的 Go 分派选择不同汇编符号时，记为有对应实现。仅有子步骤、不同批宽的辅助入口或其他操作的汇编时，记录具体差异。此判断不保证两个符号的签名、指令或浮点结果逐位相同。

此前未确认的 148 条实现已按 50 个项目的固定提交复核。下表只统计这批实现。

| 分区 | 全部来源有 | 部分来源有 | 均无完整对应入口 | 合计 |
|---|---:|---:|---:|---:|
| 通用 | 24 | 3 | 59 | 86 |
| 密码学 | 27 | 9 | 26 | 62 |
| 合计 | 51 | 12 | 85 | 148 |

在 `origins_by_package[]` 中，`amd64_entry` 和 `arm64_entries` 给出原项目的文件、符号和行号，`source_refs` 标出分派、声明或构建条件，`review_note` 说明结论。证据类型 `source_dispatch` 表示找到对应汇编，`source_go_fallback` 表示走 Go 或占位分支，`source_arch_specific` 是架构专用入口，`source_partial_only` 仅有相关步骤，`source_no_counterpart` 表示在适用的文件中没有对应入口。

另有 13 条原标记为 `partial` 的实现包含 15 个待确认来源。逐项核对后，6 条改为 `all`，7 条保留 `partial`。两区合计 41 条 `partial` 均存在已确认的来源差异。

“官方 ARM64 路径”仅指仓库已收录的本地文件。原项目有汇编而本地未收录时，该列留空，查看“官方 ARM64 源码链接”或查询结果的 `upstream_arm64_urls`。例如 `python3 tools/corpus.py decodeAVX2 --project segmentio/asm` 可以定位 ARM64 对应入口，切换到 `--project ccfos/huatuo` 可看到不同结论。

`status` 与 `arm64_path` 记录最终去向。`benchmark` 记录测速表、目录键和输入数。`baseline` 为 `pure_go`、`official_arm64`、`stdlib`、`other_arm64` 或 `none`。没有计时记录时为 null。`results.csv` 的“本目录 ns”“倍数”给出统一读法，其他列保留原始测量值。无可比基线时倍数为空。

## 运行测试

选择与当前 Linux 架构匹配的实现。如需按指定架构复现，在仓库根目录把 `-C` 后的路径换成查询返回的 `test_path`。先检查构建选中的文件，再跑功能和一次基准试跑。

```bash
go -C corpus/checksumavx2/nebula_checksum/upstream list -f '{{.GoFiles}} {{.SFiles}}' .
go -C corpus/checksumavx2/nebula_checksum/upstream test -count=1 -v .
go -C corpus/checksumavx2/nebula_checksum/upstream test -count=1 -run '^$' -bench=. -benchmem -benchtime=1x .
```

要跑整个函数组，切换到 `entry_path`。有 `run_test.go` 的组使用显式文件模式。组入口使用 `//go:build ignore`，单独执行包测试不会自动启动这个入口。只有 `versions_test.go` 的组正常执行包测试。

```bash
go -C corpus/index/bytealg_shared/upstream test -count=1 -v run_test.go
go -C corpus/index/bytealg_shared/upstream test -count=1 -run '^$' -bench=. -benchmem -benchtime=1x run_test.go
```

- `RaceUncheckedAtomicCompareAndSwapUintptr` 需加 `-race`。两个 `exit`、`sys_exit` 和 `exitThread` 会终止进程或线程，只运行功能测试，豁免微基准。
- 最初未配对的 [Sum64](../corpus/sum64/shared/upstream/) 在组根测试 SSE、AVX 变体并分派到其他版本。部分 `AddrOf*` 测试只核对地址与符号。查看 `test_note`、`*_test.go` 和可用的 `testdata/sources.json` 确定实际覆盖范围。
- 部分汇编依赖 AVX-512 等指令。先看 CPU 条件，缺少特性时可能跳过或触发非法指令。`dispatch_test.go` 覆盖分派路径，`boundary_test.go` 补充边界。上游 `minBE128`、`maxBE128` 的 AVX-512 已知问题由 `TestKnownUpstreamDefect` 记录。

## 筛选与用例来源

第一轮 3,145 个实现中，1,455 个被排除，501 个合并，815 个留在通用区，374 个单列到密码学区。[排除表](../excluded.csv)共有 1,829 条，包含单列的 374 条 `cryptography`。按运行环境区分，87 个通用实现强依赖 Runtime 或 OS，另有 16 个需要复核构建条件。详见 [statistics.json](../statistics.json) 和[筛选依据](../reports/README.md)。

`direct` 只记录上游测试或基准的直接关联。早期提取批次的 [36 条通用记录](../direct-tests.csv)和 [103 条密码学记录](../crypto/direct-tests.csv)保留了当时的整理状态。其余实现也有本地用例。验证结论按[历史运行批次](../reports/README.md)查询。第一轮 `archive/` 与外部项目快照未随仓库提供，`archive_path`、`source` 和分派证据中的 `projects/` 仅用于追溯。
