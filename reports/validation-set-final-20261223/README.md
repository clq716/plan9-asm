# plan9-asm 验证集全量收口与最终闭环报告（2026-12-23）

[仓库首页](../../README.md) · [六门禁审计明细](audit.txt) · [移除清单](removed.csv) · [修复清单](fixed.csv) · [AMD64 全量结果](full-verify-amd64.json) · [ARM64 全量结果](full-verify-arm64.json)

> 这是 2026-12-23 的历史报告，统计范围包含之后单列的密码学语料。当前路径、测试命令和文档结构见[语料阅读指南](../../AGENTS.md)和[证据总览](../README.md)。

## 结论

**六门禁全部 PASS，验证集最终状态收口完成：**

- **门禁 1 原件零篡改 PASS**：4,151 个冻结原件 changed=0；missing=29 严格等于 Step 1 删除的 10 个目录原件集合。
- **门禁 2 双机全量 100% 实测绿灯 PASS**：AMD64 1,189/1,189 单测 PASS、1,185/1,185 非终止基准 PASS + 4 BENCH_EXEMPT；ARM64 484/484 单测 PASS、480/480 基准 PASS + 4 BENCH_EXEMPT；双机 nobody/root 入口 243/243、144/144 PASS；26 个修复函数目录 nm/objdump 证据齐全。
- **门禁 3 Go AST 全库质量 PASS**：1,189 变体 / 1,673 架构符号，NO_TEST_FUNC=0、NOT_REACHED_FROM_TEST=0、ZERO_ASSERT=0（唯一白名单 `amd64/testSPWrite`）、失效 `-test.run` 正则=0、硬编码绝对路径=0。
- **门禁 4 离线自包含与入口完整性 PASS**：软链=0、go.work=0、go.mod require/replace/module 绝对路径=0；testdata/sources.json 177 文件 / 2,710 records / 1,384 originals 全部校验 bad=0；入口漏派发=0；活动范围 Markdown 断链=0。
- **门禁 5 索引、统计与磁盘四方一致 PASS**：879 函数目录（544 + 335）、1,189 变体（705 + 484）、excluded 1,455 与保留集零交集、entry_path 1,189/1,189、test_entries.missing=0，README 顶部表格与正文及统计一致。
- **门禁 6 历史报告保护与环境整洁 PASS**：4 个历史报告目录 38 文件哈希与文件集合 100% 未变；仓库 `__pycache__`/.pyc=0，无新增临时产物/未登记日志；双机远端 plan9 残留全部为 0。

## 最终状态

| 项目 | 数量 |
|---|---:|
| 函数目录 | **879**（amd64 544 + amd64_arm64 335） |
| 保留实现（变体） | **1,189**（amd64 705 + amd64_arm64 484） |
| 原函数 | 942 |
| 直接关联测试或基准 | 377（amd64 225 + amd64_arm64 152） |
| 功能测试与基准双接入 | 1,185（amd64 705 + amd64_arm64 480） |
| 仅功能测试（基准豁免） | 4（`exit`×2、`sys_exit`、`exitThread`） |
| 缺少用例 | 0 |
| 独立汇编正文 | **1,582**（AMD64 1,159 + ARM64 423） |
| 累计排除 | 1,455 |
| 直接关联候选 | 139 |

## 本轮执行内容

### Step 1 删除 11 个无法合法覆盖的实现（10 个整目录）

`amd64/{GetPkgInfo,Sti,Wrmsr,cpu_halt,invlpg,jumpToKernel,jumpToUser,fakesig,asmFunc}` 与 `amd64_arm64/Prefetch` 整目录移除，备份在仓外 `backup/removed_11.tar.gz`；11 条记录已追加到 `excluded.csv`（总 1,455），reason 分布：`privileged_kernel_io` 6、`ptrace_signal_destructive_stub` 2、`unobservable_hint` 2、`upstream_asm_defect` 1。明细见 [removed.csv](removed.csv)。

### Step 2 修复补齐 41 个保留实现（34 实现目录 / 26 函数目录 / 63 组合）

按 A–E 五批次完成：A（gnark AVX-512 补测/缺 go.mod/变量遮蔽，5 实现）、B（AMD64 编译链接与隔离入口修复，11 实现）、C（bls12381 去自定义 `-tags` 依赖，3 实现）、D（decompress4x 双函数 ARM64 补测与堆越界修复 + writeBarrier 双架构，13 实现）、E（运行时 Bug/空壳测试/缺基准/零断言补实，9 实现）。全部原始 `.s`/`.h`/非测试 `.go` 字节级冻结。明细见 [fixed.csv](fixed.csv)。

### Step 3 入口与元数据整理

修复 13 个子版本目录失效 `run_test.go`（WorkDir 收敛为 `"."` 并仅保留本地目标）；补齐 11 个多版本根入口漏派发子版本；刷新 `index.json`（1,200→1,189，回填全部 1,189 条 `entry_path`/`test_path`）、`index.csv`（1,189 行 × 47 列）、`assemblies.csv`（1,594→1,582 行）、`statistics.json`、`README.md`、`筛选方案.md`、`直接关联测试整理.md`。t16 进一步将 6 个变体的 entry_path/test_path 指向实际 `isolated` 测试模块，并修复 memcpy 根 `versions_test.go` 空派发。

### Step 4 双机全量实测

- **第 1 层（干净副本 + 目标命中证据）**：26 个修复函数目录（shanghai）与 11 个双架构目录（920B）100% PASS；39 + 18 个模块、117 + 54 条命令全部通过；46 + 24 个变体全部通过；nm 命中 47/47 + 18/18，objdump TEXT 来源 47/47 + 18/18 全部指向原 `.s` 或 `_body_*.s`；37 次目录-主机运行前后全文件 SHA-256 零变动。
- **第 2 层（全库清场扫描）**：

