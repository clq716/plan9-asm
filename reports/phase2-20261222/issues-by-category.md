# plan9-asm 有问题用例分类表（blocked + failed）

数据来源：reports/phase2-20261222/blocked.csv（213 行）+ reports/pilot-20261222/blocked.csv（13 行）+ 46 份 results CSV 的 failed 行（30 行）= 256 行。行 = 实现 × 架构；同函数多版本/多架构合并列出。项目取语料来源项目（多来源用“等 N 个”）。

说明：原 blocked.csv 中若干归类为兜底类别（klauspost）的 Addrs/filterCheck/aesBytesBatchGenHashStates 已按根因移出；combinedBoundsInt64AVX512 从“特权/内核上下文”移到“语料缺陷”；open/raise/sysMmap/sysMunmap/timer_settime 从“特权/内核上下文”移到“与 Go runtime 符号冲突/缺失”；试点 blocked 并入对应类别。

## 总览

| 分类 | 行数 | 函数数 | 涉及项目 |
|---|---:|---:|---|
| klauspost zstd/huff0 装配语境/合成流契约 | 69 | 24 | Psiphon-Labs/psiphon-tunnel-core, ccfos/huatuo, intel/fastgo 等 9 个 |
| 特权/内核上下文 | 51 | 50 | bytedance/tango, cloudflare/go, gopher-os/gopher-os 等 7 个 |
| 语料缺失符号/类型 | 42 | 27 | BytomDAO/bytom, EddieIvan01/iox, Golangltd/codeclass 等 20 个 |
| sanitizer/工具构建环境 | 26 | 16 | bytedance/tango, cloudflare/go, golang/go 等 6 个 |
| 语义不可观测/纯提示 | 16 | 12 | golang/go, gvisor/gvisor, icexin/eggos 等 9 个 |
| failed：语义/契约待上游核对 | 14 | 10 | Psiphon-Labs/psiphon-tunnel-core, bytedance/tango, cloudflare/go 等 13 个 |
| 寄存器调用约定 | 12 | 12 | chai2010/advanced-go-programming-book, golang/go, gvisor/gvisor 等 5 个 |
| 与 Go runtime 符号冲突/缺失 | 10 | 7 | bytedance/tango, cloudflare/go, golang/go 等 6 个 |
| 运行异常/取证受阻 | 10 | 6 | bytedance/tango, ccfos/huatuo, cloudflare/go 等 9 个 |
| failed：疑似真实缺陷/高置信异常信号 | 9 | 7 | BytomDAO/bytom, Golangltd/codeclass, Psiphon-Labs/psiphon-tunnel-core 等 16 个 |
| race 构建环境 | 8 | 8 | gvisor/gvisor, mit-pdos/biscuit, zboya/golang_runtime_reading |
| failed：遗留测试自身问题（非汇编缺陷） | 5 | 5 | Ptkatz/OrcaC2, chai2010/advanced-go-programming-book |
| 跨目录 include 解析 | 5 | 4 | bytedance/tango, cloudflare/go, golang/go 等 6 个 |
| GHASH 语境/锚点缺失 | 4 | 1 | Psiphon-Labs/psiphon-tunnel-core, bytedance/tango, golang/go 等 6 个 |
| failed：主机/环境兼容（非汇编缺陷） | 2 | 2 | TCNOco/TcNo-Acc-Switcher, go-delve/delve |
| failed：其他 | 2 | 2 | gvisor/gvisor, wazero/wazero |
| 上游参考装配语境（siphash blocks） | 2 | 1 | Golangltd/codeclass, Psiphon-Labs/psiphon-tunnel-core |
| 测试自由度受限 | 2 | 2 | emmansun/gmsm, gvisor/gvisor |
| 运行时上下文/上游调用方缺失 | 2 | 2 | go-qml/qml, matrixorigin/matrixone |
| cgo 依赖 | 1 | 1 | bytedance/tango, cloudflare/go, golang/go |
| 上游参考装配语境（rle bitpack） | 1 | 1 | parquet-go/parquet-go |
| 工具链观察 | 1 | 1 | chai2010/advanced-go-programming-book |
| 构建标签/入口名限制（包装不可行） | 1 | 1 | RoaringBitmap/roaring |
| 语料缺陷（构建标签/重复符号冲突） | 1 | 1 | parquet-go/parquet-go |

## klauspost zstd/huff0 装配语境/合成流契约（69 行，24 函数）

zstd/huff0 内核依赖完整解码上下文（sequenceDecs/bitReader/FSE 表/合法压缩流/结构体布局）；部分后来用镜像 ctx 测通（C15/C18）。

