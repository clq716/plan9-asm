# `xgetbv`

[第二轮首页](../../README.md) · [完整索引](../../index.csv)

分类 `amd64`，共 3 个实现，0 个关联原始直接测试或基准。历史验证和本次去重记录见[汇总](../../reports/dedup-20261222/README.md)。

| 版本目录 | 包 | AMD64 切片 | ARM64 切片 | 指令集或分支 | 直接关联 | 已有入口 |
|---|---|---|---|---|---|---|
| [`linux_biscuit_and_golang_runtime_reading_cpu`](linux_biscuit_and_golang_runtime_reading_cpu/) | `cpu` | [xgetbv_amd64.s](linux_biscuit_and_golang_runtime_reading_cpu/xgetbv_amd64.s) | 无 | 未标注 | 否 | 仅源码 |
| [`linux_gmsm_and_11_more_cpu`](linux_gmsm_and_11_more_cpu/) | `cpu` | [xgetbv_amd64.s](linux_gmsm_and_11_more_cpu/xgetbv_amd64.s) | 无 | 未标注 | 否 | 仅源码 |
| [`linux_dcrd_compress`](linux_dcrd_compress/) | `compress` | [xgetbv_amd64.s](linux_dcrd_compress/xgetbv_amd64.s) | 无 | 未标注 | 否 | 仅源码 |

## `linux_biscuit_and_golang_runtime_reading_cpu` · `xgetbv`

[第一轮切片、配置及关联测试](../../archive/amd64/xgetbv/v_57e8dcd0b8c528d1/) · [来源元数据](../../archive/amd64/xgetbv/v_57e8dcd0b8c528d1/meta.json)

原始签名 `func()(uint32,uint32)`，归档平台 `linux`。后续建议为优先静态评估。

mit-pdos/biscuit, zboya/golang_runtime_reading

AMD64 符号 `xgetbv`，5 条指令。上游文件 `src/internal/cpu/cpu_x86.s`。

合并的来源见[对应表](../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，dvyukov/go-fuzz，原包 `main`，原实现 `v_140838e492e545ce`。

## `linux_gmsm_and_11_more_cpu` · `xgetbv`

[第一轮切片、配置及关联测试](../../archive/amd64/xgetbv/v_659f1fd1e028ff98/) · [来源元数据](../../archive/amd64/xgetbv/v_659f1fd1e028ff98/meta.json)

原始签名 `func()(uint32,uint32)`，归档平台 `linux`。后续建议为优先静态评估。

Psiphon-Labs/psiphon-tunnel-core, ZenGeekLabs/DJOneHub, bytedance/tango, ccfos/huatuo, emmansun/gmsm, golang/go, golang/sys, moby/buildkit, podman-container-tools/buildah, rogerbush007-a11y/DJOneHub-mac-enhanced, skycoin/skycoin, u-root/u-root

AMD64 符号 `xgetbv`，5 条指令。上游文件 `cpu/cpu_gc_x86.s`、`internal/deps/cpu/cpu_gc_x86.s`、`src/vendor/golang.org/x/sys/cpu/cpu_gc_x86.s`、`third_party/x-sys/cpu/cpu_gc_x86.s`、`vendor/golang.org/x/sys/cpu/cpu_gc_x86.s`。

合并的来源见[对应表](../../reports/dedup-20261222/merged.csv)和[原始声明与构建条件](../../reports/dedup-20261222/sources.json)。
- 仅 AMD64，BytomDAO/bytom, Golangltd/codeclass, mit-pdos/biscuit, zboya/golang_runtime_reading，原包 `chacha20poly1305`，原实现 `v_fe7cef86999544d0`。
- 仅 AMD64，cloudflare/cfssl, cloudflare/go，原包 `cpu`，原实现 `v_58e41e10775e2527`。
- 仅 AMD64，seccome/Ehoney，原包 `cpu`，原实现 `v_f26f64212f5438aa`。
- 仅 AMD64，goccy/go-json，原包 `runtime`，原实现 `v_f3ae3afa1052b766`。
- 仅 AMD64，eolinker/goku_lite，原包 `cpu`，原实现 `v_d7b25ba74cdbb33a`。
- 仅 AMD64，skycoin/skycoin，原包 `chacha20poly1305`，原实现 `v_1a8fd4a2588b8424`。
- 仅 AMD64，gobwas/ws，原包 `ws`，原实现 `v_a20022cd00e61a8c`。
- 仅 AMD64，nobiyou/wx_channel, qtgolang/SunnyNet, seccome/Ehoney，原包 `cpu`，原实现 `v_39da167fa9b9702b`。

## `linux_dcrd_compress` · `xgetbv`

[第一轮切片、配置及关联测试](../../archive/amd64/xgetbv/v_f649eae82c68993c/) · [来源元数据](../../archive/amd64/xgetbv/v_f649eae82c68993c/meta.json)

原始签名 `func()(uint32)`，归档平台 `linux`。后续建议为优先静态评估。

decred/dcrd

AMD64 符号 `xgetbv`，4 条指令。上游文件 `crypto/blake256/internal/compress/cpu_amd64.s`。
