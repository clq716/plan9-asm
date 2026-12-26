# plan9-asm 剩余 124 项测试缺口与失败的分类研判与处置边界（2026-12-23）

本文基于 [remaining-issues.md](remaining-issues.md) 登记的全部 **124 个未完全通过实现**（117 `blocked` + 5 `failed` + 2 `unresolved`），逐项核对对应目录的原件汇编（`.s`）、接口声明（`interface*.go`）、历史测试、运行日志（`/tmp/plan9-asm-round/logs/`）以及 `index.json` 元数据，并针对关键争议项做了独立只读反汇编/DWARF/临时隔离构建实证，最终按**真实根因类型**划定：**哪些可以解决、哪些有条件可解、哪些不应尝试解决**。

---

## 1. 核心结论

全语料共 1,299 个实现，当前已 `passed` **1,175 个（90.45%）**，剩余 **124 个（9.55%）**。经源码级复核，这 124 个实现可划分为三档：

| 处置分级 | 实现数 | 占剩余 124 项 | 核心特征与建议动作 |
|---|---:|---:|---|
| **A 类：明确可解（优先推进）** | **20** | 16.1% | 纯测试工程/语料装配缺口（`runtime·` 命名空间冲突、`hackmode` 与 CPU 标志变量未重绑定、缺同源 `secretEraseRegistersMcall`）。沿用 `optimize-20261223` 已验证的 `isolated/standalone/` 与同源恢复方案，**功能测试 + 微基准可双闭环通过**。 |
| **B 类：有条件可解（按目标取舍）** | **8** | 6.5% | 技术上不触及特权级，但存在语义边界或较高跳板/外部工具成本。其中 **5 项值得解决**（4 项进程/线程终止系统调用可低成本完成功能闭环，仅微基准受终止语义豁免；`signalHandler` 含 ~140 行双架构真实故障分发逻辑，可做功能+基准双闭环）；其余 **3 项（`retjmp`、`sigreturn__sigaction`、`valgrindClientRequest`）性价比低，不建议优先投入**。 |
| **C 类：明确不应尝试解决** | **96** | 77.4% | 涉及硬件特权级（CPL0/EL1）与端口 I/O、Sanitizer/Race 外部插桩运行时、上游原汇编真实缺陷/过时 Go 版本偏移、外部 ptrace/KVM 被控与破坏线程上下文的桩、架构规格上无可观测输出的纯提示指令、已删除的历史 runtime 符号或 cgo 胶水。**强行变绿会破坏原件冻结约束或制造伪覆盖**。 |
| **合计** | **124** | **100.0%** | **合理收口上限**：关闭 A 类 20 项 + B 类高价值 5 项后，总覆盖可达 **1,200 / 1,299（92.38%）**，其余 **99 项**建议正式定型为非目标/原件缺陷基线。 |

---

## 2. 评判标准（划界原则）

是否应当尝试解决某项缺口，不取决于“能不能靠奇技淫巧让 `go test` 返回 0”，而依据 `plan9-asm` 的四条硬约束（见 [159条用例独立测试与基准优化方案.md](../../upstream/159条用例独立测试与基准优化方案.md) 与 [README.md](README.md)）：

1. **原件不可变约束（不改原汇编、不掩盖缺陷）**：原有 `.s`、`.h` 及非测试 `.go` 原件冻结不动。凡根因在原汇编自身 Bug（如越界写栈、寄存器装错、返回槽写错、未对齐指令假设）或硬编码过时 Go `runtime.g` 偏移的项，测试暴露失败恰是正确结果，**严禁**修改原件或删减断言强行洗绿。
2. **空白 Linux 用户态离线边界**：交付产物必须能将单个函数目录复制到空白 Linux（amd64/arm64）机器，在 `GOENV=off GOWORK=off GOTOOLCHAIN=local GOPROXY=off` 下仅凭标准 Go 1.26 工具链完成验证。要求 Ring 0/EL1 特权、提权访问硬件 I/O 端口、C Sanitizer 运行时（`libasan`/`libmsan`/TSan）或 Valgrind JIT 宿主进程的项，超出单测职责边界。
3. **独立可观测判据与反伪覆盖**：遵循方案 §3/§6.1，“调用不崩溃”不构成功能测试；同样，**禁止用测试假桩替代被测函数的全部主体逻辑**。重绑定开关变量以驱动 500 行核心算法（如 `memmove`）属于合理隔离；给仅 2–3 条 `MOV` 的历史符号读取函数（如 `supportsAVX`）造假变量再断言读出自己赋的值，属于“测试桩测自己”的伪覆盖，不应推进。
4. **区分“功能可测”与“微基准可测”**：对 `exit`/`sys_exit`/`exitThread` 这类按契约销毁进程或线程的函数，功能测试可通过子进程/`fork` 精确断言退出码与内存写回，但单函数紧循环 `b.N` 微基准在物理上不可成立，需明确单列为“功能闭环、微基准豁免”，不能把 `fork+wait` 开销伪装成单次 `SYSCALL` 延迟。

---

## 3. 原表（`remaining-issues.md`）中的 6 处事实误分类与纠偏

在按类型研判前，必须先纠正 `remaining-issues.md` 沿袭 Phase 2 历史 CSV 所带的 **6 处事实性错归/误诊**（涉及 **20 个实现**），否则会直接误导修复决策：