| 函数 | 所在项目 | 版本路径 | 行数 |
|---|---|---|---:|
| decodeHuffmanAsmArchV3 | intel/fastgo | amd64/decodeHuffmanAsmArchV3 | 1 |
| decompress1x_4b_main_loop_amd64 | Psiphon-Labs/psiphon-tunnel-core, klauspost/compress, moby/buildkit 等 7 个 | amd64_arm64/decompress1x_4b_main_loop/linux_buildkit_and_2_more; amd64_arm64/decompress1x_4b_main_loop/linux_compress_and_3_more | 4 |
| decompress1x_4b_main_loop_bmi2 | Psiphon-Labs/psiphon-tunnel-core, klauspost/compress, moby/buildkit 等 7 个 | amd64_arm64/decompress1x_4b_main_loop/linux_buildkit_and_2_more; amd64_arm64/decompress1x_4b_main_loop/linux_compress_and_3_more | 4 |
| decompress1x_8b_main_loop_amd64 | Psiphon-Labs/psiphon-tunnel-core, klauspost/compress, moby/buildkit 等 7 个 | amd64_arm64/decompress1x_8b_main_loop/linux_buildkit_and_2_more; amd64_arm64/decompress1x_8b_main_loop/linux_compress_and_3_more | 4 |
| decompress1x_8b_main_loop_bmi2 | Psiphon-Labs/psiphon-tunnel-core, klauspost/compress, moby/buildkit 等 7 个 | amd64_arm64/decompress1x_8b_main_loop/linux_buildkit_and_2_more; amd64_arm64/decompress1x_8b_main_loop/linux_compress_and_3_more | 4 |
| decompress1x_main_loop_amd64 | Psiphon-Labs/psiphon-tunnel-core, klauspost/compress, moby/buildkit 等 7 个 | amd64_arm64/decompress1x_main_loop/linux_buildkit_and_2_more; amd64_arm64/decompress1x_main_loop/linux_compress_and_3_more | 4 |
| decompress1x_main_loop_bmi2 | Psiphon-Labs/psiphon-tunnel-core, ccfos/huatuo, klauspost/compress 等 8 个 | amd64/decompress1x_main_loop; amd64_arm64/decompress1x_main_loop/linux_buildkit_and_2_more; amd64_arm64/decompress1x_main_loop/linux_compress_and_3_more | 5 |
| decompress4x_4b_main_loop_amd64 | Psiphon-Labs/psiphon-tunnel-core, klauspost/compress, moby/buildkit 等 7 个 | amd64_arm64/decompress4x_4b_main_loop/linux_buildkit_and_2_more; amd64_arm64/decompress4x_4b_main_loop/linux_compress_and_2_more; amd64_arm64/decompress4x_4b_main_loop/linux_psiphon_tunnel_core | 6 |
| decompress4x_4b_main_loop_bmi2 | Psiphon-Labs/psiphon-tunnel-core, klauspost/compress, moby/buildkit 等 7 个 | amd64_arm64/decompress4x_4b_main_loop/linux_buildkit_and_2_more; amd64_arm64/decompress4x_4b_main_loop/linux_compress_and_2_more; amd64_arm64/decompress4x_4b_main_loop/linux_psiphon_tunnel_core | 6 |
| decompress4x_8b_main_loop_amd64 | ccfos/huatuo | amd64/decompress4x_8b_main_loop_amd64 | 1 |
| decompress4x_main_loop_amd64 | ccfos/huatuo | amd64/decompress4x_main_loop_amd64 | 1 |
| encodeTokensArchV3 | intel/fastgo | amd64/encodeTokensArchV3 | 1 |
| encodeTokensArchV4 | intel/fastgo | amd64/encodeTokensArchV4 | 1 |
| sequenceDecs_decodeSync_56_amd64 | klauspost/compress | amd64_arm64/sequenceDecs_decodeSync_56 | 1 |
| sequenceDecs_decodeSync_56_bmi2 | klauspost/compress | amd64_arm64/sequenceDecs_decodeSync_56 | 1 |
| sequenceDecs_decodeSync_amd64 | Psiphon-Labs/psiphon-tunnel-core, ccfos/huatuo, klauspost/compress 等 8 个 | amd64/sequenceDecs_decodeSync; amd64_arm64/sequenceDecs_decodeSync/linux_buildah_and_skycoin; amd64_arm64/sequenceDecs_decodeSync/linux_buildkit_and_2_more; amd64_arm64/sequenceDecs_decodeSync/linux_compress; amd64_arm64/sequenceDecs_decodeSync/linux_psiphon_tunnel_core | 5 |
| sequenceDecs_decodeSync_bmi2 | Psiphon-Labs/psiphon-tunnel-core, ccfos/huatuo, klauspost/compress 等 8 个 | amd64/sequenceDecs_decodeSync; amd64_arm64/sequenceDecs_decodeSync/linux_buildah_and_skycoin; amd64_arm64/sequenceDecs_decodeSync/linux_buildkit_and_2_more; amd64_arm64/sequenceDecs_decodeSync/linux_compress; amd64_arm64/sequenceDecs_decodeSync/linux_psiphon_tunnel_core | 5 |
| sequenceDecs_decodeSync_safe_amd64 | Psiphon-Labs/psiphon-tunnel-core, ccfos/huatuo, klauspost/compress 等 8 个 | amd64/sequenceDecs_decodeSync_safe; amd64_arm64/sequenceDecs_decodeSync_safe/linux_buildah_and_skycoin; amd64_arm64/sequenceDecs_decodeSync_safe/linux_buildkit_and_2_more; amd64_arm64/sequenceDecs_decodeSync_safe/linux_compress; amd64_arm64/sequenceDecs_decodeSync_safe/linux_psiphon_tunnel_core | 5 |
| sequenceDecs_decodeSync_safe_bmi2 | Psiphon-Labs/psiphon-tunnel-core, ccfos/huatuo, klauspost/compress 等 8 个 | amd64/sequenceDecs_decodeSync_safe; amd64_arm64/sequenceDecs_decodeSync_safe/linux_buildah_and_skycoin; amd64_arm64/sequenceDecs_decodeSync_safe/linux_buildkit_and_2_more; amd64_arm64/sequenceDecs_decodeSync_safe/linux_compress; amd64_arm64/sequenceDecs_decodeSync_safe/linux_psiphon_tunnel_core | 5 |
| sequenceDecs_decode_56_amd64 | ccfos/huatuo | amd64/sequenceDecs_decode_56 | 1 |
| sequenceDecs_decode_56_bmi2 | ccfos/huatuo | amd64/sequenceDecs_decode_56 | 1 |
| sequenceDecs_decode_amd64 | ccfos/huatuo | amd64/sequenceDecs_decode | 1 |
| sequenceDecs_decode_bmi2 | ccfos/huatuo | amd64/sequenceDecs_decode | 1 |
| sequenceDecs_executeSimple_safe_amd64 | ccfos/huatuo | amd64/sequenceDecs_executeSimple_safe_amd64 | 1 |

