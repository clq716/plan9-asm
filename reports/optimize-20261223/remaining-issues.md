# plan9-asm 当前剩余测试缺口与失败（2026-12-23）

全语料 1,299 个实现（variant）当前状态：**passed 1,175 / blocked 117 / failed 5 / 未决（疑似原实现问题/对齐假设）2**。

本轮 159 条优化范围（136 实现、191 实现×架构组合）：134 个实现完全通过、2 个实现未决（各 1 个组合）；范围外仍有 124 个问题实现：117 blocked、5 failed、2 未决。

## 剩余问题总览（按实现去重）

| 分类 | 实现数 | 函数数 | 涉及函数 | 涉及项目（前 3） |
|---|---:|---:|---|---|
| 特权/内核上下文 | 51 | 50 | ActivePDT, Cli, Cr2, DisableInterrupts, EnableInterrupts, FlushTLBEntry, Halt, In16, In32, In8, Inb, Inl, Invlpg, Lcr0, Lcr3, Lcr4, Out16, Out32, Out8, Outb, Outl, Popcli, Pushcli, Rcr0, Rcr2, Rcr3, Rcr4, Rdmsr, ReadCR2, ReadMSR, Sigreturn, SwitchPDT, WriteMSR, _Gscpu, _sysentry, _userint, avxInit, installIDT, loadSSInt3, rdDR6, rdmsr, retjmp, sigreturn__sigaction, sseInit, trapret, twiddleRegsFault, wrDR0, wrDR6, wrDR7, wrmsr | bytedance/tango, cloudflare/go, gopher-os/gopher-os 等 7 个 |
| sanitizer/工具构建环境 | 17 | 16 | asanpoison, asanregisterglobals, asanunpoison, doasanread, doasanwrite, domsanread, lsandoleakcheck, lsanregisterrootregion, lsanunregisterrootregion, msanfree, msanmalloc, msanmove, msanwrite, racewritepc, racewriterangepc1, valgrindClientRequest | bytedance/tango, cloudflare/go, golang/go 等 6 个 |
| 与 Go runtime 符号冲突/缺失 | 10 | 7 | open, raise, rt_sigaction, rtsigprocmask, sysMmap, sysMunmap, timer_settime | bytedance/tango, cloudflare/go, golang/go 等 6 个 |
| 语料缺失符号/类型 | 10 | 9 | dieTrampoline, exitThread, memmove, secretEraseRegisters, signalHandler, supportsAVX, supportsAVX2, sysMmap, sysMunmap | BytomDAO/bytom, Golangltd/codeclass, ProjectClash/Clash-Legacy 等 10 个 |
| race 构建环境 | 8 | 8 | initStubProcess, racefuncenter, racereadpc, racereadrangepc1, stub, syscallLoop, touch, twiddleRegsSyscall | gvisor/gvisor, mit-pdos/biscuit, zboya/golang_runtime_reading |
| 语义不可观测/纯提示 | 8 | 8 | Htpause, PrefetchN, SetAX, fs_null, gs_null, osyield, spinHint, spinloop | golang/go, gvisor/gvisor, icexin/eggos 等 8 个 |
| 运行异常/取证受阻 | 8 | 4 | exit, futex, madvise, sys_exit | bytedance/tango, cloudflare/go, golang/go 等 7 个 |
| failed：既有 ARM64 失败（非本轮范围） | 2 | 2 | RaceUncheckedAtomicCompareAndSwapUintptr, sub | bazel-contrib/rules_go, yaklang/yaklang |
| 寄存器调用约定 | 2 | 2 | loadSSSyscall, settls | golang/go, gvisor/gvisor, seccome/Ehoney |
| 未决：疑似原实现问题/对齐假设 | 2 | 2 | bytesSSE2mini, eia256RoundTag16 | Golangltd/codeclass, emmansun/gmsm |
| cgo 依赖 | 1 | 1 | set_crosscall2 | bytedance/tango, cloudflare/go, golang/go |
| failed：主机/环境兼容（非汇编缺陷） | 1 | 1 | getCPUID70 | go-delve/delve |
| failed：疑似真实缺陷/高置信异常信号 | 1 | 1 | BinarySearch | chai2010/advanced-go-programming-book |
| failed：语义/契约待上游核对 | 1 | 1 | goid | yaklang/yaklang |
| 工具链观察 | 1 | 1 | SyscallWrite_Linux | chai2010/advanced-go-programming-book |
| 运行时上下文/上游调用方缺失 | 1 | 1 | Addrs | go-qml/qml |

## 明细（按分类、函数排序）