| # | 原表分类与描述 | 涉及实现（数量） | 源码与实证发现的真实根因 | 纠偏后归属 |
|---|---|---|---|---|
| 1 | `运行异常/取证受阻`：摘要全写 `epoll_pwait 全链路…` | `exit`(×2), `futex`(×2), `madvise`(×3)（**7 项**） | 属 Phase 2 **D10 批次 CSV 串行误贴**（日志列全误指 `epollwait_linux_ehoney_isolated.log`）。查看真实日志 `/tmp/plan9-asm-round/logs/D10/amd64/amd64_arm64_{exit,futex,madvise}_*.log`，7 项均是未建 `isolated/` 包导致链接报 `duplicated definition of symbol runtime.{exit,futex,madvise}`。 | 5 项入 **A1**（`futex`/`madvise`）；2 项入 **B1**（`exit`） |
| 2 | `工具链观察`：称 Go 1.26 返回值恒为 4，“疑 ABI0 返回槽工具链回归” | `SyscallWrite_Linux`（**1 项**） | **并非工具链回归，而是上游原汇编低级 Bug**。`amd64/SyscallWrite_Linux/SyscallWrite_Linux_amd64.s:13` 写为 `MOVQ AX, ret+0(FP)`（覆写了第 1 参数 `fd+0(FP)` 而非写入返回槽 `ret+24(FP)`）；历史日志 `amd64_SyscallWrite_Linux.log` 中 `go vet` 已明示 `invalid offset ret+0(FP); expected ret+24(FP)`，且实测返回随机栈残值（`4` / `438` / `0`）。 | 入 **C3**（上游原汇编缺陷） |
| 3 | `failed：主机/环境兼容（非汇编缺陷）`：称 RDPID 与 `/proc/cpuinfo` 不一致且 bench 600s 超时 | `getCPUID70`（**1 项**） | **双重 Bug（测试 Bug + 严重原汇编栈溢出 Bug）**：① 测试 `amd64/getCPUID70/function_test.go:103` 将 Intel SDM 的 `RDPID` 错写为 `ECX bit 17`（实际应为 **`bit 22`**，bit 17..21 是 MPX `MAWAU`），并非 VM 兼容问题；② **原汇编 `getCPUID70_amd64.s:6-7` 写 `MOVD BX, ret+0(FP)` / `MOVD CX, ret+4(FP)`，在 Plan 9 amd64 汇编器中通用寄存器 `MOVD` 汇编为 8 字节 `MOVQ`**（`go tool asm -S` 实证机器码 `48 89 5c 24 08`、`48 89 4c 24 0c`）！第 7 行 `MOVQ CX, 0xc(SP)` 越界写入调用者栈帧 `0x8(SP)..0xb(SP)` 共 4 字节，恰好覆写 `BenchmarkGetCPUID70` 保存在 `0x8(SP)` 的循环计数器 `i` 低 32 位（`CPUID` 后 `RCX` 高 32 位恒 0），导致每次迭代 `i` 归零、必然死循环直至 600s 超时。 | 入 **C3**（上游原汇编严重缺陷） |
| 4 | `与 Go runtime 符号冲突/缺失`：称 `isolated 重绑定也无法解决` | `open`（**1 项**） | 实际目录 `amd64_arm64/open/linux_tango_and_cloudflare_go` 中并无 `isolated/` 子目录。已在 `/tmp` 实证：用 `#define runtime·open ·open` + `#include "_body_amd64.s"` 配合本地 `include/` 副本，`go test -v` 0.003s 直接 PASS。 | 入 **A1**（完全可解） |
| 5 | `race 构建环境`：混入 5 项非 race 用例 | `initStubProcess`, `stub`, `syscallLoop`, `touch`, `twiddleRegsSyscall`（**5 项**） | 这 5 项均来自 `gvisor/gvisor` 的 ptrace/systrap 进程桩，无 `// +build race` 且与竞态检测无关；该类下仅 `racefuncenter`, `racereadpc`, `racereadrangepc1`（3 项）才是真正的 race runtime thunk。 | 5 项入 **C4**；3 项并入 **C2** |
| 6 | `特权/内核上下文`：混入 5 项非 CPL0 指令 | `retjmp`, `sigreturn__sigaction`, `Sigreturn`, `loadSSInt3`, `twiddleRegsFault`（**5 项**） | 均不含 CPL0 特权指令：`retjmp` 是 3 条纯用户态栈帧返回指令（`retjmp_test.go` 注释写 `#GP` 系误判）；`sigreturn__sigaction` 与 `Sigreturn` 是用户态 `SYS_rt_sigreturn` 蹦床；`loadSSInt3`（`INT $3`）和 `twiddleRegsFault`（反转全部通用寄存器后 `JMP AX`/`JMP (R6)`，并不读写调试寄存器）属 gVisor ptrace/故障测试桩。 | `retjmp`/`sigreturn__sigaction` 入 **B2**；其余 3 项入 **C4** |

---

## 4. 分类详析（真实根因视角，覆盖全部 124 项）

### 总览矩阵（真实根因分类 → 处置分级）

| 真实根因分类 | 分级 | 实现数 | 功能可测 | 基准可测 | 建议动作 |
|---|---|---:|:---:|:---:|---|
| **A1.** Go runtime 常规系统调用包装（仅命名空间冲突/`hackmode`/跨目录 include） | A 类 | 17 | 是 | 是 | **立即解决**（套用 A 批模板） |
| **A2.** 缺同源辅助函数/CPU 标志开关的核心计算与安全汇编 | A 类 | 3 | 是 | 是 | **立即解决**（高价值双架构闭环） |
| **B1.** 进程/线程终止类系统调用（`SYS_exit_group` / `SYS_exit`） | B 类 | 4 | 是 | 否（语义豁免） | **推荐解决功能测试**，单列基准豁免 |
| **B2.** 纯用户态非 Go 调用约定/信号帧跳板 | B 类 | 3 | 是（需跳板/信号） | 部分（仅 2 项） | **仅推荐解决 `signalHandler`**；另 2 项低 ROI |
| **B3.** 零外部符号但依赖外部 JIT 拦截的指令序列（`valgrindClientRequest`） | B 类 | 1 | 仅无 Valgrind 退化路径 | 仅 NOP 耗时 | **不建议无 Valgrind 强行解决** |
| **C1.** 真实硬件特权指令（CPL0/EL1）与 x86 端口 I/O | C 类 | 46 | 否 | 否 | **不应解决**，维持子进程故障取证/blocked |
| **C2.** Sanitizer（ASan/LSan/MSan）与 Race/TSan Runtime Thunk | C 类 | 19 | 否 | 否 | **不应解决** |
| **C3.** 上游原汇编真实缺陷、对齐契约缺陷与过时 Go 版本 ABI 偏移 | C 类 | 8 | 已暴露失败/未决 | 不适用/限对齐路径 | **绝不洗绿**，保留 `failed`/`unresolved` 记录 |
| **C4.** gVisor ptrace/systrap 被控桩与破坏线程上下文/KVM 崩溃入口 | C 类 | 11 | 否 | 否 | **不应解决** |
| **C5.** 纯微架构提示 / 寄存器空操作 / 64 位不可观测语义 | C 类 | 8 | 否（无断言判据） | 仅纯耗时（非功能） | **不应混入功能通过** |
| **C6.** 已删除 Go 历史 runtime 符号 / cgo 启动胶水（仅 2–3 条指令） | C 类 | 4 | 否（造桩即伪覆盖） | 否 | **不应解决** |
| **合计** | — | **124** | — | — | — |

---

### 一、A 类：明确可以解决，建议优先推进（20 个实现）