## 特权/内核上下文（51 行，50 函数）

CPL0/EL1 专用指令或内核入口语义（CR0-4、CLI/STI/HLT、MSR、INVLPG、SWAPGS、trap frame、调试寄存器等），Linux 用户态执行即 #GP/SIGSEGV 或破坏进程。

| 函数 | 所在项目 | 版本路径 | 行数 |
|---|---|---|---:|
| ActivePDT | gopher-os/gopher-os | amd64/ActivePDT | 1 |
| Cli | mit-pdos/biscuit | amd64/Cli | 1 |
| Cr2 | icexin/eggos | amd64/Cr2 | 1 |
| DisableInterrupts | gopher-os/gopher-os | amd64/DisableInterrupts | 1 |
| EnableInterrupts | gopher-os/gopher-os | amd64/EnableInterrupts | 1 |
| FlushTLBEntry | gopher-os/gopher-os | amd64/FlushTLBEntry | 1 |
| Halt | gopher-os/gopher-os, gvisor/gvisor | amd64/Halt; amd64_arm64/Halt | 2 |
| In16 | usbarmory/tamago | amd64/In16 | 1 |
| In32 | usbarmory/tamago | amd64/In32 | 1 |
| In8 | usbarmory/tamago | amd64/In8 | 1 |
| Inb | icexin/eggos | amd64/Inb | 1 |
| Inl | icexin/eggos | amd64/Inl | 1 |
| Invlpg | mit-pdos/biscuit | amd64/Invlpg/isolated | 1 |
| Lcr0 | mit-pdos/biscuit | amd64/Lcr0 | 1 |
| Lcr3 | mit-pdos/biscuit | amd64/Lcr3 | 1 |
| Lcr4 | mit-pdos/biscuit | amd64/Lcr4 | 1 |
| Out16 | usbarmory/tamago | amd64/Out16 | 1 |
| Out32 | usbarmory/tamago | amd64/Out32 | 1 |
| Out8 | usbarmory/tamago | amd64/Out8 | 1 |
| Outb | icexin/eggos | amd64/Outb | 1 |
| Outl | icexin/eggos | amd64/Outl | 1 |
| Popcli | mit-pdos/biscuit | amd64/Popcli | 1 |
| Pushcli | mit-pdos/biscuit | amd64/Pushcli | 1 |
| Rcr0 | mit-pdos/biscuit | amd64/Rcr0 | 1 |
| Rcr2 | mit-pdos/biscuit | amd64/Rcr2 | 1 |
| Rcr3 | mit-pdos/biscuit | amd64/Rcr3 | 1 |
| Rcr4 | mit-pdos/biscuit | amd64/Rcr4 | 1 |
| Rdmsr | mit-pdos/biscuit | amd64/Rdmsr | 1 |
| ReadCR2 | gopher-os/gopher-os | amd64/ReadCR2 | 1 |
| ReadMSR | usbarmory/tamago | amd64/ReadMSR | 1 |
| Sigreturn | gvisor/gvisor | amd64/Sigreturn | 1 |
| SwitchPDT | gopher-os/gopher-os | amd64/SwitchPDT | 1 |
| WriteMSR | usbarmory/tamago | amd64/WriteMSR | 1 |
| _Gscpu | mit-pdos/biscuit | amd64/_Gscpu | 1 |
| _sysentry | mit-pdos/biscuit | amd64/_sysentry | 1 |
| _userint | mit-pdos/biscuit | amd64/_userint | 1 |
| avxInit | icexin/eggos | amd64/avxInit | 1 |
| installIDT | gopher-os/gopher-os | amd64/installIDT | 1 |
| loadSSInt3 | gvisor/gvisor | amd64/loadSSInt3 | 1 |
| rdDR6 | gvisor/gvisor | amd64/rdDR6 | 1 |
| rdmsr | icexin/eggos | amd64/rdmsr | 1 |
| retjmp | gvisor/gvisor | amd64/retjmp | 1 |
| sigreturn__sigaction | bytedance/tango, cloudflare/go | amd64/sigreturn__sigaction | 1 |
| sseInit | icexin/eggos | amd64/sseInit | 1 |
| trapret | mit-pdos/biscuit | amd64/trapret | 1 |
| twiddleRegsFault | gvisor/gvisor | amd64_arm64/twiddleRegsFault | 1 |
| wrDR0 | gvisor/gvisor | amd64/wrDR0 | 1 |
| wrDR6 | gvisor/gvisor | amd64/wrDR6 | 1 |
| wrDR7 | gvisor/gvisor | amd64/wrDR7 | 1 |
| wrmsr | icexin/eggos | amd64/wrmsr | 1 |

