# 筛选与验证证据

[当前规模与性能](../README.md) · [AI 查询指南](../AGENTS.md) · [上游测试方法](../docs/upstream.md#运行测试)

按实现 ID 追溯历史，先查[通用索引](../index.json)或[密码学索引](../crypto/index.json)。分组前的路径以 `amd64/` 或 `amd64_arm64/` 开头，须用实现 ID 在当前索引中查询 `path` 或 `test_path`。旧批次的规模、测试缺口和耗时只描述当时的版本。

## 先确定需要哪种证据

| 问题 | 查阅位置 | 覆盖范围 |
|---|---|---|
| 上游测试和基准跑过吗 | [双机报告](validation-set-final-20261223/README.md) · [AMD64 明细](validation-set-final-20261223/full-verify-amd64.json) · [ARM64 明细](validation-set-final-20261223/full-verify-arm64.json) | 2026-12-23 分组前的 1,189 个上游实现，含 484 个双架构实现。按 `variants[].variant` 看 `test_status`、`bench_status` 与 `bench_exempt` |
| 为什么本机结果不同 | [分组验证](crypto-removal-20261226/README.md) · [未通过及全部跳过的目录](crypto-removal-20261226/amd64-checks.csv) | 通用区 718 个 AMD64 用例目录中，676 个通过且至少有一项执行，2 个全部跳过，40 个失败。39 个与 AVX-512 或非法指令有关，另 1 个是连接超时 |
| 移植与优化快多少 | [通用区逐输入测速](../results.csv) · [密码学分区](../crypto/README.md) | 920B 上的派生版本，按目录及输入匹配。上游用例的基准试跑只能证明入口可执行 |
| 接进项目后怎样 | [上游接入](../docs/integration.md) · [移植时发现的差异](../docs/port-defects.md) · [官方 ARM64 复核](../docs/opt-defects.md) | 按项目或包核对。接入测试的覆盖范围与单函数基准分开统计 |
| 硬件与移植路线 | [920B 指令测量](../docs/hardware.md) · [早期测量](arm64-port-plan-20261225/kunpeng-920b.csv) · [移植前清单](arm64-port-plan-20261225/inventory.csv) | 清单的路线和难度是预估。实际采用的实现查 `port.json` 或 `opt.json`。早期测量的周期数按标称 2.89 GHz 换算，测量时主频约 2.6 GHz |

双机报告中，两端各有 22 个实现通过但跳过部分共享模板子测试。4 个终止类系统调用豁免基准。分组后的本机验证没有重跑 ARM64 真机。查阅[历史审计](validation-set-final-20261223/audit.txt)时，文档清理前的文件计数包含当时的函数说明页。

## 实现与正文如何合并

1. [源码去重](dedup-20261222/merged.csv)逐架构比较主文件与递归头文件。先按字节相同合并，再忽略注释、空白和等价标签写法。保留指令边界、操作数、宏、分支与数据。[原始信息](dedup-20261222/sources.json)包含声明和构建条件。
2. [跨项目合并](cross-project-20261222/merged.csv)比较同架构同符号的汇编输出，包括栈帧、代码、数据及重定位。按两端分别判定，允许多条实现只共享一端正文。见[正文映射](cross-project-20261222/body-mapping.csv)、[来源](cross-project-20261222/sources.json)和[附加测试](cross-project-20261222/test-contexts.csv)。同一正文在不同包中可能使用不同常量和声明。
3. [Linux 筛选](linux-only-20261222/removed.csv)排除其他系统专用版本。按保留 ID 查[合并关系](linux-only-20261222/merged.csv)和[来源记录](linux-only-20261222/sources.json)。另有[构建条件变更](build-tags-20261222-1429/changes.json)和[同名函数补测](partial-coverage-20261222/added.csv)。
4. 2026-12-23 在 1,299 个实现中先后[移除 99 个](validation-set-20261223/removed.csv)和[移除 11 个](validation-set-final-20261223/removed.csv)，保留 1,189 个。核对[补齐与修复清单](validation-set-final-20261223/fixed.csv)及[累计排除原因](../excluded.csv)。
5. 2026-12-26 按包、项目、上游文件及用途[单列 374 个密码学相关实现](crypto-removal-20261226/removed.csv)。`add`、`Hash64`、`xgetbv` 各有不同版本分在两区。

## 单独的迁移基线

[原始十项基线](plan9-selection-20261223/plan9-baselines.zip)和[项目版本、函数、基准名](plan9-selection-20261223/sources.csv)供单独评估迁移工具。A 组与上游 ARM64 比较，B 组与真实 Go 回退比较。另见[十项对照说明及两个小型替换项目](plan9-selection-20261223/README.md)和[补充源码包](plan9-selection-20261223/plan9-replacements.zip)。HighwayHash 单独保留在 [crypto/baselines](../crypto/baselines/A5-highwayhash/)。基线包的选型和交叉编译记录不能用来推断当前实现的性能。