这 20 项的全部 `.s` 原件均**不含 `//go:build` 注释**（`memmove_amd64.s` 仅含旧式 `// +build !plan9`，实测不触发 `cmd/asm` 的 `misplaced //go:build` 错误），在普通 Linux 用户态均可安全执行并具有客观独立的期望值判据。

#### A1. Go runtime 常规 Linux 系统调用包装（17 个实现）

- **真实根因**：原 `.s` 使用包限定符号 `TEXT runtime·<sym>(SB)`，直接编译触发 Go 1.26 链接器 `duplicated definition of symbol runtime.<sym>`。其中 `linux_biscuit` 的 amd64 版本额外读取 `runtime·hackmode(SB)`（并条件跳转 `·hack_*`）；另有 4 项的 arm64 入口为跨目录 shim（`#include "../linux_biscuit/*_arm64.s"`），受 Go 1.26 相对路径解析限制。
- **成熟解法（复用 `optimize-20261223` A 批模板）**：
  1. 在版本目录下新建 `isolated/standalone/` 独立模块（非 `runtime` 包名），将解析后的真实正文逐字节复制为 `_body_{amd64,arm64}.s`（下划线前缀防直接编译），并本地化 `include/*.h`；
  2. `entry_{amd64,arm64}.s` 仅做 `#define runtime·<sym> ·<sym>` 与 `#include "_body_*.s"`；
  3. 对 `linux_biscuit` amd64 版本，额外 `#define runtime·hackmode ·hackmode` 绑定至测试包零值变量（走真实 `SYSCALL` 分支），并为不可达的 `·hack_mmap`/`·hack_munmap`/`·hack_futex` 提供占位符号（与 A 批已验收通过的 `sigaltstack/linux_biscuit` 完全一致）。

| 函数 | 版本路径 | 实现 ID | 架构 | 特殊装配点与独立判据 / 基准设计 |
|---|---|---|---|---|
| `open` | `amd64_arm64/open/linux_tango_and_cloudflare_go` | `v_942e6564a9ca5c5a` | amd64, arm64 | 已 `/tmp` 实证可行；测 `O_WRONLY` 读写校验、不存在路径返回 `-1`；基准 `open("/dev/null")` + `close` 或失败路径测纯开销 |
| `sysMmap` | `amd64_arm64/sysMmap/linux_tango_and_cloudflare_go` | `v_a31afa09c8a6b8c0` | amd64, arm64 | 匿名页读写 + `len=0` 返回 `EINVAL(22)`；基准用 `mmap+munmap` 或短页映射 |
| `sysMmap` | `amd64/sysMmap/linux_biscuit` | `v_ae09ba76aae14dde` | amd64 | 需 `hackmode=0` + `·hack_mmap` 占位；同上 |
| `sysMunmap` | `amd64_arm64/sysMunmap/linux_tango_and_cloudflare_go` | `v_4d858184139e07d9` | amd64, arm64 | 释放后同址重映射校验；基准采用预映射页池 + 批间 `StopTimer/StartTimer` 补页 |
| `sysMunmap` | `amd64/sysMunmap/linux_biscuit` | `v_6ab226d876157bd3` | amd64 | 需 `hackmode=0` + `·hack_munmap` 占位；同上 |
| `timer_settime` | `amd64_arm64/timer_settime/linux_golang_go` | `v_ef8f86f943543b3a` | amd64, arm64 | 除非法 `timerid=-1` 返回 `-EINVAL` 外，用 raw `SYS_timer_create`/`timer_gettime`/`timer_delete` 测真实 POSIX timer 装载与回读；基准对已创建零定时器幂等 disarm |
| `rt_sigaction` | `amd64_arm64/rt_sigaction/linux_golang_go` | `v_42c6a4ab64802589` | amd64, arm64 | arm64 跨目录 shim 需本地化；子进程隔离 + `size=8`（A 批 `sysSigaction` 同口径，测 query/SIG_IGN/restore 及非法 size 返回 `-EINVAL`）；基准 `new=nil` 纯查询 |
| `rt_sigaction` | `amd64_arm64/rt_sigaction/linux_biscuit` | `v_95564e9defbd4b70` | amd64, arm64 | amd64 需 `hackmode=0`；同上 |
| `rtsigprocmask` | `amd64_arm64/rtsigprocmask/linux_golang_go` | `v_fec3e52c47a824ee` | amd64, arm64 | arm64 跨目录 shim 需本地化；**纠偏**：历史测试传 `size=0` 才触发 `MOVL $0xf1, 0xf1` 故意崩溃！传入合法 `size=8` 时，`new=nil, old=&oldSet` 为安全纯查询（可安全基准），子进程内还可验证阻塞/解除 `SIGUSR1` 及 `size=0` 崩溃路径 |
| `rtsigprocmask` | `amd64_arm64/rtsigprocmask/linux_biscuit` | `v_6900da8e4a708881` | amd64, arm64 | amd64 需 `hackmode=0`；同上 |
| `futex` | `amd64_arm64/futex/linux_golang_go` | `v_403b113f92fbd773` | amd64, arm64 | arm64 跨目录 shim 需本地化；测 `FUTEX_WAKE` 无等待者返回 0、`FUTEX_WAIT` 值不匹配返回 `-11 (-EAGAIN)`、双线程真实 wait/wake；基准测 `FUTEX_WAKE` |
| `futex` | `amd64_arm64/futex/linux_biscuit` | `v_581c90d51c33925f` | amd64, arm64 | amd64 需 `hackmode=0` + `·hack_futex` 占位；同上 |
| `madvise` | `amd64_arm64/madvise/linux_tango_and_cloudflare_go` | `v_7c3ea4b9f6832579` | amd64, arm64 | `MADV_NORMAL` 返回 0、`MADV_DONTNEED` 匿名页清零可观测、非法地址返回负 errno；基准测 `MADV_NORMAL` |
| `madvise` | `amd64_arm64/madvise/linux_golang_runtime_reading` | `v_3ac689c1eb7a3917` | amd64, arm64 | arm64 跨目录 shim 需本地化；虽为 void 返回，但 `MADV_DONTNEED` 匿名页清零提供强可观测副作用 |
| `madvise` | `amd64_arm64/madvise/linux_biscuit` | `v_d228bce0f53dd38f` | amd64, arm64 | amd64 需 `hackmode=0`；同上 |
| `raise` | `amd64_arm64/raise/linux_golang_go` | `v_e5b152c7f8fc3742` | amd64, arm64 | 子进程内测 `raise(SIGUSR1)`（默认行为下父进程断言 `WaitStatus.Signal() == SIGUSR1`，或在阻塞 `SIGUSR1` 后用 `rt_sigpending` 验证本线程信号挂起）；基准调用 POSIX 无害空信号 `raise(0)`（`tgkill(pid, tid, 0)`） |
| `raise` | `amd64_arm64/raise/linux_biscuit` | `v_c24dd31d2adf8c10` | amd64, arm64 | 同上（`tkill(tid, 0)` / `SIGUSR1`） |