## 语料缺失符号/类型（42 行，27 函数）

单函数切片丢失上游支撑定义：同文件静态符号、GLOBL 数据表、接口类型、未收录的包/类型。

| 函数 | 所在项目 | 版本路径 | 行数 |
|---|---|---|---:|
| Compare | seccome/Ehoney | amd64_arm64/Compare | 2 |
| Index | cloudflare/go, mit-pdos/biscuit, seccome/Ehoney | amd64_arm64/Index/linux_biscuit; amd64_arm64/Index/linux_ehoney | 3 |
| IndexByte | cloudflare/go, seccome/Ehoney | amd64_arm64/IndexByte/linux_cloudflare_go | 1 |
| IndexByteString | cloudflare/go, mit-pdos/biscuit, seccome/Ehoney | amd64_arm64/IndexByteString/linux_cloudflare_go | 1 |
| IndexString | cloudflare/go, mit-pdos/biscuit, seccome/Ehoney | amd64_arm64/IndexString/linux_biscuit; amd64_arm64/IndexString/linux_ehoney | 3 |
| addMulVVW1024 | bytedance/tango, cloudflare/go, dedis/kyber 等 6 个 | amd64_arm64/addMulVVW1024/linux_gmsm; amd64_arm64/addMulVVW1024/linux_golang_go_and_tango; amd64_arm64/addMulVVW1024/linux_supermicro_product_key | 3 |
| addMulVVW1536 | bytedance/tango, cloudflare/go, dedis/kyber 等 6 个 | amd64_arm64/addMulVVW1536/linux_gmsm; amd64_arm64/addMulVVW1536/linux_golang_go_and_tango; amd64_arm64/addMulVVW1536/linux_supermicro_product_key | 3 |
| addMulVVW2048 | bytedance/tango, cloudflare/go, dedis/kyber 等 6 个 | amd64_arm64/addMulVVW2048/linux_gmsm; amd64_arm64/addMulVVW2048/linux_golang_go_and_tango; amd64_arm64/addMulVVW2048/linux_supermicro_product_key | 3 |
| addMulVVW256 | emmansun/gmsm | amd64_arm64/addMulVVW256 | 1 |
| blocksAVX2 | EddieIvan01/iox | amd64/blocks/linux_iox_hardware | 1 |
| blocksSSSE3 | EddieIvan01/iox | amd64/blocks/linux_iox_hardware | 1 |
| buildDtable_asm | ccfos/huatuo, moby/buildkit, neuvector/neuvector 等 4 个 | amd64_arm64/buildDtable_asm/linux_buildkit_and_2_more | 1 |
| decode64AVX2 | solana-foundation/solana-go | amd64/decode64AVX2 | 1 |
| dieTrampoline | gvisor/gvisor | amd64_arm64/dieTrampoline | 2 |
| encode32AVX2 | solana-foundation/solana-go | amd64/encode32AVX2 | 1 |
| encode64AVX2 | solana-foundation/solana-go | amd64/encode64AVX2 | 1 |
| exitThread | bytedance/tango, cloudflare/go, golang/go 等 6 个 | amd64_arm64/exitThread/linux_golang_go | 2 |
| filterCheck | parquet-go/parquet-go | amd64/filterCheck | 1 |
| filterInsert | parquet-go/parquet-go | amd64/filterInsert | 1 |
| filterInsertBulk | parquet-go/parquet-go | amd64/filterInsertBulk | 1 |
| memmove | mit-pdos/biscuit, zboya/golang_runtime_reading | amd64_arm64/memmove/linux_biscuit; amd64_arm64/memmove/linux_golang_runtime_reading | 2 |
| secretEraseRegisters | bytedance/tango, golang/go | amd64_arm64/secretEraseRegisters/linux_tango | 1 |
| signalHandler | ProjectClash/Clash-Legacy, gvisor/gvisor | amd64_arm64/signalHandler | 2 |
| supportsAVX | BytomDAO/bytom, Golangltd/codeclass | amd64/supportsAVX | 1 |
| supportsAVX2 | BytomDAO/bytom, Golangltd/codeclass | amd64/supportsAVX2 | 1 |
| sysMmap | mit-pdos/biscuit | amd64/sysMmap/linux_biscuit | 1 |
| sysMunmap | mit-pdos/biscuit | amd64/sysMunmap/linux_biscuit | 1 |

## sanitizer/工具构建环境（26 行，16 函数）