| 阶段 | 结果 |
|---|---|
| shanghai root 单测 | 1,189/1,189 PASS（22 个含允许的 `sequenceDecs_*` 共享模板非当前目标 SKIP），0 FAIL |
| shanghai root 基准 | 1,185/1,185 非终止 PASS + 4 BENCH_EXEMPT，0 FAIL |
| shanghai nobody 单测 | 1,189/1,189 PASS（22 含允许 SKIP），0 FAIL |
| shanghai 入口 | 243/243 PASS（test + bench 1x） |
| 920B root 单测 | 484/484 PASS（22 含允许 SKIP），0 FAIL |
| 920B root 基准 | 480/480 非终止 PASS + 4 BENCH_EXEMPT，0 FAIL |
| 920B 入口 | 144/144 PASS（test + bench 1x） |

- 全量源树运行前后哈希零变动（shanghai 9,028 文件、920B 4,544 文件；nobody 9,028 文件）。
- attempt 1 曾发现 F1–F4，已分别由 t16/t17/t18 修复，并在 attempt 2 重新全量实测确认全部 resolved：F1 6 个 isolated 模块通过；F2 10 个 addMulVVW ARM64 根模块通过；F3 `loadUint128` 双机重复 20/20 PASS；F4 memcpy 入口实际执行 Test/Benchmark 通过。
- 唯一允许的 `PASS_WITH_SKIP`：双机各 22 个变体、14 个模块，全部位于 `sequenceDecs_*`，跳过项仅为共享模板中非当前目标的 `TestC15Execute`/`TestC15Decode`/`TestC15DecodeErrors`；`decompress4x_main_loop` 的 `TestD4x*Bmi2Flagged` 在 shanghai 上均为 **PASS**，无 SKIP。
- 独立复核：verifier 重新解析 `full-verify-amd64.json`/`full-verify-arm64.json` 并核对原始日志（52 项检查 PASS），另在 shanghai/920B 独立重跑 5 + 7 个用例目录的 test + bench 1x，全部 exit 0，复核后远端临时目录已清理。

## 六门禁结果

| 门禁 | 结果 | 关键证据 |
|---|---|---|
| 1 原件零篡改 | PASS | 基线 4,151；changed=0；missing=29 == expected；missing_unexpected=0；index 1,673 文件引用全部匹配 |
| 2 双机全量 100% 实测 | PASS | 见 [full-verify-amd64.json](full-verify-amd64.json)、[full-verify-arm64.json](full-verify-arm64.json)、[audit.txt](audit.txt) |
| 3 Go AST 全库质量 | PASS | 1,189 变体 / 1,673 符号；NO_TEST_FUNC=0、NOT_REACHED_FROM_TEST=0、ZERO_ASSERT=0、-test.run 失效=0、硬编码路径=0 |
| 4 离线自包含与入口 | PASS | 软链/go.work/go.mod require/replace/绝对路径=0；sources.json 177/2,710/1,384 bad=0；入口漏派发=0；活动范围断链=0 |
| 5 元数据四方一致 | PASS | 69 项独立检查 PASS；879 / 1,189 / 1,455 / entry 1,189/1,189 / test_entries 1,185+4+0 |
| 6 历史报告与整洁 | PASS | 历史 38 文件哈希与集合未变；`__pycache__`/.pyc=0；无未登记临时产物；双机远端残留=0 |

完整逐项计数、命令与证据路径见 [audit.txt](audit.txt)。

## 运行方式

在索引标出的 `test_path`（模块目录）执行：

```bash
env GOENV=off GOWORK=off GOTOOLCHAIN=local GOPROXY=off GOFLAGS= \
  GOCACHE="<empty-dir>" GOMODCACHE="<empty-dir>" TMPDIR="<empty-dir>" \
  go test -count=1 -v .
env GOENV=off GOWORK=off GOTOOLCHAIN=local GOPROXY=off GOFLAGS= \
  GOCACHE="<empty-dir>" GOMODCACHE="<empty-dir>" TMPDIR="<empty-dir>" \
  go test -count=1 -run '^$' -bench=. -benchmem -benchtime=1x .
```

入口脚本在函数根或子版本目录执行：

```bash
go test -count=1 -v run_test.go
go test -count=1 -run '^$' -bench=. -benchmem -benchtime=1x run_test.go
```

带 `race` 标签的变体（`RaceUncheckedAtomicCompareAndSwapUintptr`）在两条命令中加 `-race`；4 个终止类系统调用（`exit`×2、`sys_exit`、`exitThread`）微基准按语义豁免（`BENCH_EXEMPT`）。

## 说明

- 只读历史报告 `reports/{phase2-20261222,pilot-20261222,optimize-20261223,validation-set-20261223}/` 未做任何改动。
- 历史报告与历史方案文档中遗留的 37 条非 archive 相对断链（35 条在 `reports/` 历史快照，含 1 条位于 Gate 6 保护的 `reports/optimize-20261223/validation-set-cleanup-plan.md`；2 条在顶层历史方案文档；其中 5 条因 Step 1 删除 `amd64/GetPkgInfo` 后变悬空）按只读快照保留，当前活动文档断链为 0。
- 本报告目录仅包含 `README.md`、`audit.txt`、`removed.csv`、`fixed.csv`、`full-verify-amd64.json`、`full-verify-arm64.json` 六个登记文件；原始全量日志、layer1 证据与独立复验日志位于仓外 `/tmp/plan9-final-closure-20261223/`。