#### A2. 缺同源辅助函数或 CPU 特性开关的核心汇编（3 个实现）

| 函数 | 版本路径 | 实现 ID | 架构 | 真实根因与实证可行方案 |
|---|---|---|---|---|
| `memmove` | `amd64_arm64/memmove/linux_biscuit` | `v_8ceeb9253d6d956e` | amd64, arm64 | ARM64 在 D11 已 PASS（12.64 ns/op）。AMD64 含 521 行核心拷贝逻辑，仅引用 `runtime·useAVXmemmove(SB)` 与 `runtime·support_erms(SB)` 两个布尔变量（且 `.s` 用旧式 `// +build !plan9`，不触发 `misplaced //go:build`）。已在 `/tmp` 实证：`entry_amd64.s` 增加两行 `#define` 重绑定至测试包 `bool` 变量，覆盖 `{false,true}×{false,true}` 四条分派路径及重叠/非对齐/全长度梯度，0.003s 全绿。 |
| `memmove` | `amd64_arm64/memmove/linux_golang_runtime_reading` | `v_de704f4eb19e3e78` | amd64, arm64 | ARM64 在 D11 已 PASS（26.67 ns/op）；AMD64 与上同模式，可双架构完整闭环。 |
| `secretEraseRegisters` | `amd64_arm64/secretEraseRegisters/linux_tango` | `v_98f3c0e487683257` | amd64, arm64 | 原切片仅 2–3 条指令后尾跳同文件 `·secretEraseRegistersMcall(SB)`（位于上游 `bytedance/tango/src/src/runtime/secret_{amd64,arm64}.s`）。核对上游源码确认：arm64 零额外外部符号，amd64 仅读 `internal∕cpu·X86` 的 AVX/AVX512 偏移（与 pilot `Compare`、B 批 `Index*` 方案完全一致）；且显式保留 `BP`/`SP`/`g`/`R18`/`LR`，用户态完全安全。按 B 批方式恢复同源 `secretEraseRegistersMcall` 并配小型测试汇编探测跳板（预填非零哨兵寄存器 → 调目标 → 写回结构体断言全部归零），即可实现强验证与直接基准。 |

---

### 二、B 类：技术上可解，但存在口径限定或低 ROI，需按目标取舍（8 个实现）

#### B1. 进程/线程终止类系统调用——功能测试明确可解，微基准受终止语义限制（4 个实现，推荐解决功能部分）

| 函数 | 版本路径 | 实现 ID | 架构 | 真实根因与解决方案 | 基准限制 |
|---|---|---|---|---|---|
| `exit` | `amd64_arm64/exit/linux_tango_and_cloudflare_go` | `v_accd4f999370f65a` | amd64, arm64 | D10 串行误分类；实为 `runtime·exit` 重定义 + arm64 跨目录 shim。用 `isolated/standalone/` 解除冲突，子进程重执行 `exit(7)`（`SYS_exit_group`），父进程断言退出码 == 7（并测多退出码 0/7/42）。 | `exit_group` 每次调用销毁进程，无法做单函数 `b.N` 紧循环微基准，需按语义豁免。 |
| `exit` | `amd64_arm64/exit/linux_biscuit` | `v_b52115a8f8cfc073` | amd64, arm64 | 同上，amd64 额外加 `hackmode=0` + `·hack_exit` 占位。 | 同上。 |
| `sys_exit` | `amd64_arm64/sys_exit` | `v_af4d9fb0d0b43596` | amd64, arm64 | **根因查明**：原件调用 **`SYS_exit`（amd64=60 / arm64=93，单线程退出）**而非 `SYS_exit_group`（231/94），源自单线程裸机仿真框架 `tamago`。在多线程 `go test` 子进程中直调 `sys_exit(42)` 只杀死当前 OS 线程，`main`/`sysmon` 线程继续死等导致 600s 超时（D12 日志实证 amd64 与 arm64 均出现 `exit=124` 超时）。**解法**：在子进程内通过 `syscall.RawSyscall(SYS_CLONE, SIGCHLD, 0, 0)` 派生**严格单线程子进程**，在单线程子进程中直接调用 3 指令 `NOSPLIT` 的 `sys_exit(42)`，内核即以精确退出码 42 结束该子进程，`waitpid` 100% 确定性通过，彻底消除挂起。 | 同上。 |
| `exitThread` | `amd64_arm64/exitThread/linux_golang_go` | `v_79a2d577e52436e4` | amd64, arm64 | 双重卡点均在用户态可解：① `interface.go` 导入 `internal/runtime/atomic` 不可外部编译，在 `isolated/standalone/` 中用 ABI 等价声明 `func exitThread(wait *uint32)`（原 `.s` 仅做 `MOVL $0, (AX)` / `STLRW R1, (R0)`）并重绑定 `runtime·exitThread`；② 在子进程内用 `MAP_SHARED` 匿名页置 `*wait = 1`，经单线程 `clone(SIGCHLD)` 调用 `exitThread(wait)`，父进程 `waitpid` 断言退出码 0 且 `*wait == 0`（同时验证原子清零与线程退出）。 | 同上。 |

#### B2. 纯用户态非 Go 调用约定 / 信号帧跳板（3 个实现：仅推荐解决 `signalHandler`）

- **推荐解决（1 项）**：
  - `signalHandler`（`amd64_arm64/signalHandler`，`v_b2781192372da505`，amd64/arm64）：源码实证其**不含任何特权指令，也无需触发真实 OS 信号**。它按 Linux `SA_SIGINFO` 寄存器约定接收 `DI/R0=sig`、`SI/R1=*siginfo_t`、`DX/R2=*ucontext_t`，检查 `ucontext` 中 `RIP/PC` 是否落入 7 段 `safecopy` 保护区间，若命中则将 `RIP/PC` 改写为对应 `handle*Fault` 并写入 `si_addr` 和 `sig` 后正常 `RET`，否则跳转到 `savedSigSegVHandler`/`savedSigBusHandler`。通过一个小型测试汇编跳板（装载 `DI/SI/DX` 或 `R0/R1/R2`）+ 伪造 `siginfo_t`/`ucontext_t` 内存缓冲区 + 恢复上游 `safecopy` 区间/回调符号（位于 `go-asm-corpus-extracted/projects/gvisor/gvisor/src/pkg/safecopy/`），可 100% 确定性覆盖全部 7 条故障分发路径与 2 条 fallback 跳转路径，且支持直接微基准（难度与 C 批 `afterGoFunctionCallEntrypoint`/`stubCall` 相当，代码量 ~140 行×2 架构，价值高）。