asan/msan/lsan/valgrind 标签及 sanitizer 运行时依赖；两机无 libasan 且需特殊构建。

| 函数 | 所在项目 | 版本路径 | 行数 |
|---|---|---|---:|
| asanpoison | bytedance/tango, cloudflare/go, golang/go | amd64_arm64/asanpoison/linux_tango_and_cloudflare_go | 2 |
| asanregisterglobals | bytedance/tango, cloudflare/go, golang/go | amd64_arm64/asanregisterglobals/linux_tango_and_cloudflare_go | 2 |
| asanunpoison | bytedance/tango, cloudflare/go, golang/go | amd64_arm64/asanunpoison/linux_tango_and_cloudflare_go | 2 |
| doasanread | bytedance/tango, cloudflare/go, golang/go | amd64_arm64/doasanread/linux_tango_and_cloudflare_go | 2 |
| doasanwrite | bytedance/tango, cloudflare/go, golang/go | amd64_arm64/doasanwrite/linux_tango_and_cloudflare_go | 2 |
| domsanread | bytedance/tango, cloudflare/go, golang/go 等 6 个 | amd64_arm64/domsanread/linux_tango_and_cloudflare_go | 2 |
| lsandoleakcheck | bytedance/tango, golang/go | amd64_arm64/lsandoleakcheck/linux_tango | 2 |
| lsanregisterrootregion | bytedance/tango, golang/go | amd64_arm64/lsanregisterrootregion/linux_tango | 1 |
| lsanunregisterrootregion | bytedance/tango, golang/go | amd64_arm64/lsanunregisterrootregion/linux_tango | 1 |
| msanfree | bytedance/tango, cloudflare/go, golang/go 等 6 个 | amd64_arm64/msanfree/linux_tango | 1 |
| msanmalloc | bytedance/tango, cloudflare/go, golang/go 等 6 个 | amd64_arm64/msanmalloc/linux_tango | 1 |
| msanmove | bytedance/tango, cloudflare/go, golang/go 等 4 个 | amd64_arm64/msanmove/linux_ehoney; amd64_arm64/msanmove/linux_tango | 4 |
| msanwrite | bytedance/tango, cloudflare/go, golang/go 等 6 个 | amd64_arm64/msanwrite/linux_tango | 1 |
| racewritepc | mit-pdos/biscuit, zboya/golang_runtime_reading | amd64/racewritepc | 1 |
| racewriterangepc1 | mit-pdos/biscuit, zboya/golang_runtime_reading | amd64/racewriterangepc1 | 1 |
| valgrindClientRequest | bytedance/tango, golang/go | amd64_arm64/valgrindClientRequest | 1 |

## 语义不可观测/纯提示（16 行，12 函数）

纯提示指令（PAUSE/PREFETCH/NT 存储等）或特权但结果不可观测（fs_null/gs_null）。

| 函数 | 所在项目 | 版本路径 | 行数 |
|---|---|---|---:|
| Htpause | mit-pdos/biscuit | amd64/Htpause | 1 |
| PrefetchN | weaviate/weaviate | amd64_arm64/PrefetchN | 2 |
| SetAX | icexin/eggos | amd64/SetAX | 1 |
| __init_newline_delimiters_avx512 | minio/simdjson-go | amd64/__init_newline_delimiters_avx512 | 1 |
| __init_odd_backslash_sequences_avx512 | minio/simdjson-go | amd64/__init_odd_backslash_sequences_avx512 | 1 |
| __init_quote_mask_and_bits_avx512 | minio/simdjson-go | amd64/__init_quote_mask_and_bits_avx512 | 1 |
| __init_whitespace_and_structurals_avx512 | minio/simdjson-go | amd64/__init_whitespace_and_structurals_avx512 | 1 |
| fs_null | mit-pdos/biscuit | amd64/fs_null | 1 |
| gs_null | mit-pdos/biscuit | amd64/gs_null | 1 |
| osyield | golang/go, seccome/Ehoney, zboya/golang_runtime_reading | amd64_arm64/osyield/linux_golang_go | 2 |
| spinHint | smarty/go-disruptor | amd64_arm64/spinHint | 2 |
| spinloop | gvisor/gvisor | amd64_arm64/spinloop | 2 |

## failed：语义/契约待上游核对（14 行，10 函数）

差分失败但疑因旧版约定/字序/调用上下文/合成输入不满足退出契约；需上游参考或调用方确认。

