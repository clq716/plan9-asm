# `RawSyscallNoError`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64_arm64`，共 1 个实现，0 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_sys_and_14_more`](linux_sys_and_14_more/) | `unix` | [RawSyscallNoError_amd64.s](linux_sys_and_14_more/RawSyscallNoError_amd64.s) | [RawSyscallNoError_arm64.s](linux_sys_and_14_more/RawSyscallNoError_arm64.s) | 未标注 | 否 | 仅源码 |

## `linux_sys_and_14_more` · `RawSyscallNoError`

[第一轮切片、配置及关联测试](../../archive/amd64_arm64/RawSyscallNoError/v_63d192e10cb2505a/) · [来源元数据](../../archive/amd64_arm64/RawSyscallNoError/v_63d192e10cb2505a/meta.json)

原始签名 `func(uintptr,uintptr,uintptr,uintptr)(uintptr,uintptr)`，归档平台 `linux`。后续建议为按依赖环境单列。

Psiphon-Labs/psiphon-tunnel-core, ZenGeekLabs/DJOneHub, bytedance/tango, ccfos/huatuo, cloudflare/cfssl, cloudflare/go, go-delve/delve, golang/go, golang/sys, moby/buildkit, neuvector/neuvector, podman-container-tools/buildah, rogerbush007-a11y/DJOneHub-mac-enhanced, skycoin/skycoin, u-root/u-root

AMD64 符号 `RawSyscallNoError`，11 条指令。上游文件 `src/cmd/vendor/golang.org/x/sys/unix/asm_linux_amd64.s`、`third_party/x-sys/unix/asm_linux_amd64.s`、`unix/asm_linux_amd64.s`、`vendor/golang.org/x/sys/unix/asm_linux_amd64.s`。

ARM64 符号 `RawSyscallNoError`，11 条指令。上游文件 `src/cmd/vendor/golang.org/x/sys/unix/asm_linux_arm64.s`、`third_party/x-sys/unix/asm_linux_arm64.s`、`unix/asm_linux_arm64.s`、`vendor/golang.org/x/sys/unix/asm_linux_arm64.s`。

AMD64 SYSCALL、ARM64 SVC，依赖内核系统调用 ABI

原始平台条件见 `asm_linux_amd64.s；asm_linux_arm64.s；//go:build linux && arm64 && gc；//go:build linux && gc`。

合并的来源见[对应表](../../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../../reports/dedup-20261222/sources.json)。
- AMD64 与 ARM64，seccome/Ehoney，原包 `unix`，原实现 `v_598aca39276f1267`。
- AMD64 与 ARM64，Golangltd/codeclass, eolinker/goku_lite, solo-io/unik，原包 `unix`，原实现 `v_9cc1c014e0395b15`。