- **不建议优先投入（2 项，低 ROI）**：
  - `retjmp`（`amd64/retjmp`，`v_26b2ffd307bb9530`）：被原表误归为特权指令，实为仅 3 条纯用户态栈清理指令（`MOVQ 8(SP), BP; ADDQ $0x10, SP; RET`）。虽可写测试跳板构造 16B 假帧验证并基准，但仅 3 条指令且强耦合 `callWithSignalFrame` 内部帧布局，投入产出比低。
  - `sigreturn__sigaction`（`amd64/sigreturn__sigaction`，`v_2b99366e301601a1`）：被原表误归为特权指令，实为 Linux `SA_RESTORER` 信号返回蹦床（`MOVQ $15, AX; SYSCALL; INT $3`）。虽可在子进程内通过 `rt_sigaction(SIGUSR1, SA_RESTORER)` 配合极简汇编 handler 实测信号返回，但无法单函数微基准、极易与 Go runtime 信号栈交互脆弱，不建议为 2 条指令做高风险工程投入。

#### B3. 零外部符号但强依赖外部 JIT 拦截的指令序列（1 个实现：无 Valgrind 不应强解）

- `valgrindClientRequest`（`amd64_arm64/valgrindClientRequest`，`v_6b5d2844999866e8`，amd64/arm64）：
  - 与其余 16 项 Sanitizer 用例不同，其汇编正文**零外部符号依赖**（无 `asancall<>`，无 C 库链接）。
  - 虽在 `/tmp` 实证 `go tool asm -D runtime·valgrindClientRequest=·valgrindClientRequest` 可以绕过 `//go:build valgrind` 在 `#include` 时的 `misplaced //go:build` 限制以及 `runtime` 符号重定义，但**在未安装 Valgrind 的机器上，它的全部指令（`ROLQ 3/13/61/51; XCHGQ BX,BX` / `ROR 3/13/51/61; ORR R10,R10`）在硬件 CPU 上仅是恒等 NOP 序列，返回值恒为 0**。
  - **结论**：除非测试环境专门引入 Valgrind 并在 `valgrind` 下运行测试二进制以断言 `VG_USERREQ__RUNNING_ON_VALGRIND(0x1001) == 1`，否则绕过构建只测“返回 0”属于低价值退化验证，不建议纳入常规离线单测目标。

---

### 三、C 类：明确不应该尝试在当前测试体系下解决（96 个实现）

#### C1. 真实硬件特权指令（CPL0/EL1）与 x86 端口 I/O（46 个实现）

- **细分构成**（剔除原表误归类的 5 项后，全部 46 项均经逐文件 `.s` 核验）：
  - **控制寄存器 CR0/CR2/CR3/CR4 读写与初始化（14 项）**：`ActivePDT`, `Cr2`, `Lcr0`, `Lcr3`, `Lcr4`, `Rcr0`, `Rcr2`, `Rcr3`, `Rcr4`, `ReadCR2`, `SwitchPDT`, `avxInit`（含 `XSETBV`）, `sseInit`, `trapret`（兼缺 `·_trapret`）。
  - **中断开关 / 停机 / TLB / IDT / SWAPGS 内核态入口（13 项）**：`Cli`, `DisableInterrupts`, `EnableInterrupts`, `Pushcli`, `Popcli`（`POPFQ` 在 CPL3 不触发 `#GP`，但 CPU 硬件按 Intel SDM 规定**静默忽略 IF/IOPL 恢复**，核心语义不可观测）, `FlushTLBEntry`, `Invlpg`, `Halt`（`amd64/Halt`：`CLI; HLT`）, `Halt`（`amd64_arm64/Halt`：amd64 `HLT` + arm64 `MRS CPACR_EL1`/`WFI`）, `installIDT`（`LIDT`）, `_Gscpu`（`SWAPGS`）, `_sysentry`（`SWAPGS` 切内核栈）, `_userint`（`CLI` + 假 trapframe）。
  - **MSR 读写（5 项）**：`Rdmsr`, `ReadMSR`, `WriteMSR`, `rdmsr`, `wrmsr`。
  - **x86 硬件端口 I/O（10 项）**：`In8`, `In16`, `In32`, `Inb`, `Inl`, `Out8`, `Out16`, `Out32`, `Outb`, `Outl`。
  - **调试寄存器 DR0/DR6/DR7（4 项）**：`rdDR6`, `wrDR0`, `wrDR6`, `wrDR7`。
- **为何不应尝试解决**：
  - Linux 普通用户态（CPL3/EL0）下由 CPU 硬件强制阻断（`#GP`→`SIGSEGV` 或静默忽略），脱离裸机内核/QEMU 整机系统态不存在合法的“成功期望值”。
  - 特别说明 10 项端口 I/O：尽管在 root 下理论上可用 `iopl(3)`/`ioperm` 放开 CPL3 执行权限，但在云 VM 或宿主 Linux 上直接对任意硬件端口做真实 `IN`/`OUT` 既危险（可触发设备异常或被 SecureBoot/lockdown 拒绝）又无跨机稳定的期望值，**绝不应**通过提权强行跑通。
  - 现有“子进程执行并断言故障/SIGSEGV、父进程存活”的取证测试已是用户态上限，维持 `blocked` 即正确终态。

#### C2. Sanitizer（ASan/LSan/MSan）与 Race/TSan Runtime Thunk（19 个实现）

- **细分构成**：
  - **ASan / LSan（8 项）**：`asanpoison`, `asanregisterglobals`, `asanunpoison`, `doasanread`, `doasanwrite`, `lsandoleakcheck`, `lsanregisterrootregion`, `lsanunregisterrootregion`（均位于 `amd64_arm64/*/linux_tango*`）。
  - **MSan（6 项）**：`domsanread`, `msanfree`, `msanmalloc`, `msanmove`（`linux_ehoney`、`linux_tango`）, `msanwrite`。
  - **Race / TSan（5 项）**：`racewritepc`, `racewriterangepc1`（原在 sanitizer 类）+ `racefuncenter`, `racereadpc`, `racereadrangepc1`（原在 race 类）。