| 函数 | 所在项目 | 版本路径 | 行数 |
|---|---|---|---:|
| decodeBlocks | erigontech/erigon | amd64_arm64/decodeBlocks | 1 |
| decompress4x_8b_main_loop_amd64 | Psiphon-Labs/psiphon-tunnel-core, moby/buildkit, neuvector/neuvector 等 4 个 | amd64_arm64/decompress4x_8b_main_loop/linux_buildkit_and_2_more; amd64_arm64/decompress4x_8b_main_loop/linux_psiphon_tunnel_core | 2 |
| decompress4x_8b_main_loop_bmi2 | Psiphon-Labs/psiphon-tunnel-core, moby/buildkit, neuvector/neuvector 等 4 个 | amd64_arm64/decompress4x_8b_main_loop/linux_buildkit_and_2_more; amd64_arm64/decompress4x_8b_main_loop/linux_psiphon_tunnel_core | 2 |
| decryptBlockAsm | Psiphon-Labs/psiphon-tunnel-core, bytedance/tango, cloudflare/go 等 7 个 | amd64_arm64/decryptBlockAsm/linux_ehoney; amd64_arm64/decryptBlockAsm/linux_tango_and_psiphon_tunnel_core | 2 |
| eia256RoundTag8 | emmansun/gmsm | amd64_arm64/eia256RoundTag8 | 1 |
| eiaRoundTag4 | emmansun/gmsm | amd64_arm64/eiaRoundTag4 | 1 |
| encryptBlockAsm | Psiphon-Labs/psiphon-tunnel-core, bytedance/tango, cloudflare/go 等 7 个 | amd64_arm64/encryptBlockAsm/linux_ehoney; amd64_arm64/encryptBlockAsm/linux_tango_and_psiphon_tunnel_core | 2 |
| goid | yaklang/yaklang | amd64_arm64/goid/linux_yaklang | 1 |
| p256OrdReduce | emmansun/gmsm | amd64_arm64/p256OrdReduce | 1 |
| rshVU | bytedance/tango, golang/go | amd64_arm64/rshVU | 1 |

## 寄存器调用约定（12 行，12 函数）

TEXT $0 无 FP 槽、入参在寄存器（DI/SI/DX/CX/R8/YMM 等），Go 编译器无法装载；或 NEEDCTXT 需要调用方上下文。

| 函数 | 所在项目 | 版本路径 | 行数 |
|---|---|---|---:|
| __finalize_structurals | minio/simdjson-go | amd64/__finalize_structurals | 1 |
| __finalize_structurals_avx512 | minio/simdjson-go | amd64/__finalize_structurals | 1 |
| __find_newline_delimiters | minio/simdjson-go | amd64/__find_newline_delimiters | 1 |
| __find_newline_delimiters_avx512 | minio/simdjson-go | amd64/__find_newline_delimiters | 1 |
| __find_quote_mask_and_bits | minio/simdjson-go | amd64/__find_quote_mask_and_bits | 1 |
| __find_quote_mask_and_bits_avx512 | minio/simdjson-go | amd64/__find_quote_mask_and_bits | 1 |
| __find_whitespace_and_structurals | minio/simdjson-go | amd64/__find_whitespace_and_structurals | 1 |
| __find_whitespace_and_structurals_avx512 | minio/simdjson-go | amd64/__find_whitespace_and_structurals | 1 |
| __flatten_bits_incremental | minio/simdjson-go | amd64/__flatten_bits_incremental | 1 |
| asmFunTwiceClosureBody | chai2010/advanced-go-programming-book | amd64/asmFunTwiceClosureBody | 1 |
| loadSSSyscall | gvisor/gvisor | amd64/loadSSSyscall | 1 |
| settls | golang/go, seccome/Ehoney | amd64/settls/linux_golang_go | 1 |

## 与 Go runtime 符号冲突/缺失（10 行，7 函数）

TEXT runtime·X 与 Go 1.26 runtime 同名符号重复定义，或依赖未收录/缺失的 runtime 内部符号（hackmode、useAVXmemmove 等）。

| 函数 | 所在项目 | 版本路径 | 行数 |
|---|---|---|---:|
| open | bytedance/tango, cloudflare/go, golang/go 等 6 个 | amd64_arm64/open/linux_tango_and_cloudflare_go | 1 |
| raise | golang/go, mit-pdos/biscuit, seccome/Ehoney 等 4 个 | amd64_arm64/raise/linux_biscuit; amd64_arm64/raise/linux_golang_go | 2 |
| rt_sigaction | golang/go, mit-pdos/biscuit, seccome/Ehoney | amd64_arm64/rt_sigaction/linux_biscuit; amd64_arm64/rt_sigaction/linux_golang_go | 2 |
| rtsigprocmask | golang/go, mit-pdos/biscuit, seccome/Ehoney 等 4 个 | amd64_arm64/rtsigprocmask/linux_biscuit; amd64_arm64/rtsigprocmask/linux_golang_go | 2 |
| sysMmap | bytedance/tango, cloudflare/go, golang/go 等 5 个 | amd64_arm64/sysMmap/linux_tango_and_cloudflare_go | 1 |
| sysMunmap | bytedance/tango, cloudflare/go, golang/go 等 5 个 | amd64_arm64/sysMunmap/linux_tango_and_cloudflare_go | 1 |
| timer_settime | bytedance/tango, golang/go | amd64_arm64/timer_settime/linux_golang_go | 1 |

## 运行异常/取证受阻（10 行，6 函数）

运行期 SIGSEGV/挂起/超时或取证受阻，原因待查（部分为 syscall 上下文或宿主限制）。