| 状态 | 分类 | 函数 | 项目 | 版本路径 | 实现ID | 原因摘要 |
|---|---|---|---|---|---|---|
| blocked | cgo 依赖 | set_crosscall2 | bytedance/tango, cloudflare/go, golang/go | amd64_arm64/set_crosscall2 | v_fdd87a447df9ffed | asm:13-14 依赖 _crosscall2_ptr(SB) 与 crosscall2_trampoline<>(SB)（cgo 符号链）；无 cgo 初始化的测试二进制中为 nil，调用将向 nil 写入崩溃 |
| failed | failed：主机/环境兼容（非汇编缺陷） | getCPUID70 | go-delve/delve | amd64/getCPUID70 | v_a3c0b82fdc4957e2 | 既有 function_test.go 断言 CPUID leaf7 ECX.17 RDPID 与 /proc/cpuinfo rdpid 一致，远程 VM 不一致 → FAIL；且 -bench 阶段 BenchmarkGetCPUID70 挂起至 600s timeout；前置 attempt 遗留文件禁止修改 |
| failed | failed：既有 ARM64 失败（非本轮范围） | RaceUncheckedAtomicCompareAndSwapUintptr | yaklang/yaklang | amd64_arm64/RaceUncheckedAtomicCompareAndSwapUintptr/linux_yaklang | v_464dede57e6ac016 |  |
| failed | failed：既有 ARM64 失败（非本轮范围） | sub | bazel-contrib/rules_go | amd64_arm64/sub | v_a1e3664b33dfd063 |  |
| failed | failed：疑似真实缺陷/高置信异常信号 | BinarySearch | chai2010/advanced-go-programming-book | amd64/BinarySearch | v_13665865f349f92b | 汇编 right 分支推进数组基址但不缩短 len，绝对索引越过原切片容量读未受控内存（panic index out of range/SIGSEGV，日志可复现）；left-only 与首中命中为安全子集；最小改动=上游修正 right 分支 len 更新；含原缺陷的镜像参考已写入 _test.go |
| failed | failed：语义/契约待上游核对 | goid | yaklang/yaklang | amd64_arm64/goid/linux_yaklang | v_f5cbf8d523a84814 | GOID_OFFSET=160 与 go1.26 g struct 布局不匹配：goid() 返回 0；最小改动=随附 checkoffset 机制或更新偏移 |
| blocked | race 构建环境 | initStubProcess | gvisor/gvisor | amd64_arm64/initStubProcess | v_4f1e305a13e970df | gvisor systrap initStubProcess 需上游 ptrace/systrap 平台上下文（预映射 syscall 页与线程迁移），用户态直调会执行 SYS_EXIT_GROUP 等设计性终止路径；测试 t.Skip 留档 |
| blocked | race 构建环境 | racefuncenter | mit-pdos/biscuit, zboya/golang_runtime_reading | amd64/racefuncenter | v_7b0f4b5ef73b3450 |  |
| blocked | race 构建环境 | racereadpc | mit-pdos/biscuit, zboya/golang_runtime_reading | amd64/racereadpc | v_7afbb25d472b4bc4 |  |
| blocked | race 构建环境 | racereadrangepc1 | mit-pdos/biscuit, zboya/golang_runtime_reading | amd64/racereadrangepc1 | v_3d18d5ecff8ddc58 |  |
| blocked | race 构建环境 | stub | gvisor/gvisor | amd64_arm64/stub | v_d2ae3b75669d011e | gvisor ptrace stub 设计运行于被 trace 的进程上下文（B11/A02 stubCall 同口径），用户态直调走 SYS_KILL/SIGSTOP 设计性终止；测试 t.Skip 留档 |
| blocked | race 构建环境 | syscallLoop | gvisor/gvisor | amd64_arm64/syscallLoop | v_3c39491b511874d1 | syscallLoop 为单条 SYSCALL 死循环，设计为被 ptrace 中断后由 tracer 改写寄存器；用户态直调永不返回且 AX 未受控；测试 t.Skip 留档 |
| blocked | race 构建环境 | touch | gvisor/gvisor | amd64_arm64/touch | v_e71346dc4f5efc91 | touch 解引用 AX/R8 寄存器（寄存器调用约定）并死循环等待 ptrace 改写，寄存器入参无法从 Go 装载且直调永不返回；测试 t.Skip 留档 |
| blocked | race 构建环境 | twiddleRegsSyscall | gvisor/gvisor | amd64_arm64/twiddleRegsSyscall | v_5d320499dff7e7f1 | twiddleRegsSyscall 以改写的寄存器发出 syscall，设计用于 ptrace 断言场景；需 ptrace 上下文，用户态直调不可控；测试 t.Skip 留档 |
| blocked | sanitizer/工具构建环境 | asanpoison | bytedance/tango, cloudflare/go, golang/go | amd64_arm64/asanpoison/linux_tango_and_cloudflare_go | v_f301a3e545eb0f55 | blocked，三重卡点。卡点1（包装路线，汇编期）：原 asanpoison_amd64.s 第 5 行含 //go:build asan，任何包装 include 都在汇编期失败——../asanpoison_amd64.s:5: misplaced //go:build comment（cmd/asm/internal/asm/parse.go:150-156：sawCode 置位后再出现  |
| blocked | sanitizer/工具构建环境 | asanregisterglobals | bytedance/tango, cloudflare/go, golang/go | amd64_arm64/asanregisterglobals/linux_tango_and_cloudflare_go | v_e2647c54e36aba33 | blocked（D07 sanitizer 口径）：原 .s 含 //go:build asan 构建标签（asanregisterglobals_amd64.s 第 5 行），asan 构建需完整 -asan 插桩工具链与运行时，语料切片无法独立编译；且内核调用 __asan_* 外部符号需 sanitizer 运行时链接。最小改动=上游 asan 环境 |
| blocked | sanitizer/工具构建环境 | asanunpoison | bytedance/tango, cloudflare/go, golang/go | amd64_arm64/asanunpoison/linux_tango_and_cloudflare_go | v_4d5ac16e44483991 | blocked（D07 sanitizer 口径）：原 .s 含 //go:build asan 构建标签（asanunpoison_amd64.s 第 5 行），asan 构建需完整 -asan 插桩工具链与运行时，语料切片无法独立编译；且内核调用 __asan_* 外部符号需 sanitizer 运行时链接。最小改动=上游 asan 环境 |
| blocked | sanitizer/工具构建环境 | doasanread | bytedance/tango, cloudflare/go, golang/go | amd64_arm64/doasanread/linux_tango_and_cloudflare_go | v_081cd697f24d21dd | blocked（D07 sanitizer 口径）：原 .s 含 //go:build asan 构建标签（doasanread_amd64.s 第 5 行），asan 构建需完整 -asan 插桩工具链与运行时，语料切片无法独立编译；且内核调用 __asan_* 外部符号需 sanitizer 运行时链接。最小改动=上游 asan 环境 |
| blocked | sanitizer/工具构建环境 | doasanwrite | bytedance/tango, cloudflare/go, golang/go | amd64_arm64/doasanwrite/linux_tango_and_cloudflare_go | v_eadaa7b6627b702f | blocked（D07 sanitizer 口径）：原 .s 含 //go:build asan 构建标签（doasanwrite_amd64.s 第 5 行），asan 构建需完整 -asan 插桩工具链与运行时，语料切片无法独立编译；且内核调用 __asan_* 外部符号需 sanitizer 运行时链接。最小改动=上游 asan 环境 |
| blocked | sanitizer/工具构建环境 | domsanread | bytedance/tango, cloudflare/go, golang/go 等 6 个 | amd64_arm64/domsanread/linux_tango_and_cloudflare_go | v_68e113e91c16ca1a | blocked（D07 sanitizer 口径）：原 .s 含 //go:build msan 构建标签（domsanread_amd64.s 第 5 行），msan 构建需完整 -msan 插桩工具链，切片无法独立编译；最小改动=上游 msan 环境 |
| blocked | sanitizer/工具构建环境 | lsandoleakcheck | bytedance/tango, golang/go | amd64_arm64/lsandoleakcheck/linux_tango | v_d608ade0441fdc41 | blocked（D07 sanitizer 口径）：原 .s 含 //go:build asan 构建标签（lsandoleakcheck_amd64.s 第 5 行），asan 构建需完整 -asan 插桩工具链与运行时，语料切片无法独立编译；且内核调用 __asan_* 外部符号需 sanitizer 运行时链接。最小改动=上游 asan 环境 |
| blocked | sanitizer/工具构建环境 | lsanregisterrootregion | bytedance/tango, golang/go | amd64_arm64/lsanregisterrootregion/linux_tango | v_b039f1a4e1b5c9af | runtime 强依赖：asm:29 JMP asancall<>(SB) + __lsan_register_root_region_go；无 tag 接口被 //go:build asan 排除，tag=asan 与真实 runtime 重复定义，无法在语料目录内链接 |
| blocked | sanitizer/工具构建环境 | lsanunregisterrootregion | bytedance/tango, golang/go | amd64_arm64/lsanunregisterrootregion/linux_tango | v_2a245cf7e88d79df | 同上：asm:29 JMP asancall<>(SB) + __lsan_unregister_root_region_go；tag=asan 重复定义 runtime.lsanunregisterrootregion |
| blocked | sanitizer/工具构建环境 | msanfree | bytedance/tango, cloudflare/go, golang/go 等 6 个 | amd64_arm64/msanfree/linux_tango | v_337f70a9850e6651 | runtime 强依赖：asm:29-30 JMP msancall<>(SB) + __msan_free_go；无 tag 接口被 //go:build msan 排除，tag=msan 重复定义 runtime.msanfree |
| blocked | sanitizer/工具构建环境 | msanmalloc | bytedance/tango, cloudflare/go, golang/go 等 6 个 | amd64_arm64/msanmalloc/linux_tango | v_ae7adb5ad87e13b2 | 同 msanfree（__msan_malloc_go / msancall<>），tag=msan 重复定义 runtime.msanmalloc |
| blocked | sanitizer/工具构建环境 | msanmove | cloudflare/go, seccome/Ehoney | amd64_arm64/msanmove/linux_ehoney | v_75db0f8c4c761729 | blocked：原 .s 含 // +build msan 构建标签（msanmove_amd64.s 第 4-5 行/msanmove_arm64.s 同，标签=amd64），msan 构建需完整 -msan 工具链插桩运行时，语料切片无法独立编译；风险=高按口径直接记 blocked，最小改动=上游 msan 插桩环境或标签重构 |
| blocked | sanitizer/工具构建环境 | msanmove | bytedance/tango, golang/go | amd64_arm64/msanmove/linux_tango | v_54717b33e13f1111 | blocked：原 .s 含 // +build msan 构建标签（msanmove_amd64.s 第 4-5 行/msanmove_arm64.s 同，标签=amd64），msan 构建需完整 -msan 工具链插桩运行时，语料切片无法独立编译；风险=高按口径直接记 blocked，最小改动=上游 msan 插桩环境或标签重构 |
| blocked | sanitizer/工具构建环境 | msanwrite | bytedance/tango, cloudflare/go, golang/go 等 6 个 | amd64_arm64/msanwrite/linux_tango | v_5ac00d69ffbe1a45 | 同 msanfree（__msan_write_go / msancall<>），tag=msan 重复定义 runtime.msanwrite |
| blocked | sanitizer/工具构建环境 | racewritepc | mit-pdos/biscuit, zboya/golang_runtime_reading | amd64/racewritepc | v_b07ac10c449c9f95 | racewritepc 需 +build race 标签且调用 gcc 编译的 race sanitizer 运行时（cgo thunk），无 race 检测器上下文无法测试；另有 runtime.racewritepc 绝对 TEXT 符号与真实 Go runtime 同名冲突；最小改动=使用 -race 构建模式并随附 race runtime |
| blocked | sanitizer/工具构建环境 | racewriterangepc1 | mit-pdos/biscuit, zboya/golang_runtime_reading | amd64/racewriterangepc1 | v_9de9bfb69d2002cb | 同 racewritepc：+build race 标签 + race sanitizer thunk + runtime.racewriterangepc1 绝对 TEXT 符号冲突，无 race 检测器上下文无法测试 |
| blocked | sanitizer/工具构建环境 | valgrindClientRequest | bytedance/tango, golang/go | amd64_arm64/valgrindClientRequest | v_6b5d2844999866e8 | 接口 //go:build valgrind：无 tag 符号未定义；tag=valgrind 与真实 runtime 重复定义 runtime.valgrindClientRequest |
| blocked | 与 Go runtime 符号冲突/缺失 | open | bytedance/tango, cloudflare/go, golang/go 等 6 个 | amd64_arm64/open/linux_tango_and_cloudflare_go | v_942e6564a9ca5c5a | TEXT runtime·open 与 Go1.26 runtime 同名符号重复定义（link: duplicated definition）；isolated 重绑定也无法解决 |
| blocked | 与 Go runtime 符号冲突/缺失 | raise | mit-pdos/biscuit, zboya/golang_runtime_reading | amd64_arm64/raise/linux_biscuit | v_c24dd31d2adf8c10 | biscuit fork：TEXT runtime·raise 与 Go1.26 runtime 同名符号重复定义（link: duplicated definition，amd64/arm64 日志）；raise 向本线程发信号会终止测试进程，进程内不可验证 |
| blocked | 与 Go runtime 符号冲突/缺失 | raise | golang/go, seccome/Ehoney | amd64_arm64/raise/linux_golang_go | v_e5b152c7f8fc3742 | TEXT runtime·raise（tgkill 版）与 Go1.26 runtime 同名符号重复定义（link: duplicated definition，amd64/arm64 日志） |
| blocked | 与 Go runtime 符号冲突/缺失 | rt_sigaction | mit-pdos/biscuit | amd64_arm64/rt_sigaction/linux_biscuit | v_95564e9defbd4b70 | biscuit fork：asm:10 引用 runtime·hackmode（未收录），且 TEXT runtime·rt_sigaction 与 Go1.26 runtime 同名符号重复定义（amd64/arm64 日志） |
| blocked | 与 Go runtime 符号冲突/缺失 | rt_sigaction | golang/go, seccome/Ehoney | amd64_arm64/rt_sigaction/linux_golang_go | v_42c6a4ab64802589 | TEXT runtime·rt_sigaction 与 Go1.26 runtime 同名符号重复定义（amd64/arm64 日志）；测试（sigactiont 镜像类型）已备好待冲突解除后即可用 |
| blocked | 与 Go runtime 符号冲突/缺失 | rtsigprocmask | mit-pdos/biscuit | amd64_arm64/rtsigprocmask/linux_biscuit | v_6900da8e4a708881 | biscuit fork：runtime·hackmode（未收录）+ TEXT runtime·rtsigprocmask 与真实 runtime 重复定义（amd64/arm64 日志）；且错误路径为故意崩溃（MOVL 0xf1,0xf1），进程内不可安全验证 |
| blocked | 与 Go runtime 符号冲突/缺失 | rtsigprocmask | golang/go, seccome/Ehoney, zboya/golang_runtime_reading | amd64_arm64/rtsigprocmask/linux_golang_go | v_fec3e52c47a824ee | TEXT runtime·rtsigprocmask 与 Go1.26 runtime 同名符号重复定义（amd64/arm64 日志）；错误路径故意崩溃，进程内不可安全验证 |
| blocked | 与 Go runtime 符号冲突/缺失 | sysMmap | bytedance/tango, cloudflare/go, golang/go 等 5 个 | amd64_arm64/sysMmap/linux_tango_and_cloudflare_go | v_a31afa09c8a6b8c0 | TEXT runtime·sysMmap 与 Go1.26 runtime 同名符号重复定义（link: duplicated definition） |
| blocked | 与 Go runtime 符号冲突/缺失 | sysMunmap | bytedance/tango, cloudflare/go, golang/go 等 5 个 | amd64_arm64/sysMunmap/linux_tango_and_cloudflare_go | v_4d858184139e07d9 | TEXT runtime·sysMunmap 与 Go1.26 runtime 同名符号重复定义（link: duplicated definition） |
| blocked | 与 Go runtime 符号冲突/缺失 | timer_settime | bytedance/tango, golang/go | amd64_arm64/timer_settime/linux_golang_go | v_ef8f86f943543b3a | TEXT runtime·timer_settime 与 Go1.26 runtime 同名符号重复定义（link: duplicated definition） |
| blocked | 寄存器调用约定 | loadSSSyscall | gvisor/gvisor | amd64/loadSSSyscall | v_902d9c70853d46bc | blocked：接口声明 func loadSSSyscall() 无参，内核从 AX 装载 SS（MOVW 0(AX), SS）——寄存器调用约定，NOFRAME 帧无 FP，Go 侧无法装载输入；用户态换 SS 亦不可安全实调 |
| blocked | 寄存器调用约定 | settls | golang/go, seccome/Ehoney | amd64/settls/linux_golang_go | v_2e582e46c6588eb8 | blocked：接口声明 func settls() 无参，但内核以 DI 装载 TLS 基址（寄存器调用约定，Go 侧无法装载）；且实调会替换当前线程 FS 基址破坏进程；TEXT runtime·settls 亦无法独立链接（import path=runtime 与 stdlib 冲突） |
| blocked | 工具链观察 | SyscallWrite_Linux | chai2010/advanced-go-programming-book | amd64/SyscallWrite_Linux | v_2c0ce4a4ac95df99 | 写入路径正确（文件内容实测吻合）但 Go1.26 返回值恒为 4（1/2/3/5/8/24 字节、fd=4/5 复现），疑 ABI0 返回槽工具链回归 |
| unresolved | 未决：疑似原实现问题/对齐假设 | bytesSSE2mini | Golangltd/codeclass | amd64/xorBytesMini | v_c72beeefd3c2f2c4 | 对齐路径测试/基准通过；未对齐子进程探针实测 src0/dst 未对齐与 size<16 的 src1 未对齐存活且正确，size>=16 且 src1 未对齐触发 SIGSEGV（XORPD 内存操作数），按 §6.3 标疑似原实现问题/未决；见 README §5; 不计为完全通过；见 verify/C.md §5 |
| unresolved | 未决：疑似原实现问题/对齐假设 | eia256RoundTag16 | emmansun/gmsm | amd64_arm64/eia256RoundTag16 | v_ec6ad794bd8c035a | 对齐 tag 主用例与基准通过；未对齐 tag 探针在 amd64 SSE 路径与 arm64 VST1 路径通过且输出正确，在 amd64 AVX 路径 VMOVDQA 触发 SIGSEGV（eia256RoundTag16_amd64.s:249），按 §6.3 标疑似原实现对齐假设/未决；见 README §5; 不计为完全通过；见 verify/C.md §5 |
| blocked | 特权/内核上下文 | ActivePDT | gopher-os/gopher-os | amd64/ActivePDT | v_9b590a2f2866f8c2 | 特权寄存器 CR3 读（MOVQ CR3,AX，CPL0）；子进程取证测试（子进程 fatal error/父进程存活），用户态无成功期望值，记 blocked |
| blocked | 特权/内核上下文 | Cli | mit-pdos/biscuit | amd64/Cli | v_5b1a758bb8bb4921 | blocked：CLI 在 CPL3 必 #GP，用户态无成功期望值；按 A01 子进程取证口径：子进程重执行调用内核（断言 fatal error/SIGSEGV 签名、父进程存活），实现记 blocked，取证测试通过 |
| blocked | 特权/内核上下文 | Cr2 | icexin/eggos | amd64/Cr2 | v_f95931c245a38df7 | 用户态（CPL3）执行 MOVQ CR2, AX 触发 #GP：把原 .s 拷到 /tmp 探针目录（仅改 TEXT 符号名）从 Go 调用，3 次均 SIGSEGV code=0x80（SI_KERNEL）。用户态无法给 CR2 赋值，也就没有期望值可断言；最小改动：需在内核态或模拟器中执行，汇编本身无需改。目录无新增文件 |
| blocked | 特权/内核上下文 | DisableInterrupts | gopher-os/gopher-os | amd64/DisableInterrupts | v_bdd81acd00d46030 | 特权指令 CLI（CPL0 关中断）；子进程取证测试，用户态无成功期望值，记 blocked |
| blocked | 特权/内核上下文 | EnableInterrupts | gopher-os/gopher-os | amd64/EnableInterrupts | v_36696fea1be69233 | 特权指令 STI（CPL0 开中断）；子进程取证测试，用户态无成功期望值，记 blocked |
| blocked | 特权/内核上下文 | FlushTLBEntry | gopher-os/gopher-os | amd64/FlushTLBEntry | v_c39054385d65217e | 特权指令 INVLPG（CPL0）；子进程取证测试，用户态无成功期望值，记 blocked |
| blocked | 特权/内核上下文 | Halt | gopher-os/gopher-os | amd64/Halt | v_e6e60c188593a34f | 特权指令 HLT（CPL0 停机）；子进程取证测试，用户态无成功期望值，记 blocked |
| blocked | 特权/内核上下文 | Halt | gvisor/gvisor | amd64_arm64/Halt | v_a8b303356e881954 | ring0 Halt 执行 HLT/WFI 特权停机指令，用户态不可验证（A01 同口径） |
| blocked | 特权/内核上下文 | In16 | usbarmory/tamago | amd64/In16 | v_5f898cc633fd02f8 | 特权指令（IN 16-bit）在 CPL3 必 #GP；按 A01 子进程取证口径：子进程重执行（子进程 fatal error、父进程存活），实现记 blocked，用户态无成功期望值可断言 |
| blocked | 特权/内核上下文 | In32 | usbarmory/tamago | amd64/In32 | v_f5b9e974826781d9 | 特权指令（IN 32-bit）在 CPL3 必 #GP；按 A01 子进程取证口径：子进程重执行（子进程 fatal error、父进程存活），实现记 blocked，用户态无成功期望值可断言 |
| blocked | 特权/内核上下文 | In8 | usbarmory/tamago | amd64/In8 | v_d85b3bcd69ebdc09 | 特权指令（IN 8-bit）在 CPL3 必 #GP；按 A01 子进程取证口径：子进程重执行（子进程 fatal error、父进程存活），实现记 blocked，用户态无成功期望值可断言 |
| blocked | 特权/内核上下文 | Inb | icexin/eggos | amd64/Inb | v_a8f0ca0ad62dfa84 | 特权指令 INB（端口 I/O，CPL0）；子进程取证测试，用户态无成功期望值，记 blocked |
| blocked | 特权/内核上下文 | Inl | icexin/eggos | amd64/Inl | v_531f9828f0e9d5f9 | 特权指令（INL）在 CPL3 必 #GP；按 A01 子进程取证口径：测试以子进程重执行（子进程 fatal error、父进程存活），实现记 blocked，用户态无成功期望值可断言；测试调用 Inl(0x1234) |
| blocked | 特权/内核上下文 | Invlpg | mit-pdos/biscuit | amd64/Invlpg | v_492c4c0253128b30 | blocked：INVLPG 在 CPL3 必 #GP，用户态无成功期望值；按 A01 子进程取证口径：子进程重执行调用内核（断言 fatal error/SIGSEGV 签名、父进程存活），实现记 blocked，取证测试通过；isolated/ 包装（#define runtime·Invlpg 重绑定 + 头文件副本）解决 runtime· 限定 TEXT 的独立链接 |
| blocked | 特权/内核上下文 | Lcr0 | mit-pdos/biscuit | amd64/Lcr0 | v_5e26c25aaaad0018 | blocked：MOV to CR0 在 CPL3 必 #GP，用户态无成功期望值；按 A01 子进程取证口径：子进程重执行调用内核（断言 fatal error/SIGSEGV 签名、父进程存活），实现记 blocked，取证测试通过 |
| blocked | 特权/内核上下文 | Lcr3 | mit-pdos/biscuit | amd64/Lcr3 | v_fb16a29a4930a0ab | blocked：MOV to CR3 在 CPL3 必 #GP，用户态无成功期望值；按 A01 子进程取证口径：子进程重执行调用内核（断言 fatal error/SIGSEGV 签名、父进程存活），实现记 blocked，取证测试通过 |
| blocked | 特权/内核上下文 | Lcr4 | mit-pdos/biscuit | amd64/Lcr4 | v_9ce1259f05e19f20 | MOVQ AX,CR4 写 CR4 为 CPL0 特权指令，CPL3 必 #GP，用户态不可验证；最小改动=内核态/模拟器执行 |
| blocked | 特权/内核上下文 | Out16 | usbarmory/tamago | amd64/Out16 | v_2c49412b1a838520 | 特权指令（OUT 16-bit）在 CPL3 必 #GP；按 A01 子进程取证口径：子进程重执行（子进程 fatal error、父进程存活），实现记 blocked，用户态无成功期望值可断言 |
| blocked | 特权/内核上下文 | Out32 | usbarmory/tamago | amd64/Out32 | v_0e2f33db5f86dfbc | 特权指令（OUT 32-bit）在 CPL3 必 #GP；按 A01 子进程取证口径：子进程重执行（子进程 fatal error、父进程存活），实现记 blocked，用户态无成功期望值可断言 |
| blocked | 特权/内核上下文 | Out8 | usbarmory/tamago | amd64/Out8 | v_439e44c7dbdca49e | 特权指令（OUT 8-bit）在 CPL3 必 #GP；按 A01 子进程取证口径：子进程重执行（子进程 fatal error、父进程存活），实现记 blocked，用户态无成功期望值可断言 |
| blocked | 特权/内核上下文 | Outb | icexin/eggos | amd64/Outb | v_7867e2ae02e65fc0 | 特权指令（OUTB）在 CPL3 必 #GP；按 A01 子进程取证口径：子进程重执行（子进程 fatal error、父进程存活），实现记 blocked，用户态无成功期望值可断言 |
| blocked | 特权/内核上下文 | Outl | icexin/eggos | amd64/Outl | v_e549c1b7114bf4ee | 特权指令（OUTL）在 CPL3 必 #GP；按 A01 子进程取证口径：子进程重执行（子进程 fatal error、父进程存活），实现记 blocked，用户态无成功期望值可断言 |
| blocked | 特权/内核上下文 | Popcli | mit-pdos/biscuit | amd64/Popcli | v_1d55766e98f49eca | POPFQ 在 CPL3 无法恢复 IF 等特权标志（Intel 规定静默忽略），恢复 IF 语义用户态不可验证 |
| blocked | 特权/内核上下文 | Pushcli | mit-pdos/biscuit | amd64/Pushcli | v_2cb9301ae8d2f5e8 | CLI 在 CPL3 必 #GP（A01 DisableInterrupts 同口径），用户态不可验证 |
| blocked | 特权/内核上下文 | Rcr0 | mit-pdos/biscuit | amd64/Rcr0 | v_89d7fe138baf503b | MOVQ CR0,AX 读 CR0 为 CPL0 特权指令，CPL3 必 #GP（试点 amd64/Cr2 同口径） |
| blocked | 特权/内核上下文 | Rcr2 | mit-pdos/biscuit | amd64/Rcr2 | v_b04b3f14dfea2b00 | MOVQ CR2,AX 读 CR2 为 CPL0 特权指令，CPL3 必 #GP（试点 amd64/Cr2 同口径） |
| blocked | 特权/内核上下文 | Rcr3 | mit-pdos/biscuit | amd64/Rcr3 | v_7bbbeaf036a2eda6 | MOVQ CR3,AX 读 CR3 为 CPL0 特权指令，CPL3 必 #GP |
| blocked | 特权/内核上下文 | Rcr4 | mit-pdos/biscuit | amd64/Rcr4 | v_9cbdfdba75668ab3 | MOVQ CR4,AX 读 CR4 为 CPL0 特权指令，CPL3 必 #GP |
| blocked | 特权/内核上下文 | Rdmsr | mit-pdos/biscuit | amd64/Rdmsr | v_993bacbd80ced71f | RDMSR 为 CPL0 特权指令，CPL3 必 #GP，用户态不可验证 |
| blocked | 特权/内核上下文 | ReadCR2 | gopher-os/gopher-os | amd64/ReadCR2 | v_1bfe85362d6063dd | 特权寄存器 CR2 读（MOVQ CR2,AX，CPL0）；子进程取证测试，用户态无成功期望值，记 blocked |
| blocked | 特权/内核上下文 | ReadMSR | usbarmory/tamago | amd64/ReadMSR | v_a2302fa1df7287c3 | 特权指令（RDMSR）在 CPL3 必 #GP；按 A01 子进程取证口径：子进程重执行（子进程 fatal error、父进程存活），实现记 blocked，用户态无成功期望值可断言 |
| blocked | 特权/内核上下文 | Sigreturn | gvisor/gvisor | amd64/Sigreturn | v_c95964ebb84dd18b | blocked：接口 import gvisor.dev/gvisor/pkg/sentry/arch（外部类型 UContext64，语料未收录无法编译）；且内核把 SP 切到 sigframeAddr 后直接 SYSCALL rt_sigreturn——设计上恢复信号栈，用户态实调必然崩溃 |
| blocked | 特权/内核上下文 | SwitchPDT | gopher-os/gopher-os | amd64/SwitchPDT | v_f4ec78215dd74118 | 特权指令写 CR3（MOVQ AX,CR3，CPL0）；子进程取证测试，用户态无成功期望值，记 blocked |
| blocked | 特权/内核上下文 | WriteMSR | usbarmory/tamago | amd64/WriteMSR | v_efd7131b2397aa47 | 特权指令（WRMSR）在 CPL3 必 #GP；按 A01 子进程取证口径：子进程重执行（子进程 fatal error、父进程存活），实现记 blocked，用户态无成功期望值可断言 |
| blocked | 特权/内核上下文 | _Gscpu | mit-pdos/biscuit | amd64/_Gscpu | v_b321d1142068b0aa | blocked。隔离包装可构建可链接（go test -c exit 0；go tool nm 见 p9probe/gscpu/isolated._Gscpu 与 _Gscpu.abi0；只取函数地址不调用的符号绑定测试 PASS），但用户态语义不成立且执行会破坏进程：正文 5 条指令 _Gscpu_amd64.s:11-15 = SWAPGS / MOVQ GS:0,AX / MOVQ AX,0 |
| blocked | 特权/内核上下文 | _sysentry | mit-pdos/biscuit | amd64/_sysentry | v_a08bbd16adeff8ee | blocked。隔离包装可构建可链接（go test -c exit 0；go tool nm 见 p9probe/sysentry/isolated._sysentry 与 _sysentry.abi0；符号绑定测试 PASS），但用户态执行必毁进程：_sysentry_amd64.s:33-35 SWAPGS / MOVQ GS:0,SP / SWAPGS 把 SP 换成内核 per-CPU  |
| blocked | 特权/内核上下文 | _userint | mit-pdos/biscuit | amd64/_userint | v_a7cd62f474d09d5b | blocked。隔离包装可构建可链接（go test -c exit 0；go tool nm 见 p9probe/userint/isolated._userint 与 _userint.abi0；符号绑定测试 PASS），但首条指令 _userint_amd64.s:15 CLI 是 CPL0 特权指令，用户态必 #GP：按队长要求放在子进程里实跑取证（测试进程本身不执行 CLI，用 exec |
| blocked | 特权/内核上下文 | avxInit | icexin/eggos | amd64/avxInit | v_b5b4bfb355be1a79 | 特权指令：avxInit_amd64.s 第 6-8 行 MOVL CR4,AX / MOVL AX,CR4 读写 CR4、第 12/16 行 XGETBV/XSETBV 写 XCR0，均为 ring0 特权操作，用户态无法在不改汇编的前提下验证；所需最小改动=由上游 eggos 在内核态初始化，测试侧无法补救 |
| blocked | 特权/内核上下文 | installIDT | gopher-os/gopher-os | amd64/installIDT | v_54d2847af95d342f | 特权指令 LIDT（CPL0）；子进程取证测试，用户态无成功期望值，记 blocked |
| blocked | 特权/内核上下文 | loadSSInt3 | gvisor/gvisor | amd64/loadSSInt3 | v_c8632bcd85542597 | 特权段加载（MOVW ...,SS）+ INT3 断点陷阱；子进程取证测试，用户态无成功期望值，记 blocked |
| blocked | 特权/内核上下文 | rdDR6 | gvisor/gvisor | amd64/rdDR6 | v_1c0f80ce6bb2bf36 | 调试寄存器 DR6 读（CPL0/调试权限）；子进程取证测试，用户态无成功期望值，记 blocked |
| blocked | 特权/内核上下文 | rdmsr | icexin/eggos | amd64/rdmsr | v_f9018594008c7699 | 特权指令（RDMSR）在 CPL3 必 #GP；按 A01 子进程取证口径：子进程重执行（子进程 fatal error、父进程存活），实现记 blocked，用户态无成功期望值可断言 |
| blocked | 特权/内核上下文 | retjmp | gvisor/gvisor | amd64/retjmp | v_26b2ffd307bb9530 | ret 跳转信号帧语义（MOVQ 8(SP),BP; ADDQ $0x10,SP; RET）；子进程取证测试，用户态无合法期望值，记 blocked |
| blocked | 特权/内核上下文 | sigreturn__sigaction | bytedance/tango, cloudflare/go | amd64/sigreturn__sigaction | v_2b99366e301601a1 | sigreturn__sigaction_amd64.s:24-27 无条件执行 rt_sigreturn 系统调用，仅能作信号返回蹦床，脱离信号上下文调用会崩溃，用户态不可安全验证 |
| blocked | 特权/内核上下文 | sseInit | icexin/eggos | amd64/sseInit | v_ffc1ea306cccd164 | 特权指令（CR4/SSE 初始化）在 CPL3 必 #GP；按 A01 子进程取证口径：子进程重执行（子进程 fatal error、父进程存活），实现记 blocked，用户态无成功期望值可断言 |
| blocked | 特权/内核上下文 | trapret | mit-pdos/biscuit | amd64/trapret | v_cf72c91ac2cbe217 | 汇编写 CR3（CPL0 特权）并跳转到静态符号 _trapret（语料未收录），用户态直调必 #GP 且跳转目标缺失；最小改动=随附 _trapret 汇编或内核态执行 |
| blocked | 特权/内核上下文 | twiddleRegsFault | gvisor/gvisor | amd64_arm64/twiddleRegsFault | v_ae98bdb1bdc4b02f | 按设计读写调试寄存器并故意触发故障，用户态直调必崩 |
| blocked | 特权/内核上下文 | wrDR0 | gvisor/gvisor | amd64/wrDR0 | v_09691b1e00bae57f | 调试寄存器 DR0 写（CPL0/调试权限）；子进程取证测试，用户态无成功期望值，记 blocked |
| blocked | 特权/内核上下文 | wrDR6 | gvisor/gvisor | amd64/wrDR6 | v_6042c7a0b423d68d | 调试寄存器 DR6 写（CPL0/调试权限）；子进程取证测试，用户态无成功期望值，记 blocked |
| blocked | 特权/内核上下文 | wrDR7 | gvisor/gvisor | amd64/wrDR7 | v_b02d58d47c7d4b10 | 调试寄存器 DR7 写（CPL0/调试权限）；子进程取证测试，用户态无成功期望值，记 blocked |
| blocked | 特权/内核上下文 | wrmsr | icexin/eggos | amd64/wrmsr | v_b0141f4ce66b6b95 | 特权指令（WRMSR）在 CPL3 必 #GP；按 A01 子进程取证口径：子进程重执行（子进程 fatal error、父进程存活），实现记 blocked，用户态无成功期望值可断言 |
| blocked | 语义不可观测/纯提示 | Htpause | mit-pdos/biscuit | amd64/Htpause | v_9420e522e3b3f8bf | blocked：内核仅单条 PAUSE 后 RET（Htpause_amd64.s），无返回值/内存副作用，无可构造期望值（同 B12 spinHint 口径） |
| blocked | 语义不可观测/纯提示 | PrefetchN | weaviate/weaviate | amd64_arm64/PrefetchN | v_36597d4dc9403952 | blocked：内核为 PREFETCHT1 缓存预取提示（PrefetchN_arm64.s），无返回值、无内存可观测效果，无法构造明确期望值断言，不实跑 |
| blocked | 语义不可观测/纯提示 | SetAX | icexin/eggos | amd64/SetAX | v_2b3a1ca78aa3f73d | SetAX 纯寄存器赋值，无可观测效果；无测试文件，记 blocked |
| blocked | 语义不可观测/纯提示 | fs_null | mit-pdos/biscuit | amd64/fs_null | v_69012afb47d9904a |  |
| blocked | 语义不可观测/纯提示 | gs_null | mit-pdos/biscuit | amd64/gs_null | v_7b2e546439d6ddbf |  |
| blocked | 语义不可观测/纯提示 | osyield | golang/go, seccome/Ehoney, zboya/golang_runtime_reading | amd64_arm64/osyield/linux_golang_go | v_254fe7e938246c6b | blocked：sched_yield 封装，返回值被内核丢弃、无可观测状态变化，无显式期望值可断言（wrap 可链接，已验证 exit=0） |
| blocked | 语义不可观测/纯提示 | spinHint | smarty/go-disruptor | amd64_arm64/spinHint | v_357f241a2d5aa980 | blocked：内核为 8 次 PAUSE 纯时序提示（spinHint_amd64.s 第 9-14 行），无返回值、无内存可观测效果，无法构造明确期望值断言（仅验不崩溃不符合验收口径），不实跑 |
| blocked | 语义不可观测/纯提示 | spinloop | gvisor/gvisor | amd64_arm64/spinloop | v_769cf1733b9b0c13 | PAUSE 自旋循环，无可观测效果；无测试文件，记 blocked |
| blocked | 语料缺失符号/类型 | dieTrampoline | gvisor/gvisor | amd64_arm64/dieTrampoline | v_9d1c988d0153d2b2 | 静态符号未收录 + 设计性终止语义（dieTrampoline）；无测试文件，记 blocked |
| blocked | 语料缺失符号/类型 | exitThread | bytedance/tango, cloudflare/go, golang/go 等 6 个 | amd64_arm64/exitThread/linux_golang_go | v_79a2d577e52436e4 | blocked：接口 import internal/runtime/atomic（实测编译错：use of internal package internal/runtime/atomic not allowed，internal 包语料外不可导入）；且内核即 SYS_exit 终止调用线程（INT $3 兜底），用户态实调必终止进程 |
| blocked | 语料缺失符号/类型 | memmove | mit-pdos/biscuit | amd64_arm64/memmove/linux_biscuit | v_8ceeb9253d6d956e | isolated 包装（#define runtime·memmove ·memmove）后仍链接失败：biscuit amd64 memmove 体内引用 runtime.useAVXmemmove/runtime.support_erms（runtime 命名空间符号无法在语料目录内定义，链接日志）；按依赖环境口径记 blocked |
| blocked | 语料缺失符号/类型 | memmove | zboya/golang_runtime_reading | amd64_arm64/memmove/linux_golang_runtime_reading | v_de704f4eb19e3e78 | 同 biscuit 版：amd64 体内引用 runtime.useAVXmemmove/support_erms（链接日志）；按依赖环境口径记 blocked |
| blocked | 语料缺失符号/类型 | secretEraseRegisters | bytedance/tango, golang/go | amd64_arm64/secretEraseRegisters/linux_tango | v_98f3c0e487683257 | asm:20 JMP ·secretEraseRegistersMcall(SB)——目标为 tango runtime 内部 helper，语料未收录；按依赖环境口径记 blocked |
| blocked | 语料缺失符号/类型 | signalHandler | ProjectClash/Clash-Legacy, gvisor/gvisor | amd64_arm64/signalHandler | v_b2781192372da505 | blocked：内核为 NOFRAME 信号处理器（从 SI/DX 寄存器读 sigcontext，寄存器调用约定），且引用语料未收录静态符号·memcpyBegin/·memcpyEnd（signalHandler_amd64.s 的 CMPQ CX, ·memcpyBegin(SB) 等行）；Go 链接器对未被引用的 TEXT 做死代码剪枝使链接侥幸通过，实调无合法 ucontext 入参必崩 |
| blocked | 语料缺失符号/类型 | supportsAVX | BytomDAO/bytom, Golangltd/codeclass | amd64/supportsAVX | v_836295c8d5dbbb42 | 链接期 relocation target runtime.support_avx not defined（Go1.26 runtime 无该符号）；需 runtime 符号桩或改汇编符号才能链接 |
| blocked | 语料缺失符号/类型 | supportsAVX2 | BytomDAO/bytom, Golangltd/codeclass | amd64/supportsAVX2 | v_af17b99e4d0e38ef | 链接期 relocation target runtime.support_avx2 not defined，同上 |
| blocked | 语料缺失符号/类型 | sysMmap | mit-pdos/biscuit | amd64/sysMmap/linux_biscuit | v_ae09ba76aae14dde | asm 引用 runtime·hackmode 全局变量与 hack_mmap 静态跳转（均不在语料中），无法链接；最小改动=随附上游 runtime.hackmode 声明与 hack_mmap 函数 |
| blocked | 语料缺失符号/类型 | sysMunmap | mit-pdos/biscuit | amd64/sysMunmap/linux_biscuit | v_6ab226d876157bd3 | 同 sysMmap 家族：asm 引用 runtime·hackmode 全局变量与 hack_munmap 静态跳转（均不在语料中）；最小改动=随附上游声明与函数 |
| blocked | 运行异常/取证受阻 | exit | mit-pdos/biscuit | amd64_arm64/exit/linux_biscuit | v_b52115a8f8cfc073 | isolated 同模式；epoll_pwait 全链路（空 epoll 超时 0 返回 0、pipe 触发 EPOLLIN 返回 1） |
| blocked | 运行异常/取证受阻 | exit | bytedance/tango, cloudflare/go, golang/go 等 5 个 | amd64_arm64/exit/linux_tango_and_cloudflare_go | v_accd4f999370f65a | isolated 同模式；epoll_pwait 全链路（空 epoll 超时 0 返回 0、pipe 触发 EPOLLIN 返回 1） |
| blocked | 运行异常/取证受阻 | futex | mit-pdos/biscuit | amd64_arm64/futex/linux_biscuit | v_581c90d51c33925f | isolated 同模式；epoll_pwait 全链路（空 epoll 超时 0 返回 0、pipe 触发 EPOLLIN 返回 1） |
| blocked | 运行异常/取证受阻 | futex | bytedance/tango, golang/go, seccome/Ehoney 等 4 个 | amd64_arm64/futex/linux_golang_go | v_403b113f92fbd773 | isolated 同模式；epoll_pwait 全链路（空 epoll 超时 0 返回 0、pipe 触发 EPOLLIN 返回 1） |
| blocked | 运行异常/取证受阻 | madvise | mit-pdos/biscuit | amd64_arm64/madvise/linux_biscuit | v_d228bce0f53dd38f | isolated 同模式；epoll_pwait 全链路（空 epoll 超时 0 返回 0、pipe 触发 EPOLLIN 返回 1） |
| blocked | 运行异常/取证受阻 | madvise | zboya/golang_runtime_reading | amd64_arm64/madvise/linux_golang_runtime_reading | v_3ac689c1eb7a3917 | isolated 同模式；epoll_pwait 全链路（空 epoll 超时 0 返回 0、pipe 触发 EPOLLIN 返回 1） |
| blocked | 运行异常/取证受阻 | madvise | bytedance/tango, cloudflare/go, golang/go 等 4 个 | amd64_arm64/madvise/linux_tango_and_cloudflare_go | v_7c3ea4b9f6832579 | isolated 同模式；epoll_pwait 全链路（空 epoll 超时 0 返回 0、pipe 触发 EPOLLIN 返回 1） |
| blocked | 运行异常/取证受阻 | sys_exit | usbarmory/tamago | amd64_arm64/sys_exit | v_af4d9fb0d0b43596 | blocked：arm64 侧子进程重执行取证在 sys_exit 目录上挂起（三次批处理均在 sys_exit 阶段 600s 超时）；手工复测子进程以退出码 0 结束且无测试输出，svc 93 语义在 arm64 测试二进制语境下待查；最小改动=arm64 独立取证环境 |
| blocked | 运行时上下文/上游调用方缺失 | Addrs | go-qml/qml | amd64/Addrs | v_525cc23b05f35798 | blocked：$runtime·main(SB) 仅有 ABIInternal 定义（ABI0 链接失败）且 $runtime·main_main(SB) 无可链接符号（amd64_Addrs.log: relocation target runtime.main not defined for ABI0 / runtime.main_main not defined）；runtime 包不可在 |