- **为何不应尝试解决**：
  - **四重死锁**：① 函数体本身仅做 2–4 条参数寄存器装载，核心执行全委托给未收录的静态跳板 `asancall<>`/`msancall<>`/`racecalladdr<>`/`racefuncenter<>` 及外部 C 运行时符号 `__asan_*`/`__msan_*`/`__lsan_*`/`__tsan_*`；② 含 `//go:build asan`/`msan` 的原件在 `#include` 包装时触发 `cmd/asm` 硬错 `misplaced //go:build comment`，直接加 `-tags` 又与 Go 1.26 `runtime` 重定义冲突；③ 构建 `-asan`/`-msan`/`-race` 强依赖 cgo 与 C 编译器插桩运行库（远程机无 `libasan`/`libmsan`），突破空白离线 Go 测试边界；④ 即使通过 `-asmflags=-D` + 伪造假 C 桩函数强行链接，验证的也只是“2 条 `MOV` 跳进测试假桩”，完全失去检验 sanitizer 语义的意义。

#### C3. 上游原汇编真实缺陷、对齐契约缺陷与过时 Go 版本 ABI 硬编码（8 个实现）

这 8 项是**最不应该试图“在测试侧解决/变绿”的一类**——它们证明了语料中客观存在的上游缺陷或版本兼容性断裂：

| 子类 | 函数 | 版本路径 | 实现 ID | 经源码/反汇编/DWARF 确认的真实缺陷 | 正确处置方式 |
|---|---|---|---|---|---|
| 原汇编确定性 Bug | `BinarySearch` | `amd64/BinarySearch` | `v_13665865f349f92b` | `BinarySearch_amd64.s:32-36` `right` 分支仅推进基址 `arr+0(FP)` 不缩短 `len+8(FP)`，必然越界读/崩溃。 | 维持 `failed`，不改原件 |
| 原汇编确定性 Bug | `SyscallWrite_Linux` | `amd64/SyscallWrite_Linux` | `v_2c0ce4a4ac95df99` | **纠偏**：原件第 13 行写 `MOVQ AX, ret+0(FP)`（应为 `ret+24(FP)`），覆写参数 `fd` 且未写返回槽，非 Go 1.26 工具链问题。 | 维持 `failed`（从原表 `工具链观察` 迁出），不改原件 |
| 原汇编确定性 Bug | `getCPUID70` | `amd64/getCPUID70` | `v_a3c0b82fdc4957e2` | **纠偏**：除 `function_test.go:103` 将 RDPID 错写成 ECX bit 17（应为 bit 22）外，**原件 `getCPUID70_amd64.s:6-7` 用 `MOVD` 实际汇编为 8 字节 `MOVQ`，第 7 行 `MOVQ CX, 0xc(SP)` 越界踩踏调用者栈帧 4 字节**，直接把 `BenchmarkGetCPUID70` 的循环变量 `i` 每轮清零造成 600s 死循环！ | 维持 `failed`（从原表 `主机/环境兼容` 迁出）；若后续整理测试，只应修正 bit 17→22 并加栈哨兵精准暴露 4B 栈溢出，**绝不掩盖缺陷** |
| 原汇编确定性 Bug | `RaceUncheckedAtomicCompareAndSwapUintptr` | `amd64_arm64/RaceUncheckedAtomicCompareAndSwapUintptr/linux_yaklang` | `v_464dede57e6ac016` | ARM64 原件第 23–24 行 `MOVD old+8(FP), R1` 后紧接 `MOVD new+16(FP), R1` 覆写 `R1`，`STLXR R2, (R0), R3` 写入未装载的 `R2`（AMD64 通过，ARM64 必败）。 | 维持 `failed`，不改原件 |
| 原汇编确定性 Bug | `sub` | `amd64_arm64/sub` | `v_a1e3664b33dfd063` | ARM64 原件第 18 行 `SUB R0, R1, R0` 按 Plan 9 ARM64 语义计算 `R1 - R0 = y - x` 而非 `x - y`（`13 - 5 = -8`，AMD64 通过，ARM64 必败）。 | 维持 `failed`，不改原件 |
| 原汇编对齐缺陷 | `bytesSSE2mini` | `amd64/xorBytesMini` | `v_c72beeefd3c2f2c4` | 第 37 行 `XORPD (SRC1)(POS*1), X0` 强制 `src1` 16B 对齐，未对齐 `size>=16` 触发 `SIGSEGV`，与上游公开 `[]byte` 契约矛盾。 | 测试已完备（对齐通过 + 未对齐子进程探针留证），维持 `unresolved`，**绝不删探针洗绿** |
| 原汇编对齐缺陷 | `eia256RoundTag16` | `amd64_arm64/eia256RoundTag16` | `v_ec6ad794bd8c035a` | AMD64 AVX 路径第 249 行 `VMOVDQA XDIGEST, (AX)` 强制 `tag` 16B 对齐（SSE 与 ARM64 路径通过），Go `*uint32` 无语言级 16B 对齐保证。 | 同上，维持 `unresolved` |
| 过时 Go ABI 偏移 | `goid` | `amd64_arm64/goid/linux_yaklang` | `v_f5cbf8d523a84814` | 原件 `goid_{amd64,arm64}.s` 仅标 `//go:build go1.23`（缺上界 `!go1.25`）并硬编码 `GOID_OFFSET 160`；Go 1.26.10 DWARF 实证 `runtime.g.goid` 已移至偏移 **`152`**，偏移 **`160`** 现为 `schedlink`（运行中 goroutine 恒为 0）。 | 维持 `failed`（标注 Go 1.26 ABI 漂移），不改原件，不把期望改成 0 |

#### C4. 外部 ptrace/systrap 被控桩与破坏线程上下文/KVM 崩溃入口（11 个实现）