| 函数 | 所在项目 | 版本路径 | 行数 |
|---|---|---|---:|
| decompress1x_main_loop_amd64 | ccfos/huatuo | amd64/decompress1x_main_loop | 1 |
| eia256RoundTag16 | emmansun/gmsm | amd64_arm64/eia256RoundTag16 | 1 |
| exit | bytedance/tango, cloudflare/go, golang/go 等 6 个 | amd64_arm64/exit/linux_biscuit; amd64_arm64/exit/linux_tango_and_cloudflare_go | 2 |
| futex | bytedance/tango, golang/go, mit-pdos/biscuit 等 5 个 | amd64_arm64/futex/linux_biscuit; amd64_arm64/futex/linux_golang_go | 2 |
| madvise | bytedance/tango, cloudflare/go, golang/go 等 6 个 | amd64_arm64/madvise/linux_biscuit; amd64_arm64/madvise/linux_golang_runtime_reading; amd64_arm64/madvise/linux_tango_and_cloudflare_go | 3 |
| sys_exit | usbarmory/tamago | amd64_arm64/sys_exit | 1 |

## failed：疑似真实缺陷/高置信异常信号（9 行，7 函数）

差分失败或运行异常的可复现信号：BinarySearch 越界读、updateAsm CRC 不符、gcmAesFinish 双架构不一致、bytesSSE2mini bench 崩溃、accumSSE2 双内核不一致、f1600x4AVX2 turbo 失败、ladderstep 契约差异。

| 函数 | 所在项目 | 版本路径 | 行数 |
|---|---|---|---:|
| BinarySearch | chai2010/advanced-go-programming-book | amd64/BinarySearch | 1 |
| accumSSE2 | bytedance/gopkg | amd64/accum/xxhash3 | 1 |
| bytesSSE2mini | Golangltd/codeclass | amd64/xorBytesMini | 1 |
| f1600x4AVX2 | cloudflare/circl, cloudflare/go, podman-container-tools/buildah 等 4 个 | amd64/f1600x4AVX2/linux_circl_and_2_more | 1 |
| gcmAesFinish | Psiphon-Labs/psiphon-tunnel-core, bytedance/tango, golang/go 等 6 个 | amd64_arm64/gcmAesFinish/linux_ehoney_aes; amd64_arm64/gcmAesFinish/linux_tango_and_psiphon_tunnel_core_gcm | 2 |
| ladderstep | BytomDAO/bytom, Golangltd/codeclass, eolinker/goku_lite 等 7 个 | amd64/ladderstep | 2 |
| updateAsm | Psiphon-Labs/psiphon-tunnel-core | amd64_arm64/updateAsm | 1 |

## race 构建环境（8 行，8 函数）

需要 race 检测器/race build tag 及 race runtime 符号（racy 符号未收录）。

| 函数 | 所在项目 | 版本路径 | 行数 |
|---|---|---|---:|
| initStubProcess | gvisor/gvisor | amd64_arm64/initStubProcess | 1 |
| racefuncenter | mit-pdos/biscuit, zboya/golang_runtime_reading | amd64/racefuncenter | 1 |
| racereadpc | mit-pdos/biscuit, zboya/golang_runtime_reading | amd64/racereadpc | 1 |
| racereadrangepc1 | mit-pdos/biscuit, zboya/golang_runtime_reading | amd64/racereadrangepc1 | 1 |
| stub | gvisor/gvisor | amd64_arm64/stub | 1 |
| syscallLoop | gvisor/gvisor | amd64_arm64/syscallLoop | 1 |
| touch | gvisor/gvisor | amd64_arm64/touch | 1 |
| twiddleRegsSyscall | gvisor/gvisor | amd64_arm64/twiddleRegsSyscall | 1 |

## failed：遗留测试自身问题（非汇编缺陷）（5 行，5 函数）

语料既有测试/工具配置问题：mul128 期望序写反、AsmAddSlice go.mod 1.21、BSF 常量溢出、ptrToFunc 期望错误。

| 函数 | 所在项目 | 版本路径 | 行数 |
|---|---|---|---:|
| AsmAddSlice__todo | chai2010/advanced-go-programming-book | amd64/AsmAddSlice__todo | 1 |
| BSF | chai2010/advanced-go-programming-book | amd64/BSF | 1 |
| BSF32 | chai2010/advanced-go-programming-book | amd64/BSF32 | 1 |
| mul128 | Ptkatz/OrcaC2 | amd64/mul128 | 1 |
| ptrToFunc | chai2010/advanced-go-programming-book | amd64/ptrToFunc | 1 |

## 跨目录 include 解析（5 行，4 函数）

原 .s 跨目录 include/shim 在 Go 1.26 汇编器被解析到 GOROOT/GOPATH/pkg 导致构建失败（arm64/amd64 均有）。

| 函数 | 所在项目 | 版本路径 | 行数 |
|---|---|---|---:|
| setitimer | golang/go, seccome/Ehoney, zboya/golang_runtime_reading | amd64_arm64/setitimer/linux_golang_go | 1 |
| sigaltstack | bytedance/tango, cloudflare/go, golang/go 等 4 个 | amd64_arm64/sigaltstack/linux_biscuit; amd64_arm64/sigaltstack/linux_tango_and_cloudflare_go | 2 |
| sysSigaction | zboya/golang_runtime_reading | amd64/sysSigaction | 1 |
| write | zboya/golang_runtime_reading | amd64_arm64/write/linux_golang_runtime_reading | 1 |

