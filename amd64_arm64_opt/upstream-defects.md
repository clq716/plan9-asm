# 官方 arm64 汇编的问题

核对 `amd64_arm64/` 里的官方 arm64 汇编时，发现下面 5 处问题，都在鲲鹏 920B 上复现过。这里只看了 arm64 代码；x86 一侧的问题见 [arm64/upstream-defects.md](../arm64/upstream-defects.md)。

这些问题没有报告给上游，`amd64_arm64/` 里的文件保持原样。上游的新版本有没有改正，没有核对。

| 函数 | 问题 | 原项目的调用会不会碰到 |
|---|---|---|
| `compareAndSwapUint128`（bytedance/gopkg） | 不保证内存次序 | 会执行到这条路径；没有观察到队列因此出错 |
| `shlVU`（mit-pdos/biscuit） | 原地左移 64 位以上时结果错误 | 会，条件见下文 |
| `Lookup`（segmentio/asm） | key 为 nil 时崩溃 | 取决于使用者，公开函数没有写明限制 |
| `doubleTweaks`（emmansun/gmsm） | 长度不足 16 时一直往后写 | 不会 |
| `blockMultBy4`（emmansun/gmsm） | 块数为 0 时读越界 | 不会 |

## compareAndSwapUint128 不保证内存次序（bytedance/gopkg）

处理器支持 LSE 时，官方用的是 `CASPD`，也就是不带获取和释放语义的 `CASP`。同一个函数的另一条路径用 `LDAXP` 和 `STLXP`，x86 版用 `LOCK CMPXCHG16B`，都有次序保证，只有这条路径没有。用它发布数据时，别的线程可能先看到指针，后看到指针指向的内容。

- 证据：两个线程各用它写一个变量，再读对方的变量。正常情况下至少有一方能读到新值。在两台 920B 上各跑 12,288,000 次，双方都读到旧值的分别有 33 次和 607 次；换成 `CASPAL` 后都是 0 次。
- 位置：[compareAndSwapUint128_arm64.s:28](../amd64_arm64/compareAndSwapUint128/compareAndSwapUint128_arm64.s#L28)
- 本目录的版本：用 `CASPAL`。

## shlVU 在 z 高于 x 且重叠时结果错误（mit-pdos/biscuit）

官方代码从低位往高位处理。z 的起点比 x 高、两者又重叠时，先写出的结果会盖掉还没读的输入。biscuit 的 `nat.shl` 正是这样调用的：把一个数原地左移 64 位以上，移动的位数不是 64 的倍数，并且底层数组够长、不用重新分配，就会碰到。

- 证据：x 是 3 个字 {1, 0x8000000000000001, 3}，z 比 x 高一个字，左移 1 位，得到 {2, 4, 6}，正确结果是 {2, 2, 7}。z 与 x 不重叠时结果正确。biscuit 的公开接口没有实际运行，是从 `nat.shl` 的代码推断的。
- 位置：[shlVU_arm64.s:39](../amd64_arm64/shlVU/linux_biscuit/shlVU_arm64.s#L39)，循环到第 58 行。
- 本目录的版本：从高位往低位处理，这种情况结果正确；反过来，z 比 x 低且重叠时不能用，biscuit 没有这样的调用。

## Lookup 在 key 为 nil 时崩溃（segmentio/asm）

容量小于 16 的 key 会先检查读 16 字节是否跨页，不跨就直接读。nil 的地址是 0，检查结果是“不跨页”，于是从地址 0 读取，程序崩溃。

- 证据：`Lookup(set, nil)` 触发段错误；非 nil 的空切片正常返回。
- 位置：[Lookup_arm64.s:81](../amd64_arm64/Lookup/linux_asm/Lookup_arm64.s#L81)，读取在第 41 行。
- 本目录的版本：把 nil 当作空 key。

## doubleTweaks 在长度不足 16 时一直往后写（emmansun/gmsm）

循环先写 16 字节，再把计数加一与总块数比较。总块数为 0 时永远不相等，会一直写到不可访问的内存才停。gmsm 每次传的是一整批的长度，不会碰到。

- 证据：切片长度为 0、8、15 时，切片后面到内存页末尾的 4096、4088、4081 字节全部被改写，然后触发段错误；长度为 16 和 32 时正常。
- 位置：[doubleTweaks_arm64.s:66](../amd64_arm64/doubleTweaks/doubleTweaks_arm64.s#L66)
- 本目录的版本：长度不足 16 时不写 tweaks。

## blockMultBy4 在块数为 0 时读越界（emmansun/gmsm）

循环同样先处理一块再判断，块数减成负数后继续循环。gmsm 不会传 0。

- 证据：`blocks` 为 0 时读过输入末尾，触发段错误；为 1 时正常。
- 位置：[blockMultBy4_arm64.s:202](../amd64_arm64/blockMultBy4/blockMultBy4_arm64.s#L202)，判断在第 299 行。
- 本目录的版本：直接返回。