- **gVisor ptrace / systrap 被控子进程桩（8 项）**：
  - `initStubProcess`（`amd64_arm64/initStubProcess`）：需上游预映射 syscall 页、线程迁移与 sentry 共享内存消息循环，直调必然挂起或 `exit_group`。
  - `stub`（`amd64_arm64/stub`）：仅能在单线程 fork 子进程中被 ptrace attach，以 `R15`/`R7` 传期望 PPID 并向自身发 `SIGSTOP`。
  - `syscallLoop`（`amd64_arm64/syscallLoop`）：`SYSCALL; JMP start` 无限死循环，依赖 tracer 拦截改写 `AX`/PC。
  - `touch`（`amd64_arm64/touch`）：解引用寄存器入参 `0(AX)`/`0(R8)` 后无限循环 `SYS_GETPID`，依赖 tracer 改写寄存器。
  - `twiddleRegsSyscall`（`amd64_arm64/twiddleRegsSyscall`）：按位取反全部通用寄存器（含 `SP`）后无条件 `SYSCALL` 且永不返回。
  - `twiddleRegsFault`（`amd64_arm64/twiddleRegsFault`）：按位取反全部通用寄存器（含 `SP`/`TPIDR_EL0`）后 `JMP AX`/`JMP (R6)` 故意触发访存故障供 tracer 断言。
  - `loadSSInt3`（`amd64/loadSSInt3`）：从 `AX` 装入段寄存器 `SS` 后故意执行 `INT $3` 触发 `SIGTRAP` 供 ptrace 检查。
  - `loadSSSyscall`（`amd64/loadSSSyscall`）：从 `AX` 装入 `SS` 后无条件 `SYSCALL` 供 ptrace 检查。
- **破坏进程 TLS / 信号帧 / KVM 崩溃回溯栈的不可恢复入口（3 项）**：
  - `settls`（`amd64/settls/linux_golang_go`）：寄存器传参 `DI` 执行 `arch_prctl(ARCH_SET_FS)` 覆写当前线程 FS 基址，会直接破坏 Go runtime 的 `FS:-8`（`g` 指针）定位导致崩溃；仅用于进程 `_rt0` 初始化阶段。
  - `Sigreturn`（`amd64/Sigreturn`）：将 `SP` 切到 `sigframeAddr` 后执行 `SYS_rt_sigreturn` 恢复内核态构造的信号帧，且依赖外部类型 `gvisor.dev/gvisor/pkg/sentry/arch.UContext64`。
  - `dieTrampoline`（`amd64_arm64/dieTrampoline`）：gVisor KVM bluepill 仅 3 条指令的崩溃蹦床，向栈中压入伪造 guest RIP 后无条件尾跳 `·dieHandler(SB)`（上游直接 `throw` 终止进程），破坏调用栈且永不返回。
- **为何不应尝试解决**：这些函数的全部语义建立在“被外部 tracer 拦截控制”或“故意破坏栈/TLS/全部寄存器且不返回”之上，完全不存在独立函数调用契约。在单函数目录下重写一套微型 ptrace tracer 或 KVM 异常恢复框架，既远超 `plan9-asm` 定位，也极易受宿主内核 ptrace 策略（`yama.ptrace_scope`）影响而脆弱不堪。

#### C5. 纯微架构提示 / 寄存器空操作 / 64 位不可观测操作（8 个实现）

- **明细**：
  - **纯 CPU 微架构提示（4 项）**：`Htpause`（单条 `PAUSE`）、`spinHint`（8×`PAUSE`/`YIELD`）、`spinloop`（单条 `PAUSE`/`YIELD`）、`PrefetchN`（循环 `PREFETCHT1`/`PRFM PLDL2KEEP`）。
  - **丢弃返回值的调度提示（1 项）**：`osyield`（`amd64_arm64/osyield/linux_golang_go`，`SYS_sched_yield` 丢弃返回值，D08 已证实 isolated 可链接且 exit=0，但无可断言状态变化）。
  - **被调用约定吞没或 64 位架构不生效的极简寄存器操作（3 项）**：`SetAX`（`MOVQ val+0(FP), AX; RET`，仅写 caller-saved `AX` 即返回，Go 调用侧不可见）、`fs_null` 与 `gs_null`（`POPQ FS`/`POPQ GS` 装入 null selector；x86-64 长模式下不清除隐藏 `FS.base`/`GS.base`，历史实测在子进程中结果不稳定且语义不可观测）。
- **为何不应尝试解决（功能维度）**：
  - 这些指令按 ISA/Linux 规格本身就没有架构级返回值或内存状态变更，无法按方案 §6.1 构造非同义反复的功能断言；将其标记为 `passed` 会拉低全库“功能通过”的含金量。
  - **工程补充说明**：如果未来业务确有需要采集 `PrefetchN`、`spinHint`、`Htpause`、`spinloop`、`osyield` 的**编译兼容性或指令周期基准**，应单独设立 `smoke/hint-only` 状态列，明确标注“无功能断言，仅编译与耗时观测”，不要混入 `passed`。

#### C6. 已删除的 Go 历史内部符号与 cgo 启动胶水（4 个实现）

- **明细**：
  - `Addrs`（`amd64/Addrs`，`go-qml/qml`，Go 1.4 时代）：仅 2 条指令取 `$runtime·main(SB)` 与 `$runtime·main_main(SB)` 地址；Go 1.26 中 `runtime.main` 仅提供 `ABIInternal`（ABI0 引用链接失败），`runtime.main_main` 已不存在。
  - `supportsAVX`（`amd64/supportsAVX`）与 `supportsAVX2`（`amd64/supportsAVX2`）：源自 Go 1.7 `x/crypto/blake2b`，各仅 2 条指令读取 Go 1.11 起已删除的 `runtime·support_avx(SB)` / `runtime·support_avx2(SB)`。
  - `set_crosscall2`（`amd64_arm64/set_crosscall2`，Go `runtime/cgo`）：仅 3 条指令将未收录静态符号 `$crosscall2_trampoline<>(SB)` 存入 `_crosscall2_ptr(SB)` 指向的 C 指针槽，强依赖 cgo 构建链与 `crosscall2`/`runtime·cgocallback`。
- **为何不应尝试解决**：
  - `Addrs` 在 Go 1.26 链接器层面就不存在合法目标符号。
  - `supportsAVX`/`supportsAVX2`/`set_crosscall2` 虽可通过 `#define` 或假变量强行通过链接，但**与 `memmove` 有本质区别**：`memmove` 重绑定两个开关是为了驱动 500+ 行核心内存拷贝算法；而这 3 项**整个函数体本身就是那 1 次历史全局符号读写/指针赋值**，用测试假符号替代后沦为“测试先写 `mock=true`，再调 2 条指令读出 `true` 断言相等”的典型伪覆盖，明确违背方案 §3 第二步原则，不应推进。

---

## 5. 原表 16 个分类与新处置分级的完整对照表（124 项 100% 核销）

为便于对照 [remaining-issues.md](remaining-issues.md) 的原始汇总表逐项核销，下表列出原 16 类到本文 A/B/C 三级处置的精确拆分（总计 124 项，零遗漏、零重复）：