## GHASH 语境/锚点缺失（4 行，1 函数）

gcmAesData 内核非逐块 GHASH 语义且缺 ks↔key 锚点，4 类锚定尝试全失败；双架构 golden 留证。

| 函数 | 所在项目 | 版本路径 | 行数 |
|---|---|---|---:|
| gcmAesData | Psiphon-Labs/psiphon-tunnel-core, bytedance/tango, golang/go 等 6 个 | amd64_arm64/gcmAesData/linux_ehoney_aes; amd64_arm64/gcmAesData/linux_tango_and_psiphon_tunnel_core_gcm | 4 |

## failed：主机/环境兼容（非汇编缺陷）（2 行，2 函数）

swizzleOpaqueAVX2NT 的 MOVNTDQU 在该 amd64 主机 SIGSEGV；getCPUID70 的 CPUID 与 /proc/cpuinfo 在 VM 不一致（正常环境差异）+ bench 挂起。

| 函数 | 所在项目 | 版本路径 | 行数 |
|---|---|---|---:|
| getCPUID70 | go-delve/delve | amd64/getCPUID70 | 1 |
| swizzleOpaqueAVX2NT | TCNOco/TcNo-Acc-Switcher | amd64/swizzleOpaque | 1 |

## failed：其他（2 行，2 函数）

| 函数 | 所在项目 | 版本路径 | 行数 |
|---|---|---|---:|
| afterGoFunctionCallEntrypoint | wazero/wazero | amd64/afterGoFunctionCallEntrypoint | 1 |
| stubCall | gvisor/gvisor | amd64_arm64/stubCall/linux_gvisor_ptrace | 1 |

## 上游参考装配语境（siphash blocks）（2 行，1 函数）

blocksAmd64SSE2 需上游变体源；四类候选参考均不匹配。

| 函数 | 所在项目 | 版本路径 | 行数 |
|---|---|---|---:|
| blocksAmd64SSE2 | Golangltd/codeclass, Psiphon-Labs/psiphon-tunnel-core | amd64/blocksAmd64SSE2/linux_codeclass; amd64/blocksAmd64SSE2/linux_psiphon_tunnel_core | 2 |

## 测试自由度受限（2 行，2 函数）

permute4AVX2：_test.go 中声明数据符号时 Go 1.26 结果错误；需放宽允许非测试声明 .go。

| 函数 | 所在项目 | 版本路径 | 行数 |
|---|---|---|---:|
| permute4AVX2 | emmansun/gmsm | amd64/permute4AVX2 | 1 |
| stubCall | gvisor/gvisor | amd64_arm64/stubCall/linux_gvisor_ptrace | 1 |

## 运行时上下文/上游调用方缺失（2 行，2 函数）

需要上游装配语境/调用方：aesBytesBatchGenHashStates（hashtable）、Addrs（runtime.main ABI0/main_main 无符号）。

| 函数 | 所在项目 | 版本路径 | 行数 |
|---|---|---|---:|
| Addrs | go-qml/qml | amd64/Addrs | 1 |
| aesBytesBatchGenHashStates | matrixorigin/matrixone | amd64_arm64/aesBytesBatchGenHashStates | 1 |

## cgo 依赖（1 行，1 函数）

set_crosscall2 依赖 cgo 符号链，无 cgo 环境将写 nil 崩溃。

| 函数 | 所在项目 | 版本路径 | 行数 |
|---|---|---|---:|
| set_crosscall2 | bytedance/tango, cloudflare/go, golang/go | amd64_arm64/set_crosscall2 | 1 |

## 上游参考装配语境（rle bitpack）（1 行，1 函数）

combinedBoundsInt64 依赖上游数据表/变体语义。

| 函数 | 所在项目 | 版本路径 | 行数 |
|---|---|---|---:|
| combinedBoundsInt64 | parquet-go/parquet-go | amd64/combinedBoundsInt64 | 1 |

## 工具链观察（1 行，1 函数）

SyscallWrite_Linux 功能正确但 Go 1.26 返回值恒为 4，疑特定 NOSPLIT $0 布局工具链问题。

| 函数 | 所在项目 | 版本路径 | 行数 |
|---|---|---|---:|
| SyscallWrite_Linux | chai2010/advanced-go-programming-book | amd64/SyscallWrite_Linux | 1 |

## 构建标签/入口名限制（包装不可行）（1 行，1 函数）

_hasAVX2 入口 .s 以 _ 开头被 go 工具忽略，且原 .s 含 //go:build，包装 #include 在汇编期报 misplaced //go:build comment。

| 函数 | 所在项目 | 版本路径 | 行数 |
|---|---|---|---:|
| _hasAVX2 | RoaringBitmap/roaring | amd64/_hasAVX2 | 1 |

## 语料缺陷（构建标签/重复符号冲突）（1 行，1 函数）

combinedBoundsInt64 同目录两个 .s 构建标签相同且都定义 GLOBL swap32，链接 duplicate definition。

| 函数 | 所在项目 | 版本路径 | 行数 |
|---|---|---|---:|
| combinedBoundsInt64AVX512 | parquet-go/parquet-go | amd64/combinedBoundsInt64 | 1 |
