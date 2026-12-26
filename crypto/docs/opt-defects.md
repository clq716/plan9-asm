# 上游 ARM64 汇编复核记录

[密码学语料](../README.md) · [复核索引](../index.csv)

以下两项记录来自 `46d9dc41` 的鲲鹏 920B 复核报告。上游版本与行号沿用原始记录。

## doubleTweaks 在长度不足 16 时一直往后写（emmansun/gmsm）

循环先写 16 字节，再把计数加一与总块数比较。总块数为 0 时永远不相等，会一直写到不可访问的内存才停。gmsm 每次传的是一整批的长度，不会碰到。

- 证据：切片长度为 0、8、15 时，切片后面到内存页末尾的 4096、4088、4081 字节全部被改写，然后触发段错误；长度为 16 和 32 时正常。
- 位置：[doubleTweaks_arm64.s:66](../corpus/doubletweaks/gmsm_xts/upstream/doubleTweaks_arm64.s#L66)
- 本目录的版本：长度不足 16 时不写 tweaks。

## blockMultBy4 在块数为 0 时读越界（emmansun/gmsm）

循环同样先处理一块再判断，块数减成负数后继续循环。gmsm 不会传 0。

- 证据：`blocks` 为 0 时读过输入末尾，触发段错误；为 1 时正常。
- 位置：[blockMultBy4_arm64.s:202](../corpus/blockmultby4/gmsm_sm3/upstream/blockMultBy4_arm64.s#L202)，判断在第 299 行。
- 本目录的版本：直接返回。