| 原表分类（`remaining-issues.md`） | 原数量 | → A 类（明确可解） | → B 类（有条件可解） | → C 类（不应解决） | 拆分说明 |
|---|---:|---:|---:|---:|---|
| 特权/内核上下文 | 51 | 0 | 2 (`retjmp`, `sigreturn__sigaction`) | 49 (C1: 46 + C4: 3) | 46 项为真特权/端口 I/O；`Sigreturn`/`loadSSInt3`/`twiddleRegsFault` 归 C4；`retjmp`/`sigreturn__sigaction` 为纯用户态跳板但低 ROI |
| sanitizer/工具构建环境 | 17 | 0 | 1 (`valgrindClientRequest`) | 16 (C2) | 16 项 ASan/LSan/MSan/Race thunk 归 C2；`valgrindClientRequest` 零外部符号但缺 Valgrind JIT 仅退化为 NOP |
| 与 Go runtime 符号冲突/缺失 | 10 | 10 (A1) | 0 | 0 | **全部可解**（含纠偏后的 `open` 及 `rtsigprocmask` 合法 `size=8` 路径、`raise` 子进程+`raise(0)` 基准） |
| 语料缺失符号/类型 | 10 | 5 (A1: `sysMmap`/`sysMunmap` biscuit; A2: `memmove`×2, `secretEraseRegisters`) | 2 (B1: `exitThread`; B2: `signalHandler`) | 3 (C4: `dieTrampoline`; C6: `supportsAVX`/`AVX2`) | 差异极大，必须按“缺同源核心依赖 vs 缺已删除历史符号”精细切分 |
| race 构建环境 | 8 | 0 | 0 | 8 (C2: 3 + C4: 5) | 仅 3 项为真 race thunk；另 5 项实为 gVisor ptrace/systrap 桩 |
| 语义不可观测/纯提示 | 8 | 0 | 0 | 8 (C5) | 全部无确定性功能断言判据，不应混入功能通过 |
| 运行异常/取证受阻 | 8 | 5 (A1: `futex`×2, `madvise`×3) | 3 (B1: `exit`×2, `sys_exit`) | 0 | 7 项为 D10 CSV 串行误归；`sys_exit` 为单线程 `SYS_exit` 语义，单线程 `clone(SIGCHLD)` 可解功能 |
| failed：既有 ARM64 失败（非本轮范围） | 2 | 0 | 0 | 2 (C3) | 均为真实 ARM64 原汇编缺陷（`RaceUncheckedAtomicCompareAndSwapUintptr`, `sub`） |
| 寄存器调用约定 | 2 | 0 | 0 | 2 (C4) | `loadSSSyscall`（ptrace 桩）、`settls`（覆写线程 FS 破坏 Go TLS） |
| 未决：疑似原实现问题/对齐假设 | 2 | 0 | 0 | 2 (C3) | 测试已完备，暴露原汇编 16B 对齐缺陷，绝不删探针洗绿 |
| cgo 依赖 | 1 | 0 | 0 | 1 (C6) | `set_crosscall2`，3 指令 cgo 胶水 |
| failed：主机/环境兼容（非汇编缺陷） | 1 | 0 | 0 | 1 (C3) | **重大纠偏**：`getCPUID70` 实为测试 bit 17 笔误 + 原汇编 `MOVD→MOVQ` 4B 栈溢出死循环 Bug |
| failed：疑似真实缺陷/高置信异常信号 | 1 | 0 | 0 | 1 (C3) | `BinarySearch`，原汇编 `right` 分支不缩 `len` 越界读 |
| failed：语义/契约待上游核对 | 1 | 0 | 0 | 1 (C3) | `goid`，Go 1.23 硬编码偏移 160 vs Go 1.26 偏移 152（160 现为 `schedlink`） |
| 工具链观察 | 1 | 0 | 0 | 1 (C3) | **重大纠偏**：`SyscallWrite_Linux` 实为原汇编第 13 行写 `ret+0(FP)`（应为 `ret+24(FP)`） |
| 运行时上下文/上游调用方缺失 | 1 | 0 | 0 | 1 (C6) | `Addrs`，Go 1.4 历史 `runtime.main` ABI0 / `main_main` 符号在 Go 1.26 已不可链接 |
| **合计** | **124** | **20** | **8** | **96** | — |

---

## 6. 建议执行路线与预期收口

如果后续计划发起一轮收尾优化，建议严格限定在**“高确定性、高真实覆盖价值、零伪覆盖”的 25 个实现**内，并在收尾后正式冻结全库基线：

1. **第一批（低成本批量闭环，17 项，功能 + 基准）**：集中处理 **A1 的 17 个 `runtime·*` Linux 系统调用包装**（`open`, `sysMmap`×2, `sysMunmap`×2, `timer_settime`, `rt_sigaction`×2, `rtsigprocmask`×2, `futex`×2, `madvise`×3, `raise`×2）。完全复用 `optimize-20261223` A 批 `isolated/standalone/` 模板，无需新机制探索。
2. **第二批（高价值核心汇编闭环，4 项，功能 + 基准）**：处理 **A2（3 项：`memmove`×2, `secretEraseRegisters`）+ B2 中的 `signalHandler`（1 项）**。这 4 项均为双架构、体量较大且贴近真实业务/运行时语义的高价值汇编。
3. **第三批（终止类系统调用功能闭环，4 项，功能闭环 / 基准豁免）**：处理 **B1（`exit`×2, `sys_exit`, `exitThread`）**，统一用子进程 + 单线程 `clone(SIGCHLD)` 机制消除 `sys_exit` 挂起与 `exitThread` `internal` 导入障碍，报告中单列“功能通过、微基准因终止语义豁免”。
4. **明确止损与基线定型（剩余 99 项）**：
   - 将 **C3 的 8 项**（含纠偏后的 `SyscallWrite_Linux`、`getCPUID70`）正式登记为“**上游原件缺陷 / Go 版本偏移不兼容基线**”（对 `getCPUID70` 仅可修正 `function_test.go` 的 bit 17→22 并加栈溢出探针，使失败信息准确对应真实根因，状态仍为 `failed`）；
   - 将 **C1(46) + C2(19) + C4(11) + C5(8) + C6(4) + B2 低 ROI(2) + B3(1) = 91 项** 正式归档为“**非用户态独立单测范围（永久 `blocked`）**”，不再投入修复成本。
   - 收口后全库可达：**1,200 / 1,299（92.38%）有效闭环**（1,196 双闭环 + 4 功能闭环基准豁免）+ **8 项明确原件缺陷/版本漂移** + **91 项边界外永久阻塞**。
