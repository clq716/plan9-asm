# 接进上游项目的结果

> 统计和行号对应分组前的 `46d9dc41`。以下链接已按新目录调整，当前通用语料见[移植索引](../index.csv)，密码学语料见[独立索引](../crypto/index.csv)。

把 arm64 函数接进上游项目，在 920B 上跑项目自带的测试，再用公开接口与纯 Go 构建比较速度。上游源码取语料收录的那个提交，klauspost/compress 例外，取的是包含这些汇编的 v1.18.0。改过的上游源码不在本仓库里。不能整体构建的项目只测了相关的包，或按它的调用代码写最小调用；代码与别的项目相同、没有重复运行的，各节里也写明。

各节共用的说法：

- **对照测试**：把同一批随机、边界和损坏的输入分别交给接了汇编的版本和纯 Go 版，比较结果。写明与 x86 原汇编（或原版）一致的，同样的输入还在 x86 上交给 amd64 原汇编，结果摘要与 920B 相同；没有写的，只与纯 Go 或标准库比较过。
- **改错检查**：把接入的函数逐个改成直接返回，或返回错误的值，再跑同样的测试。能发现错误，说明测试确实执行到了这个函数。
- **CPU 特性**：列出需要可选特性的函数，名字与 `/proc/cpuinfo` 相同；没有这一行的，ARMv8.0 就能运行。汇编里不检测，接入时要先判断，没有这项特性就走纯 Go 或上游原来的实现，否则会触发非法指令。测试只在 920B 上做，它具备这里列出的全部特性，没有特性时改走别的实现这一步没有测过。
- **速度**：纯 Go 和汇编各测 5 次以上，取最小值。测试期间机器上还有别的任务，5% 以内的差别不算快慢。有“上游 arm64”一列的，是上游自带的 arm64 构建在同一基准上的时间。

表中“走不到的”指已经接上、但公开接口或上游代码不会调用的函数，多数由测试直接调用。“没有接的”指来自这个项目、但没有在这个项目里接的目录，其中 [mixBlocksSSE2/linux_goku_lite](../crypto/corpus/mixblockssse2/argon2_shared/arm64/goku_lite/)、[xorBlocksSSE2/linux_goku_lite](../crypto/corpus/xorblockssse2/argon2_shared/arm64/goku_lite/) 在哪个项目里都没有接过，其余在收录同样代码的别的项目里接过。

| 项目 | 提交 | 接入的目录数 | 走不到的 | 没有接的 |
|---|---|---:|---:|---:|
| [0xPolygon/bor](#0xpolygonbor) | b64ddae6df80 | 1 | 0 | 0 |
| [atmanos/atmanos](#atmanosatmanos) | b957d1ff4f2a | 1 | 0 | 0 |
| [bytedance/gopkg](#bytedancegopkg) | 7d9cd87879e6 | 1 | 0 | 0 |
| [bytedance/tango](#bytedancetango) | 0651925c427c | 6 | 1 | 3 |
| [BytomDAO/bytom](#bytomdaobytom) | bbcba3df6075 | 10 | 0 | 0 |
| [celo-org/celo-blockchain](#celo-orgcelo-blockchain) | b1b88599dae4 | 17 | 0 | 1 |
| [cespare/xxhash](#cesparexxhash) | ab37246c889f | 3 | 0 | 0 |
| [chai2010/advanced-go-programming-book](#chai2010advanced-go-programming-book) | 4447d098a22b | 21 | 5 | 0 |
| [cloudflare/cfssl](#cloudflarecfssl) | e67926cc38c8 | 6 | 0 | 1 |
| [cloudflare/circl](#cloudflarecircl) | 31be93db4772 | 66 | 3 | 0 |
| [cloudflare/go](#cloudflarego) | 37bc41c6ff79 | 7 | 0 | 45 |
| [Consensys-inc-archive/quorum](#consensys-inc-archivequorum) | 5ffacc482866 | 12 | 0 | 1 |
| [Consensys-Incorporated/gnark-crypto](#consensys-incorporatedgnark-crypto) | ab8d0bc4707b | 5 | 0 | 0 |
| [decred/dcrd](#decreddcrd) | 1468d0bc71ad | 3 | 0 | 0 |
| [dgraph-io/ristretto](#dgraph-ioristretto) | a56a38ebeec7 | 1 | 0 | 0 |
| [diamondburned/gotk4](#diamondburnedgotk4) | 9eed049e9141 | 2 | 1 | 0 |
| [EddieIvan01/iox](#eddieivan01iox) | 64235afced91 | 2 | 0 | 0 |
| [emmansun/gmsm](#emmansungmsm) | 89d7ddf79264 | 49 | 3 | 0 |
| [enfein/mieru](#enfeinmieru) | 4ebaaae1e627 | 2 | 0 | 0 |
| [eolinker/goku_lite](#eolinkergoku_lite) | 553e6cf2b22a | 9 | 0 | 6 |
| [erigontech/erigon](#erigontecherigon) | cec3cf6a85b4 | 1 | 0 | 1 |
| [gobwas/ws](#gobwasws) | c74a7c3cebd1 | 1 | 0 | 0 |
| [goccy/go-json](#goccygo-json) | 476d0bbccc7a | 5 | 0 | 0 |
| [golang/crypto](#golangcrypto) | 988db5b9fb6e | 7 | 0 | 0 |
| [golang/go](#golanggo) | 1192fc9be834 | 11 | 1 | 1 |
| [golang/image](#golangimage) | 884d13f74718 | 6 | 0 | 0 |
| [Golangltd/codeclass](#golangltdcodeclass) | 77a558381c76 | 19 | 0 | 0 |
| [gonum/gonum](#gonumgonum) | 704eec13148f | 33 | 5 | 0 |
| [google/font-go](#googlefont-go) | 3ece47074697 | 1 | 0 | 0 |
| [GoogleCloudPlatform/scion](#googlecloudplatformscion) | 67601eb8099d | 1 | 0 | 0 |
| [gorgonia/gorgonia](#gorgoniagorgonia) | d7a3ce27c9a1 | 1 | 0 | 0 |
| [icexin/eggos](#icexineggos) | 78b167e4f349 | 1 | 0 | 0 |
| [intel/fastgo](#intelfastgo) | 9dafba17efe2 | 17 | 9 | 0 |
| [intel/svr-info](#intelsvr-info) | a6b93d534001 | 1 | 0 | 0 |
| [klauspost/compress](#klauspostcompress) | 8e79dc4b98d4 | 10 | 1 | 0 |
| [kubernetes-retired/contrib](#kubernetes-retiredcontrib) | 89f6948e2457 | 5 | 0 | 0 |
| [milvus-io/milvus](#milvus-iomilvus) | 1b05dd5d8cad | 2 | 0 | 0 |
| [minio/highwayhash](#miniohighwayhash) | 070ab1a87a76 | 3 | 0 | 0 |
| [minio/simdjson-go](#miniosimdjson-go) | 20f0d8f7fb4b | 9 | 8 | 0 |
| [mit-dci/lit](#mit-dcilit) | 8c3d3b49f2ce | 1 | 0 | 0 |
| [mit-pdos/biscuit](#mit-pdosbiscuit) | 70d8496d1d31 | 22 | 5 | 1 |
| [monetr/monetr](#monetrmonetr) | 8aadaca31f8d | 6 | 2 | 0 |
| [Netflix/rend](#netflixrend) | d3db570668d3 | 1 | 0 | 0 |
| [nlpodyssey/spago](#nlpodysseyspago) | 3130dda65756 | 46 | 24 | 0 |
| [okx/go-wallet-sdk](#okxgo-wallet-sdk) | 89c5153f4669 | 12 | 0 | 1 |
| [parquet-go/parquet-go](#parquet-goparquet-go) | 047e1ba3dbbe | 89 | 2 | 0 |
| [piotrnar/gocoin](#piotrnargocoin) | af6c90bfdda2 | 5 | 0 | 0 |
| [ProjectClash/Clash-Legacy](#projectclashclash-legacy) | da4952d3cac6 | 2 | 0 | 0 |
| [Psiphon-Labs/psiphon-tunnel-core](#psiphon-labspsiphon-tunnel-core) | bdec6f5b0311 | 18 | 0 | 10 |
| [Ptkatz/OrcaC2](#ptkatzorcac2) | 8e11fd2cc528 | 4 | 0 | 1 |
| [qtgolang/SunnyNet](#qtgolangsunnynet) | c17568ae9e0d | 2 | 0 | 64 |
| [RoaringBitmap/roaring](#roaringbitmaproaring) | ac94a9f6742f | 18 | 1 | 0 |
| [seccome/Ehoney](#seccomeehoney) | 3712e644d326 | 5 | 0 | 6 |
| [segmentio/asm](#segmentioasm) | 1cfacc81a878 | 44 | 0 | 0 |
| [slackhq/nebula](#slackhqnebula) | de4321eabc69 | 1 | 0 | 0 |
| [smarty/go-disruptor](#smartygo-disruptor) | ef0337c72db6 | 1 | 0 | 0 |
| [solana-foundation/solana-go](#solana-foundationsolana-go) | 577fe29b6b23 | 4 | 0 | 0 |
| [SolarLune/tetra3d](#solarlunetetra3d) | 5c6f80a026f8 | 1 | 0 | 0 |
| [sourcegraph/sourcegraph-public-snapshot](#sourcegraphsourcegraph-public-snapshot) | c864f15af264 | 3 | 1 | 0 |
| [svent/sift](#sventsift) | 76db109f2aea | 2 | 0 | 0 |
| [TCNOco/TcNo-Acc-Switcher](#tcnocotcno-acc-switcher) | 348f339bce67 | 2 | 0 | 0 |
| [v2fly/v2ray-core](#v2flyv2ray-core) | 1d5839f89560 | 2 | 0 | 0 |
| [vllm-project/semantic-router](#vllm-projectsemantic-router) | 711452ac8a04 | 3 | 0 | 0 |
| [wazero/wazero](#wazerowazero) | 403749ff39e0 | 2 | 0 | 0 |
| [weaviate/weaviate](#weaviateweaviate) | ecb637e4761f | 8 | 0 | 0 |
| [yaklang/yaklang](#yaklangyaklang) | 8bf2ad00455e | 1 | 0 | 0 |
| [yetone/magpie](#yetonemagpie) | fae35d539573 | 4 | 0 | 0 |
| [zboya/golang_runtime_reading](#zboyagolang_runtime_reading) | 1bdcdcc63335 | 11 | 0 | 4 |
| [zeebo/xxh3](#zeeboxxh3) | 3cb739cd10fe | 3 | 0 | 0 |
| [zuoyebang/bitalostored](#zuoyebangbitalostored) | 6150692f5a79 | 1 | 0 | 0 |

## 0xPolygon/bor

- **包**：crypto/blake2b
- **接入的函数**：[fSSE4/linux_bor_and_4_more](../crypto/corpus/fsse4/bor_and_4_more/arm64/)
- **测试**：整个项目接上后，crypto/blake2b 和 core/vm（含 blake2F 预编译合约的测试向量）的测试在 920B 上通过。对照测试一致，与 x86 原汇编也一致，输入含 F 的 0 到数千轮和最终块标志。改错检查通过。
- **接入时注意**：上游的 fAVX2、fAVX、fSSE4 接口相同，arm64 只需要一个。另有 8 个项目（go-ethereum、bsc 等）收录了同样的代码，没有逐个试。源码是 LGPL，移植按语义重写。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| blake2b.F 12 rounds | 219 | 129.8 | 1.69× |
| blake2b.F 1000 rounds | 17790 | 9865 | 1.80× |

## atmanos/atmanos

- **包**：runtime（最小调用）
- **接入的函数**：[lfence/linux_atmanos](../corpus/lfence/atmanos_runtime/arm64/)
- **测试**：最小调用：用上游 timeInfo.checkSystemTime 的代码读一个不断更新的共享页，2 秒内读到 176 万个不同快照，没有一个前后不一致。
- **接入时注意**：原版运行在 Xen 上，没有构建整个 Go 分支。

## bytedance/gopkg

- **包**：util/xxhash3
- **接入的函数**：[accum/xxhash3](../corpus/accum/shared/arm64/xxhash3/)
- **测试**：接入后 xxhash3 和 gopool 的上游测试通过。28694 个随机输入的 64 位和 128 位哈希与纯 Go 一致。
- **随机输入**：上游没有 fuzz 目标。自写的 FuzzHash 跑 30 秒、1271457 次，没有失败。
- **接入时注意**：只有 accum 一个汇编函数，超过 240 字节的输入才会走到；更短的输入仍是原来的 Go 代码。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| Hash 256 字节 | 35.86 | 23.47 | 1.53× |
| Hash 1024 字节 | 104.9 | 44.57 | 2.35× |
| Hash 4096 字节 | 391.5 | 126.7 | 3.09× |
| Hash 1048576 字节 | 98774 | 26888 | 3.67× |
| Hash128 256 字节 | 47.88 | 37.89 | 1.26× |
| Hash128 1024 字节 | 116.6 | 58.73 | 1.99× |
| Hash128 4096 字节 | 404.7 | 140.1 | 2.89× |
| Hash128 1048576 字节 | 98642 | 27003 | 3.65× |

## bytedance/tango

### crypto/internal/fips140/edwards25519、crypto/internal/fips140/edwards25519/field、crypto/ed25519、crypto/ecdh

- **接入的函数**：[feMul/linux_golang_go_and_2_more](../crypto/corpus/femul/field_shared/arm64/golang_go_and_2_more/)、[feSquare/linux_tango_and_psiphon_tunnel_core](../crypto/corpus/fesquare/field_shared/arm64/tango_and_psiphon_tunnel_core/)
- **测试**：没有编译 tango：它是 Go 的分支，这两个函数的汇编与 Go 1.26.10 标准库相同，测试在标准库上做，结果和速度见 golang/go 的 edwards25519 一节。
- **接入时注意**：接法见 golang/go 的 edwards25519 一节。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| BenchmarkScalarBaseMult | 18588 | 15358 | 1.21× |
| BenchmarkScalarMult | 60554 | 49308 | 1.23× |
| BenchmarkVarTimeDoubleScalarBaseMult | 58472 | 46574 | 1.26× |

### crypto/sha1、crypto/internal/fips140/sha256、crypto/internal/fips140/sha512

- **接入的函数**：[block/linux_golang_go_and_tango_sha1](../crypto/corpus/block/shared/arm64/golang_go_and_tango_sha1/)、[block/linux_golang_go_and_2_more_sha256](../crypto/corpus/block/shared/arm64/golang_go_and_2_more_sha256/)、[blockAVX2/linux_golang_go_and_2_more_sha512](../crypto/corpus/blockavx2/shared/arm64/golang_go_and_2_more_sha512/)
- **CPU 特性**：sha1：block/linux_golang_go_and_tango_sha1；sha2：block/linux_golang_go_and_2_more_sha256；sha512：blockAVX2/linux_golang_go_and_2_more_sha512
- **测试**：没有编译 tango：这三个包的汇编与 golang/go 逐字节相同，测试和速度见 golang/go 一节。
- **接入时注意**：接法与 golang/go 相同，日常使用不必换。

### internal/runtime/gc/scan

- **接入的函数**：[FilterNilAVX512/linux_tango](../corpus/filternilavx512/scan_shared/arm64/tango/)
- **CPU 特性**：sve：全部函数
- **测试**：没有编译 tango：移植的汇编与 golang/go 的那份逐字节相同，只在 golang/go 上测过。
- **接入时注意**：见 golang/go 的 internal/runtime/gc/scan 一节。

走不到的：

- [FilterNilAVX512/linux_tango](../corpus/filternilavx512/scan_shared/arm64/tango/)：arm64 上垃圾回收器不调用它，原因见 golang/go 一节

## BytomDAO/bytom

### lib/golang.org/x/crypto/curve25519

- **接入的函数**：[cswap/linux_bytom_and_4_more](../crypto/corpus/cswap/bytom_and_4_more/arm64/)、[freeze/linux_codeclass_and_2_more](../crypto/corpus/freeze/codeclass_and_2_more/arm64/)、[mul/linux_codeclass_and_2_more_curve25519](../crypto/corpus/mul/shared/arm64/codeclass_and_2_more_curve25519/)、[square/linux_codeclass_and_2_more](../crypto/corpus/square/codeclass_and_2_more/arm64/)、[ladderstep/linux_codeclass_and_2_more](../crypto/corpus/ladderstep/curve25519_shared/arm64/codeclass_and_2_more/)
- **测试**：用 x/crypto 2017-12-31 版的 curve25519 包测试，它的 Go 代码和汇编与本项目收录的相同。在 920B 上，包内测试、RFC 7748 向量和 1000 次迭代全部通过。对照测试 3.6 万次标量乘，含低阶点、未约减坐标和最高位为 1 的坐标，对照标准库 crypto/ecdh，移植版与 x86 原版结果相同。改错检查通过。
- **接入时注意**：接法：mont25519_amd64.go 改为在 arm64 上也编译，curve25519.go 排除 arm64。上游这一版的纯 Go 代码没有忽略坐标的最高位，与 RFC 7748 不符；amd64 汇编和移植版忽略这一位，是对的，所以换上汇编后这类输入的结果会变。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| curve25519 ScalarMult（自写） | 87797 | 37690 | 2.33× |

### lib/golang.org/x/crypto/blake2b、lib/golang.org/x/crypto/blake2s、lib/golang.org/x/crypto/salsa20/salsa、lib/golang.org/x/crypto/poly1305、lib/golang.org/x/crypto/sha3

- **接入的函数**：[hashBlocksSSE4/linux_bytom_and_2_more](../crypto/corpus/hashblockssse4/blake2b_shared/arm64/bytom_and_2_more/)、[hashBlocks/linux_bytom_and_2_more](../crypto/corpus/hashblocks/blake2s_shared/arm64/bytom_and_2_more/)、[keccakF1600/linux_bytom_and_3_more_sha3](../crypto/corpus/keccakf1600/bytom_and_3_more_sha3/arm64/)、[salsa2020XORKeyStream/linux_bytom_and_codeclass](../crypto/corpus/salsa2020xorkeystream/salsa_shared/arm64/bytom_and_codeclass/)、[poly1305/linux_bytom_and_3_more](../crypto/corpus/poly1305/bytom_and_3_more/arm64/)
- **测试**：x/crypto 副本里这五个包，以及用到它们的 nacl/box、nacl/secretbox、chacha20poly1305，自带的测试在 920B 上通过。对照测试一致，与 x86 原汇编也一致，输入含被改坏的认证标签；只有 Salsa20 在 64 位计数器高半部分不为零时与 x86 原汇编不同。改错检查通过。整个节点程序没有编译。
- **接入时注意**：接法：每个包把 *_amd64.go 的内容给 arm64 用，*_ref.go 排除 arm64。计数器高半部分不为零时，amd64 原版的 Salsa20 密钥流是错的，移植版与纯 Go 相同（见 [port-defects.md](port-defects.md)）。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| nacl/secretbox Seal 1KB | 4200 | 1137 | 3.69× |
| blake2b.Sum256 8KB | 12220 | 7742 | 1.58× |
| sha3.Sum256 1KB | 3626 | 2643 | 1.37× |

## celo-org/celo-blockchain

- **包**：crypto/bls12381、crypto/bls12377
- **接入的函数**：[add/linux_quorum_and_go_wallet_sdk_bls12381](../crypto/corpus/add/shared/arm64/quorum_and_go_wallet_sdk_bls12381/)、[addAssign/linux_quorum_and_go_wallet_sdk_bls12381](../crypto/corpus/addassign/shared/arm64/quorum_and_go_wallet_sdk_bls12381/)、[double/linux_quorum_and_go_wallet_sdk_bls12381](../crypto/corpus/double/shared/arm64/quorum_and_go_wallet_sdk_bls12381/)、[doubleAssign/linux_quorum_and_go_wallet_sdk_bls12381](../crypto/corpus/doubleassign/shared/arm64/quorum_and_go_wallet_sdk_bls12381/)、[sub/linux_quorum_and_go_wallet_sdk_bls12381](../crypto/corpus/sub/shared/arm64/quorum_and_go_wallet_sdk_bls12381/)、[subAssign/linux_quorum_and_go_wallet_sdk_bls12381](../crypto/corpus/subassign/shared/arm64/quorum_and_go_wallet_sdk_bls12381/)、[neg/linux_quorum_and_go_wallet_sdk_bls12381](../crypto/corpus/fn_neg/shared/arm64/quorum_and_go_wallet_sdk_bls12381/)、[laddAssign/linux_quorum_and_go_wallet_sdk_bls12381](../crypto/corpus/laddassign/quorum_and_go_wallet_sdk_bls12381/arm64/)、[lsubAssign/linux_quorum_and_go_wallet_sdk_bls12381](../crypto/corpus/lsubassign/quorum_and_go_wallet_sdk_bls12381/arm64/)、[mul/linux_quorum_and_go_wallet_sdk_bls12381](../crypto/corpus/mul/shared/arm64/quorum_and_go_wallet_sdk_bls12381/)、[add/linux_celo_blockchain_bls12377](../crypto/corpus/add/shared/arm64/celo_blockchain_bls12377/)、[addAssign/linux_celo_blockchain_bls12377](../crypto/corpus/addassign/shared/arm64/celo_blockchain_bls12377/)、[double/linux_celo_blockchain_bls12377](../crypto/corpus/double/shared/arm64/celo_blockchain_bls12377/)、[doubleAssign/linux_celo_blockchain_bls12377](../crypto/corpus/doubleassign/shared/arm64/celo_blockchain_bls12377/)、[sub/linux_celo_blockchain_bls12377](../crypto/corpus/sub/shared/arm64/celo_blockchain_bls12377/)、[subAssign/linux_celo_blockchain_bls12377](../crypto/corpus/subassign/shared/arm64/celo_blockchain_bls12377/)、[neg/linux_celo_blockchain_bls12377](../crypto/corpus/fn_neg/shared/arm64/celo_blockchain_bls12377/)
- **测试**：crypto/bls12381 和 crypto/bls12377 的全部测试在 920B 上通过。core/vm 依赖 cgo 库，没有整包编译；把其中 16 个 BLS 预编译合约的 Go 代码单独取出，跑上游的 2516 条向量（含 97 条应报错的），全部通过。对照测试：两条曲线各 48 万次，域运算对照 math/big，移植版、纯 Go 和 x86 原版结果相同。改错检查通过。
- **接入时注意**：接法与 Consensys-inc-archive/quorum 相同。BLS12-377 与 BLS12-381 共用同一个 mul、laddAssign、lsubAssign，模数从各自包的变量 modulus 和 inp 读取。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| crypto/bls12377 配对（自写） | 1666447 | 1001059 | 1.66× |
| crypto/bls12377 G1 标量乘（自写） | 34111 | 29704 | 1.15× |

## cespare/xxhash

- **包**：根目录
- **接入的函数**：[Sum64/linux_goku_lite_and_2_more](../corpus/sum64/shared/arm64/goku_lite_and_2_more/)、[writeBlocks/linux_goku_lite_and_ehoney](../corpus/writeblocks/xxhash_shared_6150b311/arm64/goku_lite_and_ehoney/)、[writeBlocks/linux_psiphon_tunnel_core](../corpus/writeblocks/xxhash_shared_6150b311/arm64/psiphon_tunnel_core/)
- **测试**：第二版：920B 上原样跑上游测试通过，换成移植的 Sum64 和 writeBlocks 后也通过。第一版：返回切片的 writeBlocks 接到 psiphon-tunnel-core 自带的 xxhash 第一版上，那份代码没有带测试，只做了对照测试。两版都用 4 万个输入（长 0 到 1 MB，分段写入）对照，Sum64、Digest 和保存的状态与纯 Go 版一致。改错检查通过。
- **随机输入**：上游没有 fuzz 目标。自写的 fuzz 与 zeebo/xxh3 是同一个，跑 40 秒、536800 次，没有差异。
- **接入时注意**：移植对应的是 goku_lite、Ehoney、psiphon-tunnel-core 收录的 xxhash 副本。第二版上游在 arm64 上已有汇编，用移植版的两个 .s 换掉 xxhash_arm64.s 即可。第一版在 arm64 上是纯 Go，要把 xxhash_amd64.go 的构建条件加上 arm64，xxhash_other.go 排除 arm64。parquet-go 自带的 Sum64 见 parquet-go 一节。

| 基准 | 纯 Go ns | 上游 arm64 ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|---:|
| xxhash Sum64 16B | 10.2 |  | 8.92 | 1.14× |
| xxhash Sum64 100B | 22.07 |  | 19.49 | 1.13× |
| xxhash Sum64 1KiB | 102.3 | 85.73 | 62.77 | 1.63× |
| xxhash Sum64 8KiB | 720.3 | 609 | 372.3 | 1.93× |
| xxhash Sum64 64KiB | 5673 | 4821 | 2877 | 1.97× |
| xxhash Sum64 1MiB | 90446 | 76755 | 45403 | 1.99× |
| xxhash v1 Write 64KiB | 5677 |  | 2884 | 1.97× |
| xxhash Digest.Write 64KiB | 5674 |  | 2875 | 1.97× |

## chai2010/advanced-go-programming-book

- **包**：examples/ch3.x 的 9 个例子、examples/ch3.6/closure-02、examples/ch3.8/ch3.8-4、errata
- **接入的函数**：[AsmSumIntSliceV2](../corpus/asmsumintslicev2/advanced_go_programming_book_slice/arm64/)、[Sum2](../corpus/sum2/advanced_go_programming_book_instr/arm64/)、[AsmAdd](../corpus/asmadd/advanced_go_programming_book_add/arm64/)、[asmFunTwiceClosureAddr](../corpus/asmfuntwiceclosureaddr/advanced_go_programming_book_main/arm64/)、[AsmMax](../corpus/asmmax/advanced_go_programming_book_min/arm64/)、[AsmIf](../corpus/asmif/advanced_go_programming_book_ifelse/arm64/)、[AsmLoopAdd](../corpus/asmloopadd/advanced_go_programming_book_loop/arm64/)、[AsmSumIntSlice](../corpus/asmsumintslice/advanced_go_programming_book_slice/arm64/)、[ptrToFunc](../corpus/ptrtofunc/advanced_go_programming_book_main/arm64/)、[BSF32](../corpus/bsf32/advanced_go_programming_book_instr/arm64/)、[AsmSumInt16Slice](../corpus/asmsumint16slice/advanced_go_programming_book_slice/arm64/)、[GetPkgValue](../corpus/getpkgvalue/advanced_go_programming_book_globalvar/arm64/)、[AsmMin](../corpus/asmmin/advanced_go_programming_book_min/arm64/)、[AsmAddSlice__todo](../corpus/asmaddslice__todo/advanced_go_programming_book_add/arm64/)、[Add2](../corpus/add2/advanced_go_programming_book_instr/arm64/)、[asmFunTwiceClosureBody](../corpus/asmfuntwiceclosurebody/advanced_go_programming_book_main/arm64/)、[BSF](../corpus/bsf/advanced_go_programming_book_instr/arm64/)、[LoopAdd](../corpus/loopadd/advanced_go_programming_book_main/arm64/)、[CopySlice_AVX2](../corpus/copyslice_avx2/advanced_go_programming_book_asmpkg/arm64/)、[Sum/linux_advanced_go_programming_book_sum](../corpus/sum/shared/arm64/advanced_go_programming_book_sum/)、[getg/linux_advanced_go_programming_book_main](../corpus/getg/shared_386109b1/arm64/advanced_go_programming_book_main/)
- **CPU 特性**：sve：AsmSumIntSliceV2、Sum2、AsmSumIntSlice、AsmSumInt16Slice
- **测试**：书中例子自带的测试和 main 函数都通过。另做了随机输入的对照；1000 个闭包反复调用 4 轮，中间穿插垃圾回收，结果正确；100 个协程取到的 goid 与各自栈信息里的编号一致。
- **接入时注意**：ch3.8-4 的 goid 偏移 152 在 Go 1.26 的 arm64 上仍然正确。asmFunTwiceClosureBody 只能通过 func 值调用，结果只放在 R0；原版还会往栈上多写一份，覆盖调用者的局部变量（见 [port-defects.md](port-defects.md)）。这些例子多数只有几条指令，单独使用直接写 Go 更快，各函数的速度见 [results.csv](../results.csv)。

走不到的：

- [AsmAddSlice__todo](../corpus/asmaddslice__todo/advanced_go_programming_book_add/arm64/)：书里没有写完，也没有调用
- [BSF](../corpus/bsf/advanced_go_programming_book_instr/arm64/)、[BSF32](../corpus/bsf32/advanced_go_programming_book_instr/arm64/)、[Add2](../corpus/add2/advanced_go_programming_book_instr/arm64/)、[AsmSumInt16Slice](../corpus/asmsumint16slice/advanced_go_programming_book_slice/arm64/)：书里没有调用，由另写的测试直接调用

## cloudflare/cfssl

### vendor/filippo.io/edwards25519、vendor/golang.org/x/crypto/curve25519/internal/field

- **接入的函数**：[feMul/linux_cloudflare_go_and_cfssl](../crypto/corpus/femul/field_shared/arm64/cloudflare_go_and_cfssl/)、[feSquare/linux_cloudflare_go_and_cfssl](../crypto/corpus/fesquare/field_shared/arm64/cloudflare_go_and_cfssl/)
- **测试**：用 vendor 里同一版本的完整包测试（filippo.io/edwards25519 v1.1.0、x/crypto v0.21.0 的 curve25519），在 920B 上全部通过。对照测试 25 万次：域运算用未约减的和、差作输入，对照 math/big；标量乘、公钥推导和非规范点编码对照标准库，移植版与 x86 原版结果相同。改错检查通过。
- **接入时注意**：接法：fe_amd64_noasm.go 排除 arm64，声明文件照抄 fe_amd64.go。从 Go 1.20 起，x/crypto 的 curve25519 直接调用标准库，它的 internal/field 只有包内测试会执行；经公开接口走到这两个函数的是 edwards25519。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| BenchmarkScalarBaseMult | 20919 | 15943 | 1.31× |
| BenchmarkScalarMult | 70661 | 51212 | 1.38× |
| BenchmarkVarTimeDoubleScalarBaseMult | 68690 | 48443 | 1.42× |

### scan/crypto/md5、scan/crypto/sha1、scan/crypto/sha256、scan/crypto/sha512

- **接入的函数**：[block/linux_biscuit_and_golang_runtime_reading_md5](../crypto/corpus/block/shared/arm64/biscuit_and_golang_runtime_reading_md5/)、[block/linux_cfssl_sha1](../crypto/corpus/block/shared/arm64/cfssl_sha1/)、[block/linux_cfssl_sha256](../crypto/corpus/block/shared/arm64/cfssl_sha256/)、[block/linux_cfssl_sha512](../crypto/corpus/block/shared/arm64/cfssl_sha512/)
- **CPU 特性**：sha1：block/linux_cfssl_sha1；sha2：block/linux_cfssl_sha256；sha512：block/linux_cfssl_sha512
- **测试**：四个包自带的测试在 920B 上通过。对照测试一致，与 x86 原汇编也一致。改错检查通过。导入它们的 scan/crypto/tls 没有跑。
- **接入时注意**：这几个包是旧版 Go 标准库的副本。接法：*block_decl.go 的构建条件加上 arm64，通用版的文件排除 arm64。sha1、sha256、sha512 在缺少对应加密指令的机器上要走通用版。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| sha1 8KB | 25190 | 4731 | 5.32× |
| sha256 8KB | 42640 | 4904 | 8.69× |
| sha512 8KB | 29910 | 8325 | 3.59× |

## cloudflare/circl

- **包**：dh/csidh、dh/sidh/internal/p434、dh/x25519、dh/x448、ecc/fourq、math/fp25519、math/fp448、pke/kyber/internal/common、sign/internal/dilithium、simd/keccakf1600
- **接入的函数**：[f1600x4AVX2/linux_circl_and_2_more](../crypto/corpus/f1600x4avx2/circl_and_2_more/arm64/)、[addAmd64/linux_circl_and_3_more_fp25519](../crypto/corpus/addamd64/shared/arm64/circl_and_3_more_fp25519/)、[addsubAmd64/linux_circl_and_3_more_fp25519](../crypto/corpus/addsubamd64/shared/arm64/circl_and_3_more_fp25519/)、[cmovAmd64/linux_circl_and_3_more_fp25519](../crypto/corpus/cmovamd64/shared/arm64/circl_and_3_more_fp25519/)、[cswapAmd64/linux_circl_and_3_more_fp25519](../crypto/corpus/cswapamd64/shared/arm64/circl_and_3_more_fp25519/)、[mulAmd64/linux_circl_and_3_more_fp25519](../crypto/corpus/mulamd64/shared/arm64/circl_and_3_more_fp25519/)、[sqrAmd64/linux_circl_and_3_more_fp25519](../crypto/corpus/sqramd64/shared/arm64/circl_and_3_more_fp25519/)、[subAmd64/linux_circl_and_3_more_fp25519](../crypto/corpus/subamd64/shared/arm64/circl_and_3_more_fp25519/)、[modpAmd64/linux_circl_and_3_more](../crypto/corpus/modpamd64/circl_and_3_more/arm64/)、[addAmd64/linux_circl_and_3_more_fp448](../crypto/corpus/addamd64/shared/arm64/circl_and_3_more_fp448/)、[addsubAmd64/linux_circl_and_3_more_fp448](../crypto/corpus/addsubamd64/shared/arm64/circl_and_3_more_fp448/)、[cmovAmd64/linux_circl_and_3_more_fp448](../crypto/corpus/cmovamd64/shared/arm64/circl_and_3_more_fp448/)、[cswapAmd64/linux_circl_and_3_more_fp448](../crypto/corpus/cswapamd64/shared/arm64/circl_and_3_more_fp448/)、[mulAmd64/linux_circl_and_3_more_fp448](../crypto/corpus/mulamd64/shared/arm64/circl_and_3_more_fp448/)、[sqrAmd64/linux_circl_and_3_more_fp448](../crypto/corpus/sqramd64/shared/arm64/circl_and_3_more_fp448/)、[subAmd64/linux_circl_and_3_more_fp448](../crypto/corpus/subamd64/shared/arm64/circl_and_3_more_fp448/)、[diffAddAmd64/linux_circl_and_3_more_x25519](../crypto/corpus/diffaddamd64/shared/arm64/circl_and_3_more_x25519/)、[doubleAmd64/linux_circl_and_3_more_x25519](../crypto/corpus/doubleamd64/shared/arm64/circl_and_3_more_x25519/)、[ladderStepAmd64/linux_circl_and_3_more_x25519](../crypto/corpus/ladderstepamd64/shared/arm64/circl_and_3_more_x25519/)、[mulA24Amd64/linux_circl_and_3_more_x25519](../crypto/corpus/mula24amd64/shared/arm64/circl_and_3_more_x25519/)、[diffAddAmd64/linux_circl_and_3_more_x448](../crypto/corpus/diffaddamd64/shared/arm64/circl_and_3_more_x448/)、[doubleAmd64/linux_circl_and_3_more_x448](../crypto/corpus/doubleamd64/shared/arm64/circl_and_3_more_x448/)、[ladderStepAmd64/linux_circl_and_3_more_x448](../crypto/corpus/ladderstepamd64/shared/arm64/circl_and_3_more_x448/)、[mulA24Amd64/linux_circl_and_3_more_x448](../crypto/corpus/mula24amd64/shared/arm64/circl_and_3_more_x448/)、[fpAdd](../crypto/corpus/fpadd/fourq_shared/arm64/)、[fpHlf](../crypto/corpus/fphlf/fourq_shared/arm64/)、[fpMod](../crypto/corpus/fpmod/fourq_shared/arm64/)、[fpMul](../crypto/corpus/fpmul/fourq_shared/arm64/)、[fpSqr](../crypto/corpus/fpsqr/fourq_shared/arm64/)、[fpSub](../crypto/corpus/fpsub/fourq_shared/arm64/)、[fqAdd/linux_circl](../crypto/corpus/fqadd/circl/arm64/)、[fqCmov/linux_circl](../crypto/corpus/fqcmov/circl/arm64/)、[fqSub/linux_circl](../crypto/corpus/fqsub/circl/arm64/)、[fqMul/linux_circl](../crypto/corpus/fqmul/fourq_shared/arm64/circl/)、[fqSqr/linux_circl](../crypto/corpus/fqsqr/fourq_shared/arm64/circl/)、[cswap512Amd64/linux_circl](../crypto/corpus/cswap512amd64/circl/arm64/)、[mul512Amd64/linux_circl](../crypto/corpus/mul512amd64/circl/arm64/)、[mulBmiAsm/linux_circl](../crypto/corpus/mulbmiasm/circl/arm64/)、[addP434/linux_circl](../crypto/corpus/addp434/circl/arm64/)、[adlP434/linux_circl](../crypto/corpus/adlp434/circl/arm64/)、[cmovP434/linux_circl](../crypto/corpus/cmovp434/circl/arm64/)、[cswapP434/linux_circl](../crypto/corpus/cswapp434/circl/arm64/)、[modP434/linux_circl](../crypto/corpus/modp434/circl/arm64/)、[mulP434/linux_circl](../crypto/corpus/mulp434/circl/arm64/)、[rdcP434/linux_circl](../crypto/corpus/rdcp434/circl/arm64/)、[subP434/linux_circl](../crypto/corpus/subp434/circl/arm64/)、[sulP434/linux_circl](../crypto/corpus/sulp434/circl/arm64/)、[addAVX2/linux_circl_and_buildah_dilithium](../crypto/corpus/addavx2/shared/arm64/circl_and_buildah_dilithium/)、[exceedsAVX2/linux_circl_and_buildah_dilithium](../crypto/corpus/exceedsavx2/circl_and_buildah_dilithium/arm64/)、[invNttAVX2/linux_circl_and_buildah_dilithium](../crypto/corpus/invnttavx2/shared/arm64/circl_and_buildah_dilithium/)、[le2qModQAVX2/linux_circl_and_buildah_dilithium](../crypto/corpus/le2qmodqavx2/circl_and_buildah_dilithium/arm64/)、[mulBy2toDAVX2/linux_circl_and_buildah_dilithium](../crypto/corpus/mulby2todavx2/circl_and_buildah_dilithium/arm64/)、[mulHatAVX2/linux_circl_and_buildah_dilithium](../crypto/corpus/mulhatavx2/shared/arm64/circl_and_buildah_dilithium/)、[nttAVX2/linux_circl_and_buildah_dilithium](../crypto/corpus/nttavx2/shared/arm64/circl_and_buildah_dilithium/)、[packLe16AVX2/linux_circl_and_buildah_dilithium](../crypto/corpus/packle16avx2/circl_and_buildah_dilithium/arm64/)、[reduceLe2QAVX2/linux_circl_and_buildah_dilithium](../crypto/corpus/reducele2qavx2/circl_and_buildah_dilithium/arm64/)、[subAVX2/linux_circl_and_buildah_dilithium](../crypto/corpus/subavx2/shared/arm64/circl_and_buildah_dilithium/)、[addAVX2/linux_circl_and_2_more_common](../crypto/corpus/addavx2/shared/arm64/circl_and_2_more_common/)、[invNttAVX2/linux_circl_and_2_more_common](../crypto/corpus/invnttavx2/shared/arm64/circl_and_2_more_common/)、[mulHatAVX2/linux_circl_and_2_more_common](../crypto/corpus/mulhatavx2/shared/arm64/circl_and_2_more_common/)、[nttAVX2/linux_circl_and_2_more_common](../crypto/corpus/nttavx2/shared/arm64/circl_and_2_more_common/)、[subAVX2/linux_circl_and_2_more_common](../crypto/corpus/subavx2/shared/arm64/circl_and_2_more_common/)、[barrettReduceAVX2/linux_circl_and_2_more](../crypto/corpus/barrettreduceavx2/circl_and_2_more/arm64/)、[detangleAVX2/linux_circl_and_2_more](../crypto/corpus/detangleavx2/circl_and_2_more/arm64/)、[normalizeAVX2/linux_circl_and_2_more](../crypto/corpus/normalizeavx2/circl_and_2_more/arm64/)、[tangleAVX2/linux_circl_and_2_more](../crypto/corpus/tangleavx2/circl_and_2_more/arm64/)
- **CPU 特性**：sve：diffAddAmd64/linux_circl_and_3_more_x448、doubleAmd64/linux_circl_and_3_more_x448、ladderStepAmd64/linux_circl_and_3_more_x448；asimdrdm：invNttAVX2/linux_circl_and_buildah_dilithium、mulHatAVX2/linux_circl_and_buildah_dilithium、nttAVX2/linux_circl_and_buildah_dilithium；sha3：f1600x4AVX2/linux_circl_and_2_more
- **测试**：./... 的 74 个测试包在 920B 上全部通过，与未改动的上游相同。其中有 ML-KEM、ML-DSA、SLH-DSA 的 ACVP 向量，Kyber、Dilithium、SIKE 的已知答案测试，以及 ML-KEM、ML-DSA、Ed25519、Ed448、X25519 的 Wycheproof 向量。X25519 和 X448 另加 -long 跑完了 RFC 7748 的长迭代测试；SLH-DSA 的 -long 用例超过 9 分钟限时，没有跑完，它不调用任何移植函数。对照测试一致，与 x86 原汇编也一致；另在 920B 上比较了移植版与纯 Go 的 215 万个用例，全部一致。输入含未约减的域元素、低阶点、损坏的公钥、密文和签名。
- **接入时注意**：接法：把 .s 里的函数改成上游的名字，*_amd64.go 的分派代码改成 arm64 构建，*_noasm.go 排除 arm64。Dilithium 和 Kyber 要删掉上游自带的 arm64.go、arm64.s，整包换成 amd64 的分派代码：Kyber 的 NTT、点乘、逆变换使用交错的系数顺序，必须成套使用，不能与上游 NEON 版混用。四路 Keccak 的 IsEnabledX4 要改为检查 cpu.ARM64.HasSHA3；X448 的三个阶梯函数在没有 SVE 时改用同目录的 Scalar 版。p503、p751 上游已有 arm64 汇编，不用替换。KangarooTwelve 的输入只有一个完整叶子块时（约 10 KB），启用四路反而慢约 20%；100 KB 时快 1.5 倍。

走不到的：

- [mulA24Amd64/linux_circl_and_3_more_x25519](../crypto/corpus/mula24amd64/shared/arm64/circl_and_3_more_x25519/)、[mulA24Amd64/linux_circl_and_3_more_x448](../crypto/corpus/mula24amd64/shared/arm64/circl_and_3_more_x448/)：上游只在包内测试里调用 mulA24，阶梯函数自带这一步乘法；包内单元测试执行过
- [cmovP434/linux_circl](../crypto/corpus/cmovp434/circl/arm64/)：公开接口的密钥交换和 SIKE 都不走条件移动，只有 fp2.go 里的辅助函数引用它；包内单元测试执行过

| 基准 | 纯 Go ns | 上游 arm64 ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|---:|
| kem/schemes BenchmarkGenerateKeyPair/ML-KEM-768 | 55389 | 53177 | 29570 | 1.87× |
| kem/schemes BenchmarkEncapsulate/ML-KEM-768 | 34898 | 31899 | 10454 | 3.34× |
| kem/schemes BenchmarkDecapsulate/ML-KEM-768 | 50827 | 47008 | 16426 | 3.09× |
| sign/schemes BenchmarkGenerateKeyPair/ML-DSA-65 | 207582 | 217426 | 105789 | 1.96× |
| sign/schemes BenchmarkSign/Ed448 | 111719 | 111869 | 87532 | 1.28× |
| sign/schemes BenchmarkSign/Ed448-Dilithium3 | 242943 | 242526 | 158089 | 1.54× |
| sign/schemes BenchmarkVerify/ML-DSA-65 | 72545 | 77647 | 20151 | 3.60× |
| dh/x25519 BenchmarkX25519/KeyGen | 29129 | 29052 | 20622 | 1.41× |
| dh/x25519 BenchmarkX25519/Shared | 48122 | 48168 | 29511 | 1.63× |
| dh/x448 BenchmarkX448/KeyGen | 123876 | 124086 | 73949 | 1.68× |
| dh/x448 BenchmarkX448/Shared | 213819 | 213928 | 95737 | 2.23× |
| dh/curve4q BenchmarkDH/keygen | 57811 | 58179 | 19061 | 3.03× |
| dh/curve4q BenchmarkDH/shared | 125182 | 125390 | 42617 | 2.94× |
| dh/csidh BenchmarkValidateGenerated | 117160015 | 111727406 | 41336034 | 2.83× |
| dh/csidh BenchmarkDerive | 111946110 | 107725128 | 44589176 | 2.51× |
| dh/sidh BenchmarkKeygen/P-434 | 5683156 | 5702481 | 2257784 | 2.52× |
| dh/sidh BenchmarkEncaps/P-434 | 9189175 | 9234028 | 3653107 | 2.52× |
| dh/sidh BenchmarkDecaps/P-434 | 11089592 | 11105714 | 4299194 | 2.58× |
| ecc/goldilocks BenchmarkCurve/ScalarMult | 208355 | 208657 | 154897 | 1.35× |
| ecc/fourq BenchmarkCurve/ScalarMult | 120405 | 120766 | 39995 | 3.01× |
| xof/k12 BenchmarkK12_100B | 300.2 | 299.8 | 300 | 1.00× |
| xof/k12 BenchmarkK12_10K | 13377 | 13257 | 16012 | 0.84× |
| xof/k12 BenchmarkK12_100K | 131236 | 130901 | 84692 | 1.55× |
| simd/keccakf1600 BenchmarkF1600x4/Regular/SIMD | 1656 | 1658 | 581.4 | 2.85× |
| simd/keccakf1600 BenchmarkF1600x4/Turbo/SIMD | 893.7 | 894.3 | 309.1 | 2.89× |

## cloudflare/go

### crypto/internal/edwards25519/field

- **接入的函数**：[feMul/linux_cloudflare_go_and_cfssl](../crypto/corpus/femul/field_shared/arm64/cloudflare_go_and_cfssl/)、[feSquare/linux_cloudflare_go_and_cfssl](../crypto/corpus/fesquare/field_shared/arm64/cloudflare_go_and_cfssl/)
- **测试**：语料没有收录完整的 edwards25519 包，用公开的 filippo.io/edwards25519 v1.1.0 测试，它的汇编与本项目相同。与 cloudflare/cfssl 一节是同一次运行，结果见那一节，全部通过。
- **接入时注意**：接法：fe_amd64_noasm.go 排除 arm64，声明文件照抄 fe_amd64.go。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| BenchmarkScalarBaseMult | 20919 | 15943 | 1.31× |
| BenchmarkScalarMult | 70661 | 51212 | 1.38× |
| BenchmarkVarTimeDoubleScalarBaseMult | 68690 | 48443 | 1.42× |

### crypto/sha256、cmd/internal/notsha256、vendor/golang.org/x/crypto/blake2b、vendor/golang.org/x/crypto/blake2s、vendor/golang.org/x/crypto/sha3

- **接入的函数**：[block/linux_cloudflare_go_sha256](../crypto/corpus/block/shared/arm64/cloudflare_go_sha256/)、[block/linux_cloudflare_go_notsha256](../crypto/corpus/block/shared/arm64/cloudflare_go_notsha256/)、[hashBlocksSSE4/linux_cloudflare_go](../crypto/corpus/hashblockssse4/blake2b_shared/arm64/cloudflare_go/)、[hashBlocks/linux_cloudflare_go](../crypto/corpus/hashblocks/blake2s_shared/arm64/cloudflare_go/)、[keccakF1600/linux_bytom_and_3_more_sha3](../crypto/corpus/keccakf1600/bytom_and_3_more_sha3/arm64/)
- **CPU 特性**：sha2：block/linux_cloudflare_go_sha256、block/linux_cloudflare_go_notsha256
- **测试**：从 Go 工具链里取出这几个包单独编译，自带的测试在 920B 上通过。整个 cloudflare 工具链没有重新编译。对照测试一致，与 x86 原汇编也一致，只有 BLAKE2b 在计数器低 64 位到达 2^63 之后与 x86 原汇编不同。改错检查通过。
- **接入时注意**：两个 sha256 要先判断 cpu.ARM64.HasSHA2，没有时走 blockGeneric。计数器到达 2^63 后，amd64 原版的 BLAKE2b 会算错进位，移植版与纯 Go 相同；真实消息到不了这个长度（见 [port-defects.md](port-defects.md)）。x/crypto v0.16 的 cSHAKE 在 bytepad 恰好对齐时多填一块，这是上游 Go 代码的问题，与汇编无关，新版标准库是对的。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| crypto/sha256 8KB | 42580 | 4883 | 8.72× |
| notsha256 8KB | 42630 | 4897 | 8.71× |
| x/crypto blake2b.Sum256 8KB | 12220 | 7737 | 1.58× |

## Consensys-inc-archive/quorum

- **包**：crypto/bls12381、core/vm
- **接入的函数**：[add/linux_quorum_and_go_wallet_sdk_bls12381](../crypto/corpus/add/shared/arm64/quorum_and_go_wallet_sdk_bls12381/)、[addAssign/linux_quorum_and_go_wallet_sdk_bls12381](../crypto/corpus/addassign/shared/arm64/quorum_and_go_wallet_sdk_bls12381/)、[double/linux_quorum_and_go_wallet_sdk_bls12381](../crypto/corpus/double/shared/arm64/quorum_and_go_wallet_sdk_bls12381/)、[doubleAssign/linux_quorum_and_go_wallet_sdk_bls12381](../crypto/corpus/doubleassign/shared/arm64/quorum_and_go_wallet_sdk_bls12381/)、[sub/linux_quorum_and_go_wallet_sdk_bls12381](../crypto/corpus/sub/shared/arm64/quorum_and_go_wallet_sdk_bls12381/)、[subAssign/linux_quorum_and_go_wallet_sdk_bls12381](../crypto/corpus/subassign/shared/arm64/quorum_and_go_wallet_sdk_bls12381/)、[neg/linux_quorum_and_go_wallet_sdk_bls12381](../crypto/corpus/fn_neg/shared/arm64/quorum_and_go_wallet_sdk_bls12381/)、[laddAssign/linux_quorum_and_go_wallet_sdk_bls12381](../crypto/corpus/laddassign/quorum_and_go_wallet_sdk_bls12381/arm64/)、[lsubAssign/linux_quorum_and_go_wallet_sdk_bls12381](../crypto/corpus/lsubassign/quorum_and_go_wallet_sdk_bls12381/arm64/)、[mul/linux_quorum_and_go_wallet_sdk_bls12381](../crypto/corpus/mul/shared/arm64/quorum_and_go_wallet_sdk_bls12381/)、[ladd](../crypto/corpus/ladd/bls12381_shared/arm64/)、[ldouble](../crypto/corpus/ldouble/bls12381_shared/arm64/)
- **测试**：crypto/bls12381 的全部测试和 core/vm 的预编译合约测试（EIP-2537 向量，含应报错的输入）在 920B 上通过。对照测试 48 万次以上，域运算对照 math/big，点运算和配对含损坏的点，移植版、纯 Go（generic）和 x86 上的 ADX 原版结果相同。改错检查通过。
- **接入时注意**：接法：arithmetic_decl.go 的内容复制到 arm64 文件，arithmetic_fallback.go 排除 arm64；带 generic 标签时仍用纯 Go。mul 读取包内的 Go 变量 modulus 和 inp，接入的包必须有这两个变量。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| core/vm BenchmarkPrecompiledBLS12381Pairing/matter_pairing_0 | 2494926 | 1512052 | 1.65× |
| core/vm BenchmarkPrecompiledBLS12381G1MultiExp/matter_g1_multiexp_0 | 2142615 | 1461265 | 1.47× |

## Consensys-Incorporated/gnark-crypto

- **包**：field/mamabear、field/babybear、field/koalabear、field/koalabear/extensions
- **接入的函数**：[sumVec](../crypto/corpus/sumvec/gnark_crypto_mamabear/arm64/)、[sumVec16_AVX512/linux_gnark_crypto_babybear](../crypto/corpus/sumvec16_avx512/gnark_crypto_babybear/arm64/)、[sumVec24_AVX512/linux_gnark_crypto_babybear](../crypto/corpus/sumvec24_avx512/gnark_crypto_babybear/arm64/)、[vectorSum_avx512](../crypto/corpus/vectorsum_avx512/gnark_crypto_extensions/arm64/)、[vectorSum_E6_avx512](../crypto/corpus/vectorsum_e6_avx512/gnark_crypto_extensions/arm64/)
- **测试**：用 -short 跑 mamabear、babybear、koalabear 三个目录下的全部 23 个包，通过情况与未改动的上游相同。对照测试 6 万次向量求和，元素含 0 和 p-1，长度含 0 和非整倍数，移植版与 x86 上的 AVX-512 原版结果相同。改错检查通过。
- **接入时注意**：接法：mamabear 的 Sum 按 amd64 的分块方式调用 sumVec；babybear、koalabear 的 Sum 在长度为 16、24 时改调两个定长函数，其余长度仍走上游自带的 NEON 代码；扩域的求和条件加上 arm64。mamabear 在长度 16 时比纯 Go 慢（42.9 对 30.2 ns），短向量宜走纯 Go。上游 go.mod 要求 Go 1.27.4，测试时改为 1.26。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| field/mamabear Vector.Sum/1024（自写） | 3166 | 107.4 | 29.48× |
| field/koalabear/extensions VectorE4 求和（自写） | 3478 | 226.6 | 15.35× |
| field/koalabear/extensions VectorE6 求和（自写） | 4720 | 384 | 12.29× |

## decred/dcrd

### dcrec/secp256k1、dcrec/secp256k1/ecdsa、dcrec/secp256k1/schnorr、dcrec/secp256k1/field4x64

- **接入的函数**：[mulReduceADX](../crypto/corpus/mulreduceadx/dcrd_field4x64/arm64/)、[squareReduceADX](../crypto/corpus/squarereduceadx/dcrd_field4x64/arm64/)
- **测试**：dcrec/secp256k1 模块的全部测试在 920B 上通过，含 ecdsa 的 Wycheproof 向量和 schnorr。对照测试：域运算 90 万组，对照 math/big；公开接口 10.8 万次（签名、验签、恢复公钥、损坏的签名和公钥、ECDH、schnorr），移植版与 x86 上的 ADX 原版结果相同。改错检查通过。
- **接入时注意**：接法：element_noasm.go 排除 arm64，新增一个声明文件，把乘法和平方直接指向移植函数，不用检查 CPU 特性。go.mod 的 Go 版本改为 1.21。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| BenchmarkScalarMultNonConst | 52313 | 42963 | 1.22× |
| BenchmarkSigVerify | 65960 | 53999 | 1.22× |
| BenchmarkSign | 27337 | 18172 | 1.50× |

### crypto/blake256/internal/compress

- **接入的函数**：[blocks/linux_dcrd_compress](../crypto/corpus/blocks/shared/arm64/dcrd_compress/)
- **测试**：crypto/blake256 自带的测试在 920B 上通过；把主模块的 vendor 副本换上移植版，internal/... 的全部测试（blockchain、mempool、mining、rpcserver 等）也通过。对照测试一致，与 x86 原汇编也一致。改错检查通过。
- **接入时注意**：上游按 SSE2、SSE4.1、AVX 选三个函数，arm64 上接一个 blocks 即可，构建条件加上 arm64，blocks_noasm.go 排除 arm64。blake256 是独立模块，主模块要用 replace 才会用到改过的版本。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| blake256.Sum256 180B | 699.1 | 501 | 1.40× |
| blake256.Sum256 8KB | 27760 | 18580 | 1.49× |

## dgraph-io/ristretto

- **包**：z、z/simd
- **接入的函数**：[Search](../corpus/search/ristretto_simd/arm64/)
- **CPU 特性**：sve：全部函数
- **测试**：未改动的源码和接入后的源码在 arm64 上都通过 ristretto、sim、z、z/simd 的全部测试。对照测试：150 棵随机 B+ 树（顺序、随机、重复和大于 2^63 的键，中间调用 DeleteBelow），Get 和统计信息与纯 Go 的树及 map 一致。改错检查通过。
- **随机输入**：FuzzPortTree（419 次，每次两棵最多两万次写入的树）和 FuzzPortSearch（92864 次，与 simd.Naive 对照）各跑 35 秒，没有失败。
- **接入时注意**：在 z/simd 中给 search.go 加上 !arm64，再放入汇编和声明即可，调用点只有 z/btree.go 的 node.search。公开接口上基本没有提速（不到 5%，在测量误差内）：时间主要花在内存访问和树的层间跳转上。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| TreeGet | 193.7 | 186.3 | 1.04× |
| TreeSetExisting | 226.2 | 221 | 1.02× |
| TreeBuild20000 | 3955181 | 3936969 | 1.00× |

## diamondburned/gotk4

- **包**：pkg/cairo/swizzle
- **接入的函数**：[bgra4](../corpus/bgra4/swizzle_shared/arm64/)、[bgra16](../corpus/bgra16/swizzle_shared/arm64/)
- **测试**：只编译了 swizzle 包，包的其余部分需要 GTK。上游测试在接 bgra16 和只接 bgra4 两种情况下都通过，5000 轮随机输入的结果摘要与 x86 原汇编相同。
- **接入时注意**：golang/exp、oakmound/oak 的同名包代码相同，没有逐个试。bgra4 与 bgra16 速度相同，只接 bgra4 也够。

走不到的：

- [bgra4](../corpus/bgra4/swizzle_shared/arm64/)：BGRA 先用 bgra16，剩余的用纯 Go；把 useBGRA16 设为假才走到，测试这样测过

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| swizzle.BGRA 4096 字节 | 678.6 | 65.7 | 10.33× |

## EddieIvan01/iox

- **包**：crypto/chacha20/internal/hardware
- **接入的函数**：[blocks/linux_iox_hardware](../crypto/corpus/blocks/shared/arm64/iox_hardware/)、[hChaCha](../crypto/corpus/hchacha/iox_hardware/arm64/)
- **测试**：上游没有任何测试。整个项目接上后在 920B 上能编译，没有运行它的程序。对照测试一致，与 x86 原汇编也一致，输入含 12、24 字节 nonce 和 HChaCha。改错检查通过。
- **接入时注意**：两个函数接在 implAVX2、implSSSE3 的位置，arm64 版 hardware 包注册一个实现即可。go.mod 写的是 go 1.13，离线用 vendor 编译时要加 -mod=vendor。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| chacha20 XORKeyStream 1500B | 2880 | 941.3 | 3.06× |
| chacha20 XORKeyStream 64KB | 122600 | 31060 | 3.95× |
| chacha20 HChaCha | 112.7 | 94.01 | 1.20× |

## emmansun/gmsm

- **包**：internal/keccakx4、internal/sm3、mldsa、mlkem
- **接入的函数**：[copyOut4AVX2](../crypto/corpus/copyout4avx2/gmsm_keccakx4/arm64/)、[permute4AVX2](../crypto/corpus/permute4avx2/gmsm_keccakx4/arm64/)、[xorIn4AVX2](../crypto/corpus/xorin4avx2/gmsm_keccakx4/arm64/)、[internalInverseNTTAVX2/linux_gmsm_mlkem](../crypto/corpus/internalinversenttavx2/gmsm/arm64/gmsm_mlkem/)、[internalNTTAVX2/linux_gmsm_mlkem](../crypto/corpus/internalnttavx2/gmsm/arm64/gmsm_mlkem/)、[polyAddAssignAVX2/linux_gmsm_mlkem](../crypto/corpus/polyaddassignavx2/gmsm/arm64/gmsm_mlkem/)、[polySubAssignAVX2/linux_gmsm_mlkem](../crypto/corpus/polysubassignavx2/gmsm/arm64/gmsm_mlkem/)、[internalNTTMulAVX2](../crypto/corpus/internalnttmulavx2/gmsm_mlkem/arm64/)、[internalNTTMulAccAVX2](../crypto/corpus/internalnttmulaccavx2/gmsm_mlkem/arm64/)、[internalNTTMulAccKeyGenAVX2](../crypto/corpus/internalnttmulacckeygenavx2/gmsm_mlkem/arm64/)、[decodeAndDecompressU10AVX2](../crypto/corpus/decodeanddecompressu10avx2/gmsm_mlkem/arm64/)、[decodeAndDecompressU11AVX2](../crypto/corpus/decodeanddecompressu11avx2/gmsm_mlkem/arm64/)、[ringCompressAndEncode1AVX2](../crypto/corpus/ringcompressandencode1avx2/gmsm_mlkem/arm64/)、[ringCompressAndEncode4AVX2](../crypto/corpus/ringcompressandencode4avx2/gmsm_mlkem/arm64/)、[ringCompressAndEncode5AVX2](../crypto/corpus/ringcompressandencode5avx2/gmsm_mlkem/arm64/)、[ringCompressAndEncode10AVX2](../crypto/corpus/ringcompressandencode10avx2/gmsm_mlkem/arm64/)、[ringCompressAndEncode11AVX2](../crypto/corpus/ringcompressandencode11avx2/gmsm_mlkem/arm64/)、[ringDecodeAndDecompress4AVX2](../crypto/corpus/ringdecodeanddecompress4avx2/gmsm_mlkem/arm64/)、[ringDecodeAndDecompress5AVX2](../crypto/corpus/ringdecodeanddecompress5avx2/gmsm_mlkem/arm64/)、[samplePolyCBD2AVX2](../crypto/corpus/samplepolycbd2avx2/gmsm_mlkem/arm64/)、[samplePolyCBD3AVX2](../crypto/corpus/samplepolycbd3avx2/gmsm_mlkem/arm64/)、[internalInverseNTTAVX2/linux_gmsm_mldsa](../crypto/corpus/internalinversenttavx2/gmsm/arm64/gmsm_mldsa/)、[internalNTTAVX2/linux_gmsm_mldsa](../crypto/corpus/internalnttavx2/gmsm/arm64/gmsm_mldsa/)、[polyAddAssignAVX2/linux_gmsm_mldsa](../crypto/corpus/polyaddassignavx2/gmsm/arm64/gmsm_mldsa/)、[polySubAssignAVX2/linux_gmsm_mldsa](../crypto/corpus/polysubassignavx2/gmsm/arm64/gmsm_mldsa/)、[bitPackSignedTwoPower17AVX2](../crypto/corpus/bitpacksignedtwopower17avx2/gmsm_mldsa/arm64/)、[bitPackSignedTwoPower19AVX2](../crypto/corpus/bitpacksignedtwopower19avx2/gmsm_mldsa/arm64/)、[bitUnpackSignedTwoPower17AVX2](../crypto/corpus/bitunpacksignedtwopower17avx2/gmsm_mldsa/arm64/)、[bitUnpackSignedTwoPower19AVX2](../crypto/corpus/bitunpacksignedtwopower19avx2/gmsm_mldsa/arm64/)、[decomposeSubToR0Gamma32AVX2](../crypto/corpus/decomposesubtor0gamma32avx2/gmsm_mldsa/arm64/)、[decomposeSubToR0Gamma88AVX2](../crypto/corpus/decomposesubtor0gamma88avx2/gmsm_mldsa/arm64/)、[makeHintPolyGamma32AVX2](../crypto/corpus/makehintpolygamma32avx2/gmsm_mldsa/arm64/)、[makeHintPolyGamma88AVX2](../crypto/corpus/makehintpolygamma88avx2/gmsm_mldsa/arm64/)、[nttMatRowVecMulAVX2](../crypto/corpus/nttmatrowvecmulavx2/gmsm_mldsa/arm64/)、[nttMulAVX2](../crypto/corpus/nttmulavx2/gmsm_mldsa/arm64/)、[nttMulAccAVX2](../crypto/corpus/nttmulaccavx2/gmsm_mldsa/arm64/)、[polyInfinityNormAVX2](../crypto/corpus/polyinfinitynormavx2/gmsm_mldsa/arm64/)、[polyInfinityNormSignedAVX2](../crypto/corpus/polyinfinitynormsignedavx2/gmsm_mldsa/arm64/)、[simpleBitPack4BitsAVX2](../crypto/corpus/simplebitpack4bitsavx2/gmsm_mldsa/arm64/)、[simpleBitPack4BitsHighBitsGamma32AVX2](../crypto/corpus/simplebitpack4bitshighbitsgamma32avx2/gmsm_mldsa/arm64/)、[simpleBitPack6BitsAVX2](../crypto/corpus/simplebitpack6bitsavx2/gmsm_mldsa/arm64/)、[simpleBitPack6BitsHighBitsGamma88AVX2](../crypto/corpus/simplebitpack6bitshighbitsgamma88avx2/gmsm_mldsa/arm64/)、[useHintPolyGamma32AVX2](../crypto/corpus/usehintpolygamma32avx2/gmsm_mldsa/arm64/)、[useHintPolyGamma88AVX2](../crypto/corpus/usehintpolygamma88avx2/gmsm_mldsa/arm64/)、[blockAVX2/linux_gmsm_sm3](../crypto/corpus/blockavx2/shared/arm64/gmsm_sm3/)、[blockSIMD](../crypto/corpus/blocksimd/gmsm_sm3/arm64/)、[blockMultBy8](../crypto/corpus/blockmultby8/gmsm_sm3/arm64/)、[copyResultsBy8](../crypto/corpus/copyresultsby8/gmsm_sm3/arm64/)、[transposeMatrix8x8](../crypto/corpus/transposematrix8x8/gmsm_sm3/arm64/)
- **CPU 特性**：sm3：blockAVX2/linux_gmsm_sm3、blockSIMD、blockMultBy8；asimdrdm：nttMulAVX2、nttMulAccAVX2；sha3：permute4AVX2
- **测试**：mlkem、mldsa、slhdsa、sm3、keccakx4、cipher、sm2、kdf、cfca、pkcs7、pkcs8、shake、drbg、padding、sm9 等包在 920B 上全部通过。其中 49 个包（全仓除去 slhdsa、pkcs7、pkcs8、cipher）与未改动的上游逐行对照，结果相同；上游的 AVX2 单元测试改接到移植版后也全部通过。对照测试一致，与 x86 原汇编也一致；另在 920B 上比较了移植版与纯 Go 的 114 万个用例，全部一致。
- **随机输入**：12 个相关的原生 fuzz 目标（ML-DSA 5 个、ML-KEM 5 个、SM3 2 个）各跑 25 秒，全部通过。
- **接入时注意**：上游自带一套 NEON 版。替换时整包换掉 mlkem 和 mldsa 的 *_arm64.go、*_arm64.s，用 amd64 的分派代码；ML-KEM 的 rejUniform 是两种架构共有的函数，沿用上游 arm64 版。keccakx4 在上游没有 arm64 版。八路 SM3 的 KDF 要让 kdf_mult8_asm.go 参与 arm64 构建；上游在有 SM3 指令时关闭并行 KDF，要改成 8 块以上走八路。与上游自带的 arm64 构建相比，表中 ML-KEM 各项快 1.6 到 1.8 倍，ML-DSA 各项快 1.5 到 2.7 倍，1 KB 和 8 KB 的 SM3 KDF 快 1.9 和 2.3 倍，SM3 单流和短 KDF 持平。签名耗时随拒绝采样次数变化，没有列入。

走不到的：

- [nttMulAccAVX2](../crypto/corpus/nttmulaccavx2/gmsm_mldsa/arm64/)：ML-DSA 的矩阵乘向量改走 nttMatRowVecMul，除测试外没有调用者；包内单元测试执行过
- [blockSIMD](../crypto/corpus/blocksimd/gmsm_sm3/arm64/)：只在 CPU 没有更快的 SM3 路径时使用；有 SM3 指令时走 blockAVX2 的移植版；包内单元测试执行过
- [transposeMatrix8x8](../crypto/corpus/transposematrix8x8/gmsm_sm3/arm64/)：上游只有声明和单元测试，blockMultBy8 内部自己完成转置；包内单元测试执行过

| 基准 | 纯 Go ns | 上游 arm64 ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|---:|
| mlkem BenchmarkKeyGen768 | 57014 | 28984 | 18420 | 3.10× |
| mlkem BenchmarkEncapsulateInternal768 | 46522 | 11110 | 6125 | 7.60× |
| mlkem BenchmarkDecapsulate768 | 68984 | 18749 | 11467 | 6.02× |
| mldsa BenchmarkVerify44 | 57634 | 16326 | 7514 | 7.67× |
| mldsa BenchmarkKeyGen65 | 187696 | 139009 | 91964 | 2.04× |
| mldsa BenchmarkVerify65 | 80687 | 21733 | 9396 | 8.59× |
| mldsa BenchmarkVerify87 | 118494 | 32605 | 12138 | 9.76× |
| sm3 BenchmarkHash1K | 3927 | 1951 | 1958 | 2.01× |
| sm3 BenchmarkHash8K | 29497 | 14952 | 14647 | 2.01× |
| sm3 BenchmarkKdfWithSM3/zLen=32-kLen=128 | 1175 | 709.9 | 688.9 | 1.71× |
| sm3 BenchmarkKdfWithSM3/zLen=64-kLen=128 | 1395 | 774.7 | 804 | 1.74× |
| sm3 BenchmarkKdfWithSM3/zLen=64-kLen=1024 | 9099 | 5208 | 2720 | 3.35× |
| sm3 BenchmarkKdfWithSM3/zLen=64-kLen=8192 | 70678 | 40482 | 17487 | 4.04× |
| internal/keccakx4 BenchmarkPermute4 | 16505 | 16362 | 586 | 28.17× |
| internal/keccakx4 BenchmarkSHAKE128x4Squeeze | 2210 | 2187 | 1278 | 1.73× |
| internal/keccakx4 BenchmarkSHAKE128x4Squeeze4Blocks | 7052 | 7089 | 3073 | 2.29× |

## enfein/mieru

- **包**：pkg/mathext
- **接入的函数**：[pdepBMI2](../corpus/pdepbmi2/mieru_mathext/arm64/)、[pextBMI2](../corpus/pextbmi2/mieru_mathext/arm64/)
- **测试**：整个项目接上后，920B 上 pkg/mathext 和用到它的 pkg/protocol、pkg/congestion、pkg/socks5 的测试通过。对照测试一致，与 x86 原汇编也一致。改错检查通过。
- **接入时注意**：接法：arm64 版不需要像 amd64 那样判断 BMI2，直接在 init 里把 pdepImpl、pextImpl 指向移植的函数。源码是 GPL，移植按语义重写。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| PDEP random masks | 38.63 | 21.08 | 1.83× |
| PEXT random masks | 42.72 | 18.89 | 2.26× |

## eolinker/goku_lite

### golang.org/x/crypto/curve25519

- **接入的函数**：[cswap/linux_bytom_and_4_more](../crypto/corpus/cswap/bytom_and_4_more/arm64/)、[freeze/linux_codeclass_and_2_more](../crypto/corpus/freeze/codeclass_and_2_more/arm64/)、[mul/linux_codeclass_and_2_more_curve25519](../crypto/corpus/mul/shared/arm64/codeclass_and_2_more_curve25519/)、[square/linux_codeclass_and_2_more](../crypto/corpus/square/codeclass_and_2_more/arm64/)、[ladderstep/linux_goku_lite_and_ehoney](../crypto/corpus/ladderstep/curve25519_shared/arm64/goku_lite_and_ehoney/)
- **测试**：用 x/crypto v0.0.0-20200221231518-2aa609cf4a9d 的 curve25519 包测试，本项目用的就是这一版。在 920B 上，包内测试（含低阶点和标准向量）、RFC 7748 向量和 1000 次迭代全部通过。对照测试 3.6 万次标量乘，含低阶点、未约减坐标和最高位为 1 的坐标，对照标准库 crypto/ecdh，移植版与 x86 原版结果相同。改错检查通过。
- **接入时注意**：接法：curve25519_amd64.go 改为在 arm64 上也编译，curve25519_noasm.go 排除 arm64。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| curve25519 ScalarMult（自写） | 86976 | 37713 | 2.31× |

### golang.org/x/crypto/blake2b、golang.org/x/crypto/blake2s、golang.org/x/crypto/salsa20/salsa、golang.org/x/crypto/sha3

- **接入的函数**：[hashBlocksSSE4/linux_bytom_and_2_more](../crypto/corpus/hashblockssse4/blake2b_shared/arm64/bytom_and_2_more/)、[hashBlocks/linux_bytom_and_2_more](../crypto/corpus/hashblocks/blake2s_shared/arm64/bytom_and_2_more/)、[keccakF1600/linux_bytom_and_3_more_sha3](../crypto/corpus/keccakf1600/bytom_and_3_more_sha3/arm64/)、[salsa2020XORKeyStream/linux_goku_lite](../crypto/corpus/salsa2020xorkeystream/salsa_shared/arm64/goku_lite/)
- **测试**：仓库里带的 x/crypto 副本单独编译，自带的测试在 920B 上通过。goku_lite 主程序没有编译。对照测试一致，与 x86 原汇编也一致，只有 BLAKE2b 在计数器低 64 位到达 2^63 之后与 x86 原汇编不同，移植版与纯 Go 相同，真实消息到不了这个长度。改错检查通过。
- **接入时注意**：同一份 x/crypto 里的 argon2（mixBlocksSSE2/linux_goku_lite、xorBlocksSSE2/linux_goku_lite）没有接。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| salsa.XORKeyStream 8KB | 20480 | 4761 | 4.30× |
| blake2s.Sum256 8KB | 21090 | 12580 | 1.68× |

## erigontech/erigon

- **包**：execution/vm
- **接入的函数**：[jumpdestBitmapSSE4](../corpus/jumpdestbitmapsse4/erigon_vm/arm64/)
- **测试**：上游要求 Go 1.27.0，测试机是 1.26.10，整个项目编译不了，所以用它的跳转分析源文件搭了一个最小调用程序。对照测试一致，与 x86 原汇编也一致，合约代码有随机的，也有 PUSH32 与 JUMPDEST 密集混排、长度任意、末尾 PUSH 数据被截断的。改错检查通过。
- **接入时注意**：源码是 LGPL，移植按语义重写。用 1.27 工具链接入时，要自己再跑一次 execution/vm 的测试。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| codeBitmap 24KB random code | 9692 | 5742 | 1.69× |

## gobwas/ws

- **包**：根目录
- **接入的函数**：[cipherBlocks](../corpus/cipherblocks/ws/arm64/)
- **测试**：整个项目接上后，920B 上 ./... 的六个包全部通过，未改动的上游也是。对照测试一致，与 x86 原汇编也一致，输入含任意掩码偏移和不对齐的切片。改错检查通过。
- **接入时注意**：cipher.go 只把 16 字节的整块交给 cipherBlocks，短于 16 字节的数据和首尾零头仍由 Go 代码处理。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| Cipher 125B | 28.31 | 21.66 | 1.31× |
| Cipher 4KB | 331.1 | 107.6 | 3.08× |

## goccy/go-json

- **包**：internal/jsonstring、internal/decoder、internal/encoder、jsontext、v2
- **接入的函数**：[escapeStringAVX2](../corpus/escapestringavx2/go_json_jsonstring/arm64/)、[escapeUTF8AVX2](../corpus/escapeutf8avx2/go_json_jsonstring/arm64/)、[indexStringSpecialAVX2](../corpus/indexstringspecialavx2/go_json_decoder/arm64/)、[scanBlockAVX2](../corpus/scanblockavx2/go_json_decoder/arm64/)、[scanStringAVX2](../corpus/scanstringavx2/go_json_jsonstring/arm64/)
- **CPU 特性**：sve：indexStringSpecialAVX2、scanStringAVX2
- **测试**：接入后全部上游测试通过。16501 个值、49503 个文档（三分之二为损坏数据）和 37358 个各种长度的字符串与纯 Go 对照一致；12000 个文档的编码、解码结果和错误文本与 x86 原汇编相同。
- **随机输入**：自写解码对照 60 秒 4905 次（x86 上 77729 次）、编码对照 40 秒 28744 次；上游 FuzzMarshalMethodMisuse、FuzzAppendCompactOutput、FuzzCoder 各 20 秒，均无失败。FuzzResumableDecoder 不到 1 秒就失败，不接移植函数时在 arm64、x86 和纯 Go 下也这样失败（错误文本里截取的转义片段长短不一）；FuzzStdDiff 需要 Go 1.27，没有运行。
- **接入时注意**：上游已有自己的 arm64 扫描代码，接入时要先删掉，再换成这五个函数；表中对照的是纯 Go，没有与上游的 arm64 汇编比较。提升主要在编码，跳过未知字段快约 7%，解码与 Valid 持平。解码出错后，目标变量里已写入的部分可能与纯 Go 不同，这是上游两条 Go 路径的差别，amd64 也有，返回的错误一致。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| Marshal | 76517 | 48672 | 1.57× |
| Marshal 含大量转义 | 162238 | 122406 | 1.33× |
| Unmarshal | 189510 | 189173 | 1.00× |
| Unmarshal 含大量转义 | 320758 | 324492 | 0.99× |
| Unmarshal 到 any | 423068 | 425261 | 0.99× |
| 跳过未知字段 | 51024 | 47467 | 1.07× |
| Valid | 43563 | 43586 | 1.00× |

## golang/crypto

- **包**：argon2、blake2b、blake2s、internal/poly1305、salsa20/salsa
- **接入的函数**：[blamkaSSE4/linux_crypto_and_5_more](../crypto/corpus/blamkasse4/crypto_and_5_more/arm64/)、[mixBlocksSSE2/linux_crypto_and_5_more](../crypto/corpus/mixblockssse2/argon2_shared/arm64/crypto_and_5_more/)、[xorBlocksSSE2/linux_crypto_and_5_more](../crypto/corpus/xorblockssse2/argon2_shared/arm64/crypto_and_5_more/)、[hashBlocksSSE4/linux_crypto_and_4_more](../crypto/corpus/hashblockssse4/blake2b_shared/arm64/crypto_and_4_more/)、[hashBlocks/linux_crypto_and_2_more](../crypto/corpus/hashblocks/blake2s_shared/arm64/crypto_and_2_more/)、[salsa2020XORKeyStream/linux_crypto_and_4_more](../crypto/corpus/salsa2020xorkeystream/salsa_shared/arm64/crypto_and_4_more/)、[update/linux_crypto_and_7_more](../crypto/corpus/update/crypto_and_7_more/arm64/)
- **CPU 特性**：sha3：blamkaSSE4/linux_crypto_and_5_more
- **测试**：argon2、blake2b、blake2s、salsa20、internal/poly1305、nacl、chacha20poly1305、xts 的测试在 920B 上全部通过。全仓 ./... 与未改动的上游逐行结果相同：37 个包通过；ssh、acme 等包两边都失败，因为测试环境没有网络。对照测试一致，与 x86 原汇编也一致；另在 920B 上比较了移植版与纯 Go 的 88 万个用例，全部一致。输入含任意切分写入、中途保存和恢复状态、XOF、计数器进位、伪造的认证标签。
- **接入时注意**：接法：*_amd64.go 改成 arm64 构建，对应的 *_ref.go、*_noasm.go 排除 arm64。上游的 BLAKE2b 按 AVX2、AVX、SSE4 分成几个入口，arm64 上只需要一个 hashBlocks。sha3 和 curve25519 已转到标准库，chacha20 上游已有 arm64 汇编，都不需要接。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| argon2 BenchmarkArgon2id/_Time:_3,_Memory:_32_MB,_Threads:_1 | 108088610 | 70035330 | 1.54× |
| argon2 BenchmarkArgon2id/_Time:_3,_Memory:_64_MB,_Threads:_4 | 189984539 | 113629045 | 1.67× |
| blake2b BenchmarkWrite128 | 200.7 | 132.7 | 1.51× |
| blake2b BenchmarkWrite1K | 1556 | 982.6 | 1.58× |
| blake2b BenchmarkSum128 | 205.3 | 138.5 | 1.48× |
| blake2b BenchmarkSum1K | 1556 | 985.7 | 1.58× |
| blake2s BenchmarkWrite64 | 176.4 | 109.8 | 1.61× |
| blake2s BenchmarkWrite1K | 2683 | 1597 | 1.68× |
| blake2s BenchmarkSum64 | 178.6 | 116 | 1.54× |
| blake2s BenchmarkSum1K | 2691 | 1606 | 1.68× |
| salsa20 BenchmarkXOR1K | 2619 | 687.7 | 3.81× |
| internal/poly1305 Benchmark64 | 43.97 | 40.01 | 1.10× |
| internal/poly1305 Benchmark1K | 399.3 | 231.3 | 1.73× |
| internal/poly1305 Benchmark2M | 783350 | 348668 | 2.25× |
| nacl/secretbox BenchmarkSeal8Bytes | 328.3 | 247.2 | 1.33× |
| nacl/secretbox BenchmarkSeal1K | 3286 | 1154 | 2.85× |
| nacl/secretbox BenchmarkSeal8K | 24087 | 6507 | 3.70× |
| nacl/secretbox BenchmarkOpen1K | 3285 | 1164 | 2.82× |

## golang/go

### crypto/sha1、crypto/internal/fips140/sha256、crypto/internal/fips140/sha512、crypto/internal/fips140/sha3、crypto/md5、crypto/internal/fips140/mlkem

- **接入的函数**：[block/linux_golang_go_and_tango_sha1](../crypto/corpus/block/shared/arm64/golang_go_and_tango_sha1/)、[block/linux_golang_go_and_2_more_sha256](../crypto/corpus/block/shared/arm64/golang_go_and_2_more_sha256/)、[blockAVX2/linux_golang_go_and_2_more_sha512](../crypto/corpus/blockavx2/shared/arm64/golang_go_and_2_more_sha512/)、[block/linux_biscuit_and_golang_runtime_reading_md5](../crypto/corpus/block/shared/arm64/biscuit_and_golang_runtime_reading_md5/)、[keccakF1600/linux_bytom_and_3_more_sha3](../crypto/corpus/keccakf1600/bytom_and_3_more_sha3/arm64/)、[keccakF1600x4AVX2](../crypto/corpus/keccakf1600x4avx2/go_sha3/arm64/)
- **CPU 特性**：sha1：block/linux_golang_go_and_tango_sha1；sha2：block/linux_golang_go_and_2_more_sha256；sha512：blockAVX2/linux_golang_go_and_2_more_sha512；sha3：keccakF1600x4AVX2
- **测试**：920B 上用 -overlay 换掉标准库的汇编后，crypto/sha1、md5、sha256、sha512、sha3、mlkem、internal/fips140/...、hmac、hkdf、pbkdf2、rsa、ecdsa、ed25519、tls、x509 和 hash/... 的测试（-short）全部通过。公开接口的 16.9 万个用例没有差异：哈希、SHAKE、HMAC 与纯 Go 逐个比较，ML-KEM-768 和 1024 只比结果摘要；摘要与 x86 上的标准库相同。改错检查通过；只改坏四路 Keccak 时，crypto/mlkem 和 crypto/tls 的测试失败。
- **接入时注意**：Go 自带的 sha1、sha256、sha512、md5、sha3 已有 arm64 汇编，这里换成移植版只为验证，日常使用不必换。md5 的移植对应 cfssl、biscuit 等项目收录的旧版汇编。真正有用的是 keccakF1600x4AVX2：上游在 arm64 上没有四路 Keccak，ML-KEM 生成矩阵时只能逐路算。与 Go 自带的 arm64 汇编比，换上后 ML-KEM-768 生成密钥从 62.0 微秒降到 40.2 微秒，解封装从 76.2 微秒降到 54.0 微秒。接法：照抄 sha3_amd64.go，把 AVX2 判断换成 cpu.ARM64HasSHA3。sha3 和 mlkem 取语料所在提交的源码，其余是 Go 1.26.10。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| MLKEM768-NewKey | 64782 | 40247 | 1.61× |
| MLKEM768-Decapsulate | 78479 | 53967 | 1.45× |
| SHA3-256/8K | 23676 | 16488 | 1.44× |

### crypto/internal/fips140/edwards25519、crypto/internal/fips140/edwards25519/field、crypto/ed25519、crypto/ecdh

- **接入的函数**：[feMul/linux_golang_go_and_2_more](../crypto/corpus/femul/field_shared/arm64/golang_go_and_2_more/)
- **测试**：用 -overlay 把移植函数换进 Go 1.26.10 标准库（它的 feMul 汇编与收录版本相同）。920B 上 edwards25519、field、crypto/ecdh 的测试全部通过，ed25519 的 768 条边界签名向量结果符合预期。crypto/ed25519、crypto/x509、crypto/tls 有用例失败，都是因为测试环境没有网络，要下载数据或建立本机连接；crypto/tls 因此提前中止，不接汇编时也一样。对照测试和速度用公开模块 filippo.io/edwards25519 v1.2.0 测得，它的汇编相同：25 万次，域运算用未约减的和、差作输入，对照 math/big；标量乘、公钥推导和非规范点编码对照标准库，移植版与 x86 原版结果相同。改错检查通过。
- **接入时注意**：接法：fe_amd64_noasm.go 排除 arm64，声明文件照抄 fe_amd64.go。收录的新版标准库只剩 feMul 一个汇编函数，平方已改为纯 Go；测试和速度中，平方也用了移植版。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| BenchmarkScalarBaseMult | 18588 | 15358 | 1.21× |
| BenchmarkScalarMult | 60554 | 49308 | 1.23× |
| BenchmarkVarTimeDoubleScalarBaseMult | 58472 | 46574 | 1.26× |

### math、runtime、internal/runtime/gc/scan

- **接入的函数**：[archHypot/linux_golang_go](../corpus/archhypot/golang_go/arm64/)、[archLog/linux_golang_go](../corpus/archlog/golang_go/arm64/)、[FilterNilAVX512/linux_golang_go](../corpus/filternilavx512/scan_shared/arm64/golang_go/)、[testSPWrite](../corpus/testspwrite/runtime_shared/arm64/)
- **CPU 特性**：sve：FilterNilAVX512/linux_golang_go
- **测试**：用 go test -overlay 把汇编换进 Go 1.26.10 的标准库：math 的全部测试、runtime 中与 SPWrite、栈回溯、栈增长有关的测试、scan 的全部测试通过。Log、Hypot 的 200 万个输入与纯 Go 对照，误差在界内；FilterNil 的 20 万轮与纯 Go 一致。
- **接入时注意**：接法：修改 log_asm.go、log_stub.go、hypot_asm.go、hypot_noasm.go、test_stubs.go 的构建条件。Hypot 不比纯 Go 快，不建议替换。Log 的末位可能与 arm64 上的纯 Go 不同，因为纯 Go 会融合乘加；对正规数与 amd64 逐位相同，对小于 2^-1022 的非规格化数 amd64 原版是错的，移植版正确（见 [port-defects.md](port-defects.md)）。一次 Log 的输入依赖上一次结果时，移植版比标准库慢约 9%。

走不到的：

- [FilterNilAVX512/linux_golang_go](../corpus/filternilavx512/scan_shared/arm64/golang_go/)：amd64 上由 ScanSpanPackedAVX512 调用；arm64 没有 scanSpanPacked 的汇编，HasFastScanSpanPacked 为假，垃圾回收器不走这条路；包内测试直接调用过

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| math.Log | 11.44 | 9.845 | 1.16× |
| math.Hypot | 4.062 | 4.078 | 1.00× |
| scan.FilterNil 1024 个 | 1101 | 366 | 3.01× |

## golang/image

- **包**：vector
- **接入的函数**：[fixedAccumulateMaskSIMD](../corpus/fixedaccumulatemasksimd/image_vector/arm64/)、[fixedAccumulateOpOverSIMD](../corpus/fixedaccumulateopoversimd/image_vector/arm64/)、[fixedAccumulateOpSrcSIMD](../corpus/fixedaccumulateopsrcsimd/image_vector/arm64/)、[floatingAccumulateMaskSIMD](../corpus/floatingaccumulatemasksimd/image_vector/arm64/)、[floatingAccumulateOpOverSIMD](../corpus/floatingaccumulateopoversimd/image_vector/arm64/)、[floatingAccumulateOpSrcSIMD](../corpus/floatingaccumulateopsrcsimd/image_vector/arm64/)
- **测试**：未改动的源码和接入后的源码在 arm64 上都通过 bmp、ccitt、colornames、draw、font 各包、math/fixed、riff、tiff、vector、webp 的全部测试。对照测试 6000 组随机路径（直线、二次和三次曲线、多次缠绕、越界坐标），宽高 1 到 712，三种目标图像、Over 和 Src、均匀色与图像来源：定点路径与纯 Go 逐字节相同，浮点路径（宽或高超过 512）相差不超过 1。改错检查通过。
- **随机输入**：FuzzPort（整张图，10535 次）和 FuzzPortAccumulate（任意累加缓冲区，74403 次）各跑 35 秒，没有失败。
- **接入时注意**：新增 vector/acc_arm64.go，把 haveAccumulateSIMD 设为 true，并把 acc_other.go 的构建标签改为同时排除 arm64。表中的时间包含整个字形的栅格化，所以倍数小于单个函数；16 像素的字形只快一成多。RGBA 和 NRGBA 目标的合成仍是 Go 代码，提升有限。累加和恰好等于 -2^31 时结果与纯 Go 不同，与 amd64 相同，正常路径不会产生。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| GlyphAlpha16Over | 1954 | 1710 | 1.14× |
| GlyphAlpha64Over | 8862 | 4815 | 1.84× |
| GlyphAlpha256Over | 98570 | 34168 | 2.88× |
| GlyphAlpha1024Over | 1620325 | 612512 | 2.65× |
| GlyphAlpha256Src | 58706 | 24747 | 2.37× |
| GlyphAlpha1024Src | 1238836 | 473892 | 2.61× |
| GlyphAlphaLoose256Src | 104540 | 74290 | 1.41× |
| GlyphRGBA64Src | 17584 | 15509 | 1.13× |
| GlyphRGBA1024Src | 4197115 | 3347142 | 1.25× |

## Golangltd/codeclass

### github.com/klauspost/reedsolomon、github.com/templexxx/xor、golang.org/x/crypto/curve25519

- **接入的函数**：[galMulSlice](../corpus/galmulslice/codeclass_reedsolomon/arm64/)、[galMulSliceXor](../corpus/galmulslicexor/codeclass_reedsolomon/arm64/)、[sSE2XorSlice](../corpus/sse2xorslice/codeclass_reedsolomon/arm64/)、[xorBytesMini](../corpus/xorbytesmini/codeclass_xor/arm64/)、[xorBytesSmall](../corpus/xorbytessmall/codeclass_xor/arm64/)、[xorMatrixSmall](../corpus/xormatrixsmall/codeclass_xor/arm64/)、[xorSrc0](../corpus/xorsrc0/codeclass_xor/arm64/)、[xorSrc1](../corpus/xorsrc1/codeclass_xor/arm64/)、[cswap/linux_bytom_and_4_more](../crypto/corpus/cswap/bytom_and_4_more/arm64/)、[freeze/linux_codeclass_and_2_more](../crypto/corpus/freeze/codeclass_and_2_more/arm64/)、[mul/linux_codeclass_and_2_more_curve25519](../crypto/corpus/mul/shared/arm64/codeclass_and_2_more_curve25519/)、[square/linux_codeclass_and_2_more](../crypto/corpus/square/codeclass_and_2_more/arm64/)、[ladderstep/linux_codeclass_and_2_more](../crypto/corpus/ladderstep/curve25519_shared/arm64/codeclass_and_2_more/)
- **CPU 特性**：sve：xorBytesMini、xorBytesSmall、xorMatrixSmall、xorSrc0、xorSrc1；sha3：xorMatrixSmall
- **测试**：reedsolomon：920B 上全部测试通过；对照测试 1.26 万次编码、校验、重建和更新，长度含非整倍数，移植版与 x86 原版结果相同。xor：全部测试通过；对照测试 6 万次，任意长度和对齐，确认只写目标范围，移植版与 x86 原版结果相同。改错检查通过。curve25519 的代码与 BytomDAO/bytom 收录的相同，没有重复运行，测试、接法和注意事项见那一节，速度是同一次测量。
- **接入时注意**：reedsolomon 接法：上游自带的 arm64 文件换成 galois_amd64.go 的分派代码；移植函数处理到 16 字节的整数倍，余下的字节从 len&^15 处开始查表补齐，不能照抄 amd64 的 &^31。流式编码的提升不稳定：BenchmarkStreamEncode10x2x10000 测了两次，一次比纯 Go 慢，一次比纯 Go 快。xor 接法：不足 128 字节用 bytesSVEmini，更长的都用 bytesSVEsmall，不需要 amd64 的非临时写入版本。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| reedsolomon BenchmarkEncode10x2x10000 | 130802 | 13110 | 9.98× |
| xor BenchmarkBytes1K | 387 | 24.3 | 15.93× |
| curve25519 ScalarMult（自写） | 87797 | 37690 | 2.33× |

### golang.org/x/crypto/blake2b、golang.org/x/crypto/blake2s、golang.org/x/crypto/salsa20/salsa、golang.org/x/crypto/poly1305、golang.org/x/crypto/sha3、github.com/Yawning/chacha20

- **接入的函数**：[hashBlocksSSE4/linux_bytom_and_2_more](../crypto/corpus/hashblockssse4/blake2b_shared/arm64/bytom_and_2_more/)、[hashBlocks/linux_bytom_and_2_more](../crypto/corpus/hashblocks/blake2s_shared/arm64/bytom_and_2_more/)、[keccakF1600/linux_bytom_and_3_more_sha3](../crypto/corpus/keccakf1600/bytom_and_3_more_sha3/arm64/)、[salsa2020XORKeyStream/linux_bytom_and_codeclass](../crypto/corpus/salsa2020xorkeystream/salsa_shared/arm64/bytom_and_codeclass/)、[poly1305/linux_bytom_and_3_more](../crypto/corpus/poly1305/bytom_and_3_more/arm64/)、[blocksAmd64SSE2/linux_codeclass](../crypto/corpus/blocksamd64sse2/chacha20_shared/arm64/codeclass/)
- **测试**：仓库是教学代码，目录名含 interface{}，不能直接按模块编译，所以把这些包取出来单独编译。包自带的测试在 920B 上通过。对照测试一致，与 x86 原汇编也一致，只有 Salsa20 在 64 位计数器高半部分不为零时与 x86 原汇编不同。改错检查通过。
- **接入时注意**：计数器高半部分不为零时，amd64 原版的 Salsa20 密钥流是错的，移植版与纯 Go 相同（见 [port-defects.md](port-defects.md)）。chacha20 在有 AVX2 的 amd64 机器上走另一条汇编，那条在 64 位计数器低 32 位回绕时丢掉进位，密钥流会重复；arm64 只接一个函数，没有这个问题。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| Yawning chacha20 XORKeyStream 8KB | 15320 | 3990 | 3.84× |
| x/crypto poly1305.Sum 8KB | 10510 | 1369 | 7.68× |

## gonum/gonum

- **包**：internal/asm/f64、internal/asm/f32、blas/gonum、lapack/gonum、mat、floats、stat、optimize、dsp/fourier
- **接入的函数**：[Add/linux_gonum_f64](../corpus/add/gonum_f64/arm64/)、[AddConst/linux_gonum_f64](../corpus/addconst/gonum_f64/arm64/)、[AxpyInc/linux_gonum_f64](../corpus/axpyinc/shared/arm64/gonum_f64/)、[AxpyIncTo/linux_gonum_f64](../corpus/axpyincto/shared/arm64/gonum_f64/)、[AxpyUnitary/linux_gonum_f64](../corpus/axpyunitary/shared/arm64/gonum_f64/)、[AxpyUnitaryTo/linux_gonum_f64](../corpus/axpyunitaryto/shared/arm64/gonum_f64/)、[CumProd/linux_gonum_f64](../corpus/cumprod/gonum_f64/arm64/)、[CumSum/linux_gonum_f64](../corpus/cumsum/gonum_f64/arm64/)、[Div/linux_gonum_f64](../corpus/div/gonum_f64/arm64/)、[DivTo/linux_gonum_f64](../corpus/divto/gonum_f64/arm64/)、[DotInc/linux_gonum_f64](../corpus/dotinc/shared/arm64/gonum_f64/)、[DotUnitary/linux_gonum_f64](../corpus/dotunitary/gonum_f64/arm64/)、[GemvN/linux_gonum_f64](../corpus/gemvn/gonum_f64/arm64/)、[GemvT/linux_gonum_f64](../corpus/gemvt/gonum_f64/arm64/)、[Ger/linux_gonum_f64](../corpus/ger/shared/arm64/gonum_f64/)、[L1Dist/linux_gonum_f64](../corpus/l1dist/gonum_f64/arm64/)、[L1Norm/linux_gonum_f64](../corpus/l1norm/gonum_f64/arm64/)、[L1NormInc/linux_gonum_f64](../corpus/l1norminc/gonum_f64/arm64/)、[LinfDist/linux_gonum_f64](../corpus/linfdist/gonum_f64/arm64/)、[ScalInc/linux_gonum_f64](../corpus/scalinc/gonum_f64/arm64/)、[ScalIncTo/linux_gonum_f64](../corpus/scalincto/gonum_f64/arm64/)、[Sum/linux_gonum_f64](../corpus/sum/shared/arm64/gonum_f64/)、[L2DistanceUnitary](../corpus/l2distanceunitary/gonum_f64/arm64/)、[L2NormInc](../corpus/l2norminc/gonum_f64/arm64/)、[L2NormUnitary](../corpus/l2normunitary/gonum_f64/arm64/)、[AxpyInc/linux_gonum_f32](../corpus/axpyinc/shared/arm64/gonum_f32/)、[AxpyIncTo/linux_gonum_f32](../corpus/axpyincto/shared/arm64/gonum_f32/)、[AxpyUnitary/linux_gonum_f32](../corpus/axpyunitary/shared/arm64/gonum_f32/)、[AxpyUnitaryTo/linux_gonum_f32](../corpus/axpyunitaryto/shared/arm64/gonum_f32/)、[DdotInc/linux_gonum_f32](../corpus/ddotinc/gonum_f32/arm64/)、[DotInc/linux_gonum_f32](../corpus/dotinc/shared/arm64/gonum_f32/)、[Ger/linux_gonum_f32](../corpus/ger/shared/arm64/gonum_f32/)、[Sum/linux_gonum_f32](../corpus/sum/shared/arm64/gonum_f32/)
- **CPU 特性**：sve：17 个函数，见 [index.csv](../index.csv) 的“需要的 CPU 特性”一列
- **测试**：接入后 internal/asm、blas、lapack、floats、mat、stat、optimize、dsp、num、diff、integrate、interp、spatial 的上游测试在 arm64 上全部通过；未改动的源码跑过其中的 internal/asm、blas、floats、mat、stat、dsp，也全部通过。对照测试与纯 Go 相比都在误差上界内（只有 CumProd 接近溢出时例外：它与 amd64 汇编一样两两分组相乘，纯 Go 已溢出的位置可能仍是有限值）：BLAS 双精度和单精度各 6 万组随机调用（21 种过程，含负步长、行距留白、NaN、Inf、零）；floats、mat、lapack.Dlangb、Dsdot 6 万组；范数和距离 6 万组，覆盖整个指数范围；另有 400 个矩阵的 SVD、QR、LU、Cholesky、特征值，以及 4 种优化器和 FFT。Add、Div、DivTo、LinfDist、CumProd 直接调用的结果摘要与 x86 原汇编相同。改错检查：凡是被调用的函数都能被发现。
- **随机输入**：FuzzBlas64、FuzzBlas32、FuzzAPI 和上游的 FuzzWeightedTake 各跑 35 秒，分别执行 162563、63213、544265 和 1333486 次，没有失败。
- **接入时注意**：把 .s 和声明复制进 internal/asm/f64 与 f32，并把 axpy.go、dot.go、scal.go、*_noasm.go 的构建标签从 !amd64 改为 !amd64 && !arm64。f64 的 ScalUnitary、ScalUnitaryTo 和 f32 的 DotUnitary、DdotUnitary 没有移植版本，要为 arm64 单独保留上游的 Go 实现。约一半的函数需要 SVE，而 gonum 没有运行时分派，在没有 SVE 的 CPU 上要用 -tags noasm 构建或自己加判断。10 个元素左右的输入比纯 Go 慢（例如 DgemmSmSmSm、DivToSmall），因为多了一次汇编调用的开销。求和的分组与纯 Go 不同，末尾几位可能不一样。纯 Go 的 GemvT 在 beta 为 0、incY 为 1 时会把 y 中 n 之后的元素也清零，移植版与 amd64 汇编一样只写 n 个。

走不到的：

- [Add/linux_gonum_f64](../corpus/add/gonum_f64/arm64/)、[L1Dist/linux_gonum_f64](../corpus/l1dist/gonum_f64/arm64/)、[LinfDist/linux_gonum_f64](../corpus/linfdist/gonum_f64/arm64/)、[AxpyIncTo/linux_gonum_f32](../corpus/axpyincto/shared/arm64/gonum_f32/)、[Sum/linux_gonum_f32](../corpus/sum/shared/arm64/gonum_f32/)：gonum 里只有本包自己的测试调用它

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| DgemmMedMedMed | 526178 | 330420 | 1.59× |
| DgemmLgLgLg | 544112783 | 319341990 | 1.70× |
| DgemmSmSmSm | 615.6 | 775.3 | 0.79× |
| DgemvMedMedNoTransInc1 | 6497 | 1132 | 5.74× |
| DgemvMedMedTransInc1 | 5371 | 1638 | 3.28× |
| DgerMedMedInc1 | 5211 | 1672 | 3.12× |
| DdotMediumBothUnitary | 682.5 | 123.9 | 5.51× |
| DaxpyMediumBothUnitary | 515 | 195.3 | 2.64× |
| Dnrm2MediumUnitaryInc | 1170 | 92.04 | 12.71× |
| CumSumMed | 3728 | 370.5 | 10.06× |
| DivToSmall | 6.256 | 10.18 | 0.61× |
| DivToMed | 610.2 | 482.1 | 1.27× |
| CholeskyFactorize/n=1000 | 101568143 | 63793171 | 1.59× |
| MulDense100Half | 358845 | 267099 | 1.34× |
| DenseExp100 | 6806459 | 4176783 | 1.63× |
| Dgeev/AntisymRandom100 | 7506778 | 5657363 | 1.33× |
| Dgeev/Circulant200 | 48034351 | 39091483 | 1.23× |
| CovarianceMatrixMediumxMedium | 350355731 | 113344655 | 3.09× |

## google/font-go

- **包**：floating
- **接入的函数**：[accumulateSIMD](../corpus/accumulatesimd/font_go_main/arm64/)
- **测试**：上游测试原样通过，接入后走 SIMD 分支的测试也通过。随机数据 2 万轮的结果摘要与 x86 原汇编相同；光栅化 3000 个随机图形，379 万像素中有 303 个与纯 Go 差 1。
- **接入时注意**：与纯 Go 差 1 是原汇编的行为（向零舍入，每 4 个一组相加），x86 上同一测试也有 272 个。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| accumulateSIMD 100x100 | 18453 | 4261 | 4.33× |

## GoogleCloudPlatform/scion

- **包**：hack/pkgmove/testdata/asm/in/hub
- **接入的函数**：[add/linux_scion_hub](../corpus/add/scion_hub/arm64/)
- **测试**：这个包是代码搬移工具的测试数据，自带一个调用者 Sum，没有测试。在 920B 上调用 Sum 结果正确；add 另跑 100 万组随机数和边界值，与 Go 加法一致。
- **接入时注意**：不需要接：实际程序不会执行这个函数。

## gorgonia/gorgonia

- **包**：根目录
- **接入的函数**：[divmod](../corpus/divmod/gorgonia/arm64/)
- **测试**：在 920B 上关闭 cgo，跑根包的全部测试，全部通过。对照测试 240 万次：divmod 含除数为 0、-1 和最小整数，位图对照 Go map，还有 Reshape 的尺寸推断；移植版与 x86 原版结果相同。改错检查通过。
- **接入时注意**：不建议接：比纯 Go 慢，因为纯 Go 的 divmod 会被内联。要与 amd64 保持同样结构时，接法是 mathutils.go 排除 arm64，声明文件加一个引发除零错误的 Go 函数。运行上游测试要设 ASSUME_NO_MOVING_GC_UNSAFE_RISK_IT_WITH=go1.26。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| bitmap.Set（自写） | 2.3 | 5.1 | 0.45× |

## icexin/eggos

- **包**：kernel（最小调用）
- **接入的函数**：[getg/linux_eggos_kernel](../corpus/getg/shared_386109b1/arm64/eggos_kernel/)
- **测试**：最小调用：内核不能在进程里运行，按 syscallIntr 的写法用 getg 的结果调 runtime.readgstatus。200 个同时存活的协程地址互不相同，状态都是运行中。
- **接入时注意**：新版 Go 要加 -ldflags=-checklinkname=0 才能引用 readgstatus。

## intel/fastgo

- **包**：internal/cpu、compress/flate、compress/flate/internal/deflate、compress/gzip、compress/zlib
- **接入的函数**：[cpuArchLevel](../corpus/cpuarchlevel/fastgo_cpu/arm64/)、[decodeHuffmanAsmArchV3](../corpus/decodehuffmanasmarchv3/fastgo_flate/arm64/)、[encodeHuffmansArchV4](../corpus/encodehuffmansarchv4/fastgo_deflate/arm64/)、[encodeTokensArchV3](../corpus/encodetokensarchv3/fastgo_deflate/arm64/)、[encodeTokensArchV4](../corpus/encodetokensarchv4/fastgo_deflate/arm64/)、[lz77Asm32kL12V1](../corpus/lz77asm32kl12v1/fastgo_deflate/arm64/)、[lz77Asm32kL12V3](../corpus/lz77asm32kl12v3/fastgo_deflate/arm64/)、[lz77Asm32kL12V4](../corpus/lz77asm32kl12v4/fastgo_deflate/arm64/)、[lz77Asm32kL15V1](../corpus/lz77asm32kl15v1/fastgo_deflate/arm64/)、[lz77Asm32kL15V3](../corpus/lz77asm32kl15v3/fastgo_deflate/arm64/)、[lz77Asm32kL15V4](../corpus/lz77asm32kl15v4/fastgo_deflate/arm64/)、[lz77Asm4kL12V1](../corpus/lz77asm4kl12v1/fastgo_deflate/arm64/)、[lz77Asm4kL12V3](../corpus/lz77asm4kl12v3/fastgo_deflate/arm64/)、[lz77Asm4kL12V4](../corpus/lz77asm4kl12v4/fastgo_deflate/arm64/)、[lz77Asm4kL15V1](../corpus/lz77asm4kl15v1/fastgo_deflate/arm64/)、[lz77Asm4kL15V3](../corpus/lz77asm4kl15v3/fastgo_deflate/arm64/)、[lz77Asm4kL15V4](../corpus/lz77asm4kl15v4/fastgo_deflate/arm64/)
- **CPU 特性**：crc32、sve：lz77Asm32kL12V1、lz77Asm32kL12V3、lz77Asm32kL12V4、lz77Asm32kL15V1、lz77Asm32kL15V3、lz77Asm32kL15V4、lz77Asm4kL12V1、lz77Asm4kL12V3、lz77Asm4kL12V4、lz77Asm4kL15V1、lz77Asm4kL15V3、lz77Asm4kL15V4；asimddp：encodeTokensArchV3、encodeTokensArchV4
- **测试**：接入后 flate、deflate、gzip、zlib 全部上游测试通过。按三种组合各测了一遍：默认；ArchLevel 3 加 V3 匹配函数；V4 匹配函数。10648 个随机与损坏的输入与纯 Go 和标准库对照一致，三种组合各 90 组结果摘要与 x86 原汇编相同。
- **随机输入**：自写解压对照 60 秒 436073 次，往返对照 V1 6994 次、V3 6459 次、V4 7776 次（各约 60 秒），均无失败。上游 FuzzInflate、FuzzDeflate 各 30 秒通过，但单个输入很大，只执行了 22 次和 29 次。
- **接入时注意**：调用方必须改一处：decode_amd64.go 对应的 arm64 文件里，对汇编返回值的 switch 要加 default: err = errInvalidLookBack，否则损坏数据的非法距离会被当作成功，amd64 上游也有这个问题。cpuArchLevel 返回 0（没有 NEON）、1（NEON）、2（SVE）、3（SVE2）；接入时 2 及以上映射为 ArchLevel 4，其余映射为 0。它不检查点积指令，而 encodeTokensArchV3、encodeTokensArchV4 需要，要另外判断 cpu.ARM64.HasASIMDDP。上游还有两处 Go 代码的错误，与汇编无关：header.go 第 395 行（readLitDistLens）和第 595 行（genForDists）遇到损坏的动态块头会越界 panic，处理不可信的数据前要先改掉；级别 -2（HuffmanOnly）调用 Flush 后，输出可能解不开。压缩结果与纯 Go 版字节不同（匹配算法不同），解压后一致。

走不到的：

- [lz77Asm32kL12V3](../corpus/lz77asm32kl12v3/fastgo_deflate/arm64/)、[lz77Asm32kL12V4](../corpus/lz77asm32kl12v4/fastgo_deflate/arm64/)、[lz77Asm32kL15V3](../corpus/lz77asm32kl15v3/fastgo_deflate/arm64/)、[lz77Asm32kL15V4](../corpus/lz77asm32kl15v4/fastgo_deflate/arm64/)、[lz77Asm4kL12V3](../corpus/lz77asm4kl12v3/fastgo_deflate/arm64/)、[lz77Asm4kL12V4](../corpus/lz77asm4kl12v4/fastgo_deflate/arm64/)、[lz77Asm4kL15V3](../corpus/lz77asm4kl15v3/fastgo_deflate/arm64/)、[lz77Asm4kL15V4](../corpus/lz77asm4kl15v4/fastgo_deflate/arm64/)：上游 Go 代码只调用 V1 匹配函数；测试里换成 V3、V4 后验证过
- [encodeTokensArchV3](../corpus/encodetokensarchv3/fastgo_deflate/arm64/)：只在 ArchLevel 为 3 时调用，920B 映射为 4；测试里固定为 3 后验证过

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| deflate text 级别 1 | 6465239 | 3104489 | 2.08× |
| deflate text 级别 2 | 6166480 | 3060662 | 2.01× |
| deflate text 级别 -2 | 3243154 | 1341575 | 2.42× |
| deflate numbers 级别 1 | 9958330 | 3955104 | 2.52× |
| deflate numbers 级别 2 | 8259124 | 4278741 | 1.93× |
| deflate numbers 级别 -2 | 2928174 | 1324597 | 2.21× |
| deflate copies 级别 1 | 2719809 | 1052720 | 2.58× |
| deflate copies 级别 2 | 2856808 | 1098903 | 2.60× |
| deflate copies 级别 -2 | 4401674 | 2087570 | 2.11× |
| inflate text | 2885643 | 1159919 | 2.49× |
| inflate numbers | 4958063 | 1992900 | 2.49× |
| inflate copies | 1711433 | 756502 | 2.26× |

## intel/svr-info

- **包**：cmd/pmu2metrics（最小调用）
- **接入的函数**：[GetTSCStart/linux_svr_info](../corpus/gettscstart/svr_info/arm64/)
- **测试**：没有编译整个程序，用 tsc.go 的 GetTSCFreqMHz 做最小调用：100 万次读数不倒退，测得 100 MHz。
- **接入时注意**：arm64 上 GetTSCFreqMHz 得到的是计数器频率（920B 上是 100 MHz），不是 CPU 主频，不能拿来换算周期。GetTSCEnd 不在移植范围内，测试中用 GetTSCStart 代替。

## klauspost/compress

- **包**：huff0、zstd
- **接入的函数**：[decompress1x_main_loop](../corpus/decompress1x_main_loop/huatuo_huff0/arm64/)、[decompress4x_8b_main_loop_amd64](../corpus/decompress4x_8b_main_loop_amd64/huatuo_huff0/arm64/)、[decompress4x_main_loop_amd64](../corpus/decompress4x_main_loop_amd64/huatuo_huff0/arm64/)、[matchLen/linux_buildah_and_2_more](../corpus/matchlen/buildah_and_2_more/arm64/)、[sequenceDecs_decode](../corpus/sequencedecs_decode/huatuo_zstd/arm64/)、[sequenceDecs_decodeSync](../corpus/sequencedecs_decodesync/huatuo_zstd/arm64/)、[sequenceDecs_decodeSync_safe](../corpus/sequencedecs_decodesync_safe/huatuo_zstd/arm64/)、[sequenceDecs_decode_56](../corpus/sequencedecs_decode_56/huatuo_zstd/arm64/)、[sequenceDecs_executeSimple_amd64](../corpus/sequencedecs_executesimple_amd64/huatuo_zstd/arm64/)、[sequenceDecs_executeSimple_safe_amd64](../corpus/sequencedecs_executesimple_safe_amd64/huatuo_zstd/arm64/)
- **CPU 特性**：sve：matchLen/linux_buildah_and_2_more、sequenceDecs_decodeSync、sequenceDecs_decodeSync_safe、sequenceDecs_executeSimple_amd64、sequenceDecs_executeSimple_safe_amd64
- **测试**：接入后 huff0、zstd 全部上游测试通过，zip、fse、s2、flate、gzhttp 也通过。3 万多个随机与损坏的输入（useSafe 为 true 和 false 各一遍）与纯 Go 对照一致，60 组结果摘要与 x86 原汇编相同。
- **随机输入**：上游 FuzzDecodeAll、FuzzDecoder、huff0 FuzzCompress、FuzzDecompress1x 各 25 到 30 秒，FuzzEncoding 110 秒（12123 次，跑完全部 4719 个种子）；自写解码对照 60 秒 416163 次、往返 40 秒 9349 次、useSafe=false 40 秒 259590 次，均无失败。
- **接入时注意**：这些函数来自 ccfos/huatuo 内含的 v1.18.0，测试用的就是这个版本的 klauspost/compress。语料里还收录了较新的提交 47aca017，那里上游已自带 arm64 汇编，不需要这些移植。huff0 的三个主循环多一个宽表参数，要在 Go 侧加包装函数和 sync.Pool，写法见三个目录的 `port.json`。编码器只用到 matchLen，速度与纯 Go 相同：级别 1 时 7 种数据都相差不超过 1.5%；级别 2 时单轮波动大（两份相同的纯 Go 代码也会相差到 8%），没有稳定的快慢之分。matchLen 的前 64 字节在 Go 包装函数里逐 8 字节比较，其余才调用 SVE 汇编；全部交给汇编的话，级别 1 会比纯 Go 慢 1% 到 12%，因为匹配大多很短。Decompress1X 会把一部分提前结束的损坏输入当作正常数据，错在上游 Go 代码的 uint8 回绕，amd64 也一样。表中编码各项测的是线程 CPU 时间，取 3 轮、每轮 41 到 61 次的最小值，两边只有 matchLen 不同。

走不到的：

- [sequenceDecs_decodeSync](../corpus/sequencedecs_decodesync/huatuo_zstd/arm64/)：上游写死 const useSafe = true，公开接口只走 _safe 版本；测试里把它改为 false 后单独验证过

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| zstd decode text 1 MiB | 2797954 | 989549 | 2.83× |
| zstd decode numbers 1 MiB | 3974590 | 1306064 | 3.04× |
| zstd decode copies 1 MiB | 1329896 | 499055 | 2.66× |
| zstd encode text 1 MiB 级别 2（线程 CPU 时间） | 9543000 | 9605000 | 0.99× |
| zstd encode numbers 1 MiB 级别 2（线程 CPU 时间） | 14599000 | 14483000 | 1.01× |
| zstd encode copies 1 MiB 级别 2（线程 CPU 时间） | 3716000 | 3761000 | 0.99× |
| zstd encode text 1 MiB 级别 1（线程 CPU 时间） | 6881000 | 6883000 | 1.00× |
| zstd encode JSON 日志 1 MiB 级别 1（线程 CPU 时间） | 2808000 | 2813000 | 1.00× |
| zstd encode Go 源码 404 KiB 级别 1（线程 CPU 时间） | 1960000 | 1953000 | 1.00× |

## kubernetes-retired/contrib

- **包**：rescheduler/vendor/golang.org/x/crypto/curve25519
- **接入的函数**：[cswap/linux_bytom_and_4_more](../crypto/corpus/cswap/bytom_and_4_more/arm64/)、[freeze/linux_codeclass_and_2_more](../crypto/corpus/freeze/codeclass_and_2_more/arm64/)、[mul/linux_codeclass_and_2_more_curve25519](../crypto/corpus/mul/shared/arm64/codeclass_and_2_more_curve25519/)、[square/linux_codeclass_and_2_more](../crypto/corpus/square/codeclass_and_2_more/arm64/)、[ladderstep/linux_codeclass_and_2_more](../crypto/corpus/ladderstep/curve25519_shared/arm64/codeclass_and_2_more/)
- **测试**：vendor 里的 curve25519 与 BytomDAO/bytom 收录的代码相同，没有重复运行，测试结果见那一节，速度是同一次测量。
- **接入时注意**：接法和注意事项见 BytomDAO/bytom 的 curve25519。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| curve25519 ScalarMult（自写） | 87797 | 37690 | 2.33× |

## milvus-io/milvus

- **包**：pkg/util/distance、pkg/util/distance/asm
- **接入的函数**：[IP](../corpus/ip/milvus_asm/arm64/)、[L2](../corpus/l2/asm_shared/arm64/)
- **CPU 特性**：sve：全部函数
- **测试**：只取 distance 包，日志和错误包用最小替身，上游测试通过。CalcFloatDistance 的 L2、IP、COSINE 三种距离对照 4000 轮，误差在界内，x86 原汇编也通过同一测试。
- **接入时注意**：calc_distance_amd64.go 的 init 照抄即可。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| IPImpl 768 维 | 530.6 | 77.39 | 6.86× |
| L2Impl 768 维 | 674.9 | 76.74 | 8.79× |

## minio/highwayhash

- **包**：根目录
- **接入的函数**：[initialize/linux_highwayhash](../crypto/corpus/initialize/highwayhash/arm64/)、[updateSSE4/linux_highwayhash](../crypto/corpus/updatesse4/highwayhash/arm64/)、[finalizeSSE4/linux_highwayhash](../crypto/corpus/finalizesse4/highwayhash/arm64/)
- **测试**：全部测试（含官方测试向量）在 920B 上通过。对照测试一致，与 x86 原汇编也一致；另在 920B 上比较了移植版与纯 Go 的 49 万个用例，全部一致。输入覆盖 0 到 1299 的每个长度、任意切分写入、中途取摘要和复位后重用。
- **接入时注意**：把 highwayhash_arm64.go 的 initialize、update、finalize 改为调用移植版即可。移植版只用基本 NEON 指令，上游自带的 arm64 构建在 920B 上走 SVE 版。

| 基准 | 纯 Go ns | 上游 arm64 ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|---:|
| BenchmarkWrite_8 | 9.639 | 6.769 | 6.175 | 1.56× |
| BenchmarkWrite_16 | 15.58 | 8.646 | 8.529 | 1.83× |
| BenchmarkWrite_64 | 41.55 | 15.72 | 14.01 | 2.97× |
| BenchmarkWrite_1K | 628.7 | 198.5 | 158.8 | 3.96× |
| BenchmarkWrite_8K | 5017 | 1557 | 1236 | 4.06× |
| BenchmarkSum64_8 | 139.1 | 62.43 | 58.65 | 2.37× |
| BenchmarkSum64_16 | 139.9 | 64.15 | 61.18 | 2.29× |
| BenchmarkSum64_64 | 146.4 | 57.8 | 54.16 | 2.70× |
| BenchmarkSum64_1K | 734.7 | 241.9 | 198.6 | 3.70× |
| BenchmarkSum64_8K | 5140 | 1609 | 1279 | 4.02× |
| BenchmarkSum256_8 | 276.4 | 97.97 | 96.03 | 2.88× |
| BenchmarkSum256_64 | 283.1 | 93.99 | 93.43 | 3.03× |
| BenchmarkSum256_1K | 871.8 | 279 | 238 | 3.66× |
| BenchmarkSum256_8K | 5271 | 1647 | 1316 | 4.01× |
| BenchmarkSum256_1M | 643175 | 200903 | 158469 | 4.06× |

## minio/simdjson-go

- **包**：根目录
- **接入的函数**：[finalize_structurals](../corpus/fn__finalize_structurals/simdjson_go_simdjson/arm64/)、[find_newline_delimiters](../corpus/fn__find_newline_delimiters/simdjson_go_simdjson/arm64/)、[find_quote_mask_and_bits](../corpus/fn__find_quote_mask_and_bits/simdjson_go_simdjson/arm64/)、[find_whitespace_and_structurals](../corpus/fn__find_whitespace_and_structurals/simdjson_go_simdjson/arm64/)、[flatten_bits_incremental](../corpus/fn__flatten_bits_incremental/simdjson_go_simdjson/arm64/)、[init_newline_delimiters_avx512](../corpus/fn__init_newline_delimiters_avx512/simdjson_go_simdjson/arm64/)、[init_odd_backslash_sequences_avx512](../corpus/fn__init_odd_backslash_sequences_avx512/simdjson_go_simdjson/arm64/)、[init_quote_mask_and_bits_avx512](../corpus/fn__init_quote_mask_and_bits_avx512/simdjson_go_simdjson/arm64/)、[init_whitespace_and_structurals_avx512](../corpus/fn__init_whitespace_and_structurals_avx512/simdjson_go_simdjson/arm64/)
- **CPU 特性**：pmull：find_quote_mask_and_bits、flatten_bits_incremental、init_quote_mask_and_bits_avx512；sve：flatten_bits_incremental
- **测试**：接入后全部上游测试通过，只有 TestNdjsonCountWhere/2 要联网下载数据，跳过了。按三种方式各测一遍：默认、逐个调用各函数、逐个调用 AVX-512 版对应的函数。235641 个文档与标准库对照一致，58 组结果摘要（含全部 testdata 文件）与 x86 原汇编相同。
- **随机输入**：上游 FuzzParse 110 秒 239995 次、FuzzCorrect 180 秒 195569 次、FuzzSerialize 330 秒 405210 次，自写标准库对照 60 秒 365634 次，均无失败。
- **接入时注意**：上游没有纯 Go 实现，表中的纯 Go 是把第一阶段换成 Go、其余代码相同的版本。parse_string 没有移植，要另写一个 Go 版本才能在 arm64 上编译运行，表中两列都用这个 Go 版本。运行条件要由检查 AVX2 等改为检查 SVE 和 PMULL。上游接受部分非法的 \u 十六进制字符（0x20 到 0x2f），并把孤立代理项原样写成三字节，移植版与它相同。

走不到的：

- [finalize_structurals](../corpus/fn__finalize_structurals/simdjson_go_simdjson/arm64/)、[find_newline_delimiters](../corpus/fn__find_newline_delimiters/simdjson_go_simdjson/arm64/)、[find_quote_mask_and_bits](../corpus/fn__find_quote_mask_and_bits/simdjson_go_simdjson/arm64/)、[find_whitespace_and_structurals](../corpus/fn__find_whitespace_and_structurals/simdjson_go_simdjson/arm64/)、[init_newline_delimiters_avx512](../corpus/fn__init_newline_delimiters_avx512/simdjson_go_simdjson/arm64/)、[init_odd_backslash_sequences_avx512](../corpus/fn__init_odd_backslash_sequences_avx512/simdjson_go_simdjson/arm64/)、[init_quote_mask_and_bits_avx512](../corpus/fn__init_quote_mask_and_bits_avx512/simdjson_go_simdjson/arm64/)、[init_whitespace_and_structurals_avx512](../corpus/fn__init_whitespace_and_structurals_avx512/simdjson_go_simdjson/arm64/)：公开接口调用的是 flatten_bits_incremental 目录里的 _find_structural_bits_in_slice，它已包含这一步；测试里改为逐个调用后验证过

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| Parse twitter | 1373239 | 944847 | 1.45× |
| Parse citm_catalog | 3311848 | 1839432 | 1.80× |
| Parse canada | 11962189 | 11125282 | 1.08× |
| Parse gsoc-2018 | 5962134 | 4068590 | 1.47× |
| Parse payload-small | 1221 | 944.8 | 1.29× |

## mit-dci/lit

- **包**：crypto/fastsha256
- **接入的函数**：[block/linux_cfssl_sha256](../crypto/corpus/block/shared/arm64/cfssl_sha256/)
- **CPU 特性**：sha2：全部函数
- **测试**：fastsha256 自带的测试在 920B 上通过，整个项目没有编译。对照测试一致，与 x86 原汇编也一致。改错检查通过。
- **接入时注意**：上游的 amd64 版按 AVX2、AVX、SSSE3 分别选函数，arm64 上只需一个 block。与 cloudflare/cfssl 的 sha256 共用同一个移植。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| fastsha256 8KB | 42690 | 4908 | 8.70× |

## mit-pdos/biscuit

### crypto/rc4、crypto/aes、crypto/elliptic、vendor/golang_org/x/crypto/curve25519

- **接入的函数**：[aesEncBlock](../crypto/corpus/aesencblock/aes_shared/arm64/)、[xorKeyStream](../crypto/corpus/xorkeystream/rc4_shared/arm64/)、[p256Mul](../crypto/corpus/p256mul/elliptic_shared/arm64/)、[p256Sqr](../crypto/corpus/p256sqr/elliptic_shared/arm64/)、[p256SelectBase](../crypto/corpus/p256selectbase/elliptic_shared/arm64/)、[cswap/linux_bytom_and_4_more](../crypto/corpus/cswap/bytom_and_4_more/arm64/)、[freeze/linux_codeclass_and_2_more](../crypto/corpus/freeze/codeclass_and_2_more/arm64/)、[mul/linux_codeclass_and_2_more_curve25519](../crypto/corpus/mul/shared/arm64/codeclass_and_2_more_curve25519/)、[square/linux_codeclass_and_2_more](../crypto/corpus/square/codeclass_and_2_more/arm64/)、[ladderstep/linux_codeclass_and_2_more](../crypto/corpus/ladderstep/curve25519_shared/arm64/codeclass_and_2_more/)
- **CPU 特性**：aes：aesEncBlock
- **测试**：这是内核项目，不能整体编译。它的 rc4、aes、elliptic 汇编和 P-256 的分派代码与 zboya/golang_runtime_reading 收录的相同（aes_gcm.go 只多一个 tagSize 参数），所以没有单独运行，测试结果见那一节，速度也是同一次测量。curve25519 的代码与 BytomDAO/bytom 收录的相同，没有重复运行，测试、接法和注意事项见那一节，速度是同一次测量。
- **接入时注意**：见 zboya/golang_runtime_reading 一节。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| crypto/rc4 BenchmarkRC4_1K | 3888 | 1506 | 2.58× |
| crypto/elliptic BenchmarkBaseMultP256 | 175792 | 18599 | 9.45× |
| curve25519 ScalarMult（自写） | 87797 | 37690 | 2.33× |

### crypto/md5、crypto/sha256、crypto/sha512

- **接入的函数**：[block/linux_biscuit_and_golang_runtime_reading_md5](../crypto/corpus/block/shared/arm64/biscuit_and_golang_runtime_reading_md5/)、[block/linux_biscuit_and_2_more_sha256](../crypto/corpus/block/shared/arm64/biscuit_and_2_more_sha256/)、[block/linux_biscuit_and_2_more_sha512](../crypto/corpus/block/shared/arm64/biscuit_and_2_more_sha512/)
- **CPU 特性**：sha2：block/linux_biscuit_and_2_more_sha256；sha512：block/linux_biscuit_and_2_more_sha512
- **测试**：biscuit 是跑在裸机上的内核，不能在进程里运行，所以把它修改过的 Go 1.10 标准库里的三个包取出来单独编译。包自带的测试在 920B 上通过。对照测试一致，与 x86 原汇编也一致。改错检查通过。
- **接入时注意**：上游内核只支持 amd64，这里只说明三个哈希包本身可以换。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| md5 8KB | 20810 | 12930 | 1.61× |
| sha256 8KB | 42690 | 4889 | 8.73× |
| sha512 8KB | 29950 | 8294 | 3.61× |

### runtime（最小调用）

- **接入的函数**：[And64](../corpus/and64/biscuit_runtime/arm64/)、[Or64](../corpus/or64/biscuit_runtime/arm64/)、[Store64](../corpus/store64/biscuit_runtime/arm64/)、[Lfence](../corpus/lfence/biscuit_runtime/arm64/)、[Mfence](../corpus/mfence/biscuit_runtime/arm64/)、[Sfence](../corpus/sfence/biscuit_runtime/arm64/)、[Objscmp](../corpus/objscmp/biscuit_runtime/arm64/)、[sysMmap/linux_biscuit/standalone](../corpus/sysmmap/biscuit/arm64/)、[sysMunmap/linux_biscuit/standalone](../corpus/sysmunmap/biscuit/arm64/)
- **CPU 特性**：atomics：And64、Or64
- **测试**：内核不能在进程里运行，按 os_linux.go 的 Greserve、robcentral 和 tlb_shootdown，以及 cgo_mmap.go 的 mmap、munmap 写最小调用：预留 20 万轮，与 Go 的结果一致；8 个线程各 2 万轮置位清位，没有丢失；映射匿名内存和文件、4 种错误码、munmap 出错时触发异常，都符合约定。
- **接入时注意**：biscuit 本身只支持 amd64。mmap 的偏移必须是系统页大小的整数倍。

走不到的：

- [Store64](../corpus/store64/biscuit_runtime/arm64/)、[And64](../corpus/and64/biscuit_runtime/arm64/)、[Lfence](../corpus/lfence/biscuit_runtime/arm64/)、[Mfence](../corpus/mfence/biscuit_runtime/arm64/)、[Sfence](../corpus/sfence/biscuit_runtime/arm64/)：语料只收了 biscuit 的 Go 分支，没有内核目录，在其中找不到调用；测试按 tlb_shootdown 的写法调用

## monetr/monetr

- **包**：server/internal/calc、server/similar、server/recurring
- **接入的函数**：[EuclideanDistance32](../corpus/euclideandistance32/monetr_calc/arm64/)、[EuclideanDistance64](../corpus/euclideandistance64/monetr_calc/arm64/)、[FastFourierTransform](../corpus/fastfouriertransform/monetr_calc/arm64/)、[InverseFastFourierTransform](../corpus/inversefastfouriertransform/monetr_calc/arm64/)、[sparseDot32Scalar_AVX](../corpus/fn__sparsedot32scalar_avx/monetr_calc/arm64/)、[SparseNeighbors32](../corpus/sparseneighbors32/monetr_calc/arm64/)
- **CPU 特性**：sve：EuclideanDistance32、EuclideanDistance64、sparseDot32Scalar_AVX、SparseNeighbors32；fcma：FastFourierTransform、InverseFastFourierTransform
- **测试**：calc、similar、recurring 三个包的测试全部通过；为了单独编译，testutils 和币种数据换成了最小替身，go.mod 的 Go 版本从 1.27.4 降到 1.26。上游只在 amd64 编译的欧氏距离、FFT、稀疏向量测试，改接到 arm64 函数上也通过。公开函数与纯 Go 对照 2 万轮随机和特殊值，稀疏函数的结果摘要与 x86 原汇编相同，FFT 误差不超过输入 1-范数的 1e-15。
- **接入时注意**：建议只接 SparseNeighbors32，不接 SparseDot32：条目很少时 SparseDot32 比纯 Go 慢。上游许可证是 FSL，移植按语义重写。normalizeVector 系列没有移植。

走不到的：

- [EuclideanDistance64](../corpus/euclideandistance64/monetr_calc/arm64/)：只有 calc 自己的测试调用
- [sparseDot32Scalar_AVX](../corpus/fn__sparsedot32scalar_avx/monetr_calc/arm64/)：SparseDot32 只有测试调用，业务代码用的是 SparseNeighbors32

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| calc.FastFourierTransform 4096 点 | 43145 | 30327 | 1.42× |
| calc.EuclideanDistance32 1024 个 | 714.4 | 90.67 | 7.88× |
| calc.SparseNeighbors32 1000 个向量 | 4650 | 3940 | 1.18× |
| calc.SparseDot32 5 项 | 6.561 | 11.47 | 0.57× |

## Netflix/rend

- **包**：metrics
- **接入的函数**：[lzcnt](../corpus/lzcnt/rend_metrics/arm64/)
- **测试**：上游测试通过。20 万个输入与 bits.LeadingZeros64 相同，直方图分桶的结果摘要与 x86 原汇编相同。
- **接入时注意**：不建议接：直接用 bits.LeadingZeros64，编译器会内联，比调用汇编快。

## nlpodyssey/spago

- **包**：mat、mat/internal/matfuncs、mat/internal/f32/asm32、mat/internal/f64/asm64
- **接入的函数**：[Add32](../corpus/add32/spago_matfuncs/arm64/)、[Add64](../corpus/add64/spago_matfuncs/arm64/)、[Sub32](../corpus/sub32/spago_matfuncs/arm64/)、[Sub64](../corpus/sub64/spago_matfuncs/arm64/)、[Div32](../corpus/div32/spago_matfuncs/arm64/)、[Div64](../corpus/div64/spago_matfuncs/arm64/)、[MulConst32](../corpus/mulconst32/spago_matfuncs/arm64/)、[MulConst64](../corpus/mulconst64/spago_matfuncs/arm64/)、[AddConst32](../corpus/addconst32/spago_matfuncs/arm64/)、[AddConst64](../corpus/addconst64/spago_matfuncs/arm64/)、[Sum32](../corpus/sum32/spago_matfuncs/arm64/)、[Sum64](../corpus/sum64/shared/arm64/default/)、[DotProd32](../corpus/dotprod32/spago_matfuncs/arm64/)、[DotProd64](../corpus/dotprod64/spago_matfuncs/arm64/)、[Exp32](../corpus/exp32/spago_matfuncs/arm64/)、[Log32](../corpus/log32/spago_matfuncs/arm64/)、[Add/linux_gonum_f64](../corpus/add/gonum_f64/arm64/)、[AddConst/linux_gonum_f64](../corpus/addconst/gonum_f64/arm64/)、[AxpyInc/linux_gonum_f64](../corpus/axpyinc/shared/arm64/gonum_f64/)、[AxpyIncTo/linux_gonum_f64](../corpus/axpyincto/shared/arm64/gonum_f64/)、[AxpyUnitary/linux_gonum_f64](../corpus/axpyunitary/shared/arm64/gonum_f64/)、[AxpyUnitaryTo/linux_gonum_f64](../corpus/axpyunitaryto/shared/arm64/gonum_f64/)、[CumProd/linux_gonum_f64](../corpus/cumprod/gonum_f64/arm64/)、[CumSum/linux_gonum_f64](../corpus/cumsum/gonum_f64/arm64/)、[Div/linux_gonum_f64](../corpus/div/gonum_f64/arm64/)、[DivTo/linux_gonum_f64](../corpus/divto/gonum_f64/arm64/)、[DotInc/linux_gonum_f64](../corpus/dotinc/shared/arm64/gonum_f64/)、[DotUnitary/linux_gonum_f64](../corpus/dotunitary/gonum_f64/arm64/)、[GemvN/linux_gonum_f64](../corpus/gemvn/gonum_f64/arm64/)、[GemvT/linux_gonum_f64](../corpus/gemvt/gonum_f64/arm64/)、[Ger/linux_gonum_f64](../corpus/ger/shared/arm64/gonum_f64/)、[L1Dist/linux_gonum_f64](../corpus/l1dist/gonum_f64/arm64/)、[L1Norm/linux_gonum_f64](../corpus/l1norm/gonum_f64/arm64/)、[L1NormInc/linux_gonum_f64](../corpus/l1norminc/gonum_f64/arm64/)、[LinfDist/linux_gonum_f64](../corpus/linfdist/gonum_f64/arm64/)、[ScalInc/linux_gonum_f64](../corpus/scalinc/gonum_f64/arm64/)、[ScalIncTo/linux_gonum_f64](../corpus/scalincto/gonum_f64/arm64/)、[Sum/linux_gonum_f64](../corpus/sum/shared/arm64/gonum_f64/)、[AxpyInc/linux_gonum_f32](../corpus/axpyinc/shared/arm64/gonum_f32/)、[AxpyIncTo/linux_gonum_f32](../corpus/axpyincto/shared/arm64/gonum_f32/)、[AxpyUnitary/linux_gonum_f32](../corpus/axpyunitary/shared/arm64/gonum_f32/)、[AxpyUnitaryTo/linux_gonum_f32](../corpus/axpyunitaryto/shared/arm64/gonum_f32/)、[DdotInc/linux_gonum_f32](../corpus/ddotinc/gonum_f32/arm64/)、[DotInc/linux_gonum_f32](../corpus/dotinc/shared/arm64/gonum_f32/)、[Ger/linux_gonum_f32](../corpus/ger/shared/arm64/gonum_f32/)、[Sum/linux_gonum_f32](../corpus/sum/shared/arm64/gonum_f32/)
- **CPU 特性**：sve：27 个函数，见 [index.csv](../index.csv) 的“需要的 CPU 特性”一列
- **测试**：全部 46 个有测试的包，原样和接入后都在 920B 上通过。matfuncs 的导出函数与纯 Go 对照 12000 轮（两种宽度、不对齐、原地、NaN、Inf、非规格化数），逐元素函数和 Exp32、Log32 的结果摘要与 x86 原汇编相同，asm64 的 Add、Div、DivTo、LinfDist 也相同。mat.Dense 的 Exp、Log、Softmax 另写测试，确认走到汇编。
- **接入时注意**：Exp32、Log32 每次只处理 8 个元素，要照抄 exp_amd64.go、log_amd64.go 的外层循环，尾部用纯 Go。log_amd64.go 把 0 的结果改成 -Inf 的那段循环不要照抄：它漏掉末尾几个元素，长度 8 时完全不执行，得到 NaN；应对汇编处理过的每个元素都检查，原地计算时要先记下哪些是 0。Exp32 对 NaN 和大于 88.376 的输入返回 2.4e38，与 amd64 相同，与纯 Go 不同。长度 8 时加法与纯 Go 持平，点积比纯 Go 慢。

走不到的：

- [Add/linux_gonum_f64](../corpus/add/gonum_f64/arm64/)、[AddConst/linux_gonum_f64](../corpus/addconst/gonum_f64/arm64/)、[AxpyInc/linux_gonum_f64](../corpus/axpyinc/shared/arm64/gonum_f64/)、[AxpyIncTo/linux_gonum_f64](../corpus/axpyincto/shared/arm64/gonum_f64/)、[CumProd/linux_gonum_f64](../corpus/cumprod/gonum_f64/arm64/)、[Div/linux_gonum_f64](../corpus/div/gonum_f64/arm64/)、[DivTo/linux_gonum_f64](../corpus/divto/gonum_f64/arm64/)、[DotInc/linux_gonum_f64](../corpus/dotinc/shared/arm64/gonum_f64/)、[DotUnitary/linux_gonum_f64](../corpus/dotunitary/gonum_f64/arm64/)、[GemvT/linux_gonum_f64](../corpus/gemvt/gonum_f64/arm64/)、[Ger/linux_gonum_f64](../corpus/ger/shared/arm64/gonum_f64/)、[L1Dist/linux_gonum_f64](../corpus/l1dist/gonum_f64/arm64/)、[L1Norm/linux_gonum_f64](../corpus/l1norm/gonum_f64/arm64/)、[L1NormInc/linux_gonum_f64](../corpus/l1norminc/gonum_f64/arm64/)、[LinfDist/linux_gonum_f64](../corpus/linfdist/gonum_f64/arm64/)、[ScalInc/linux_gonum_f64](../corpus/scalinc/gonum_f64/arm64/)、[ScalIncTo/linux_gonum_f64](../corpus/scalincto/gonum_f64/arm64/)、[Sum/linux_gonum_f64](../corpus/sum/shared/arm64/gonum_f64/)、[AxpyInc/linux_gonum_f32](../corpus/axpyinc/shared/arm64/gonum_f32/)、[AxpyIncTo/linux_gonum_f32](../corpus/axpyincto/shared/arm64/gonum_f32/)、[DdotInc/linux_gonum_f32](../corpus/ddotinc/gonum_f32/arm64/)、[DotInc/linux_gonum_f32](../corpus/dotinc/shared/arm64/gonum_f32/)、[Ger/linux_gonum_f32](../corpus/ger/shared/arm64/gonum_f32/)、[Sum/linux_gonum_f32](../corpus/sum/shared/arm64/gonum_f32/)：mat 包没有调用，只有 asm32、asm64 自己的测试直接调用

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| matfuncs.DotProd32 1000 个 | 684.2 | 69.43 | 9.85× |
| matfuncs.Exp32 1000 个 | 11978 | 1774 | 6.75× |
| matfuncs.Log32 1000 个 | 11883 | 3145 | 3.78× |

## okx/go-wallet-sdk

- **包**：crypto/go-ethereum/crypto/bls12381
- **接入的函数**：[add/linux_quorum_and_go_wallet_sdk_bls12381](../crypto/corpus/add/shared/arm64/quorum_and_go_wallet_sdk_bls12381/)、[addAssign/linux_quorum_and_go_wallet_sdk_bls12381](../crypto/corpus/addassign/shared/arm64/quorum_and_go_wallet_sdk_bls12381/)、[double/linux_quorum_and_go_wallet_sdk_bls12381](../crypto/corpus/double/shared/arm64/quorum_and_go_wallet_sdk_bls12381/)、[doubleAssign/linux_quorum_and_go_wallet_sdk_bls12381](../crypto/corpus/doubleassign/shared/arm64/quorum_and_go_wallet_sdk_bls12381/)、[sub/linux_quorum_and_go_wallet_sdk_bls12381](../crypto/corpus/sub/shared/arm64/quorum_and_go_wallet_sdk_bls12381/)、[subAssign/linux_quorum_and_go_wallet_sdk_bls12381](../crypto/corpus/subassign/shared/arm64/quorum_and_go_wallet_sdk_bls12381/)、[neg/linux_quorum_and_go_wallet_sdk_bls12381](../crypto/corpus/fn_neg/shared/arm64/quorum_and_go_wallet_sdk_bls12381/)、[laddAssign/linux_quorum_and_go_wallet_sdk_bls12381](../crypto/corpus/laddassign/quorum_and_go_wallet_sdk_bls12381/arm64/)、[lsubAssign/linux_quorum_and_go_wallet_sdk_bls12381](../crypto/corpus/lsubassign/quorum_and_go_wallet_sdk_bls12381/arm64/)、[mul/linux_quorum_and_go_wallet_sdk_bls12381](../crypto/corpus/mul/shared/arm64/quorum_and_go_wallet_sdk_bls12381/)、[ladd](../crypto/corpus/ladd/bls12381_shared/arm64/)、[ldouble](../crypto/corpus/ldouble/bls12381_shared/arm64/)
- **测试**：没有运行：这个包没有自带测试，源码去掉回车符后，除空行和一处导入路径外与 Consensys-inc-archive/quorum 的 crypto/bls12381 相同，测试结果见那一节。
- **接入时注意**：接法与 quorum 相同。在仓库里没有找到导入这个包的代码。

## parquet-go/parquet-go

- **包**：根目录、bloom、bloom/xxhash、encoding/bytestreamsplit、encoding/delta、encoding/rle、hashprobe/aeshash、internal/bytealg、sparse
- **接入的函数**：[Count](../corpus/count/parquet_go_bytealg/arm64/)、[Hash128/linux_parquet_go_aeshash](../crypto/corpus/hash128/shared/arm64/parquet_go_aeshash/)、[Hash32](../crypto/corpus/hash32/parquet_go_aeshash/arm64/)、[Hash64/linux_parquet_go_aeshash](../crypto/corpus/hash64/parquet_go_aeshash/arm64/)、[MultiSum64Uint128](../corpus/multisum64uint128/parquet_go_xxhash/arm64/)、[MultiSum64Uint16](../corpus/multisum64uint16/parquet_go_xxhash/arm64/)、[MultiSum64Uint32](../corpus/multisum64uint32/parquet_go_xxhash/arm64/)、[MultiSum64Uint64](../corpus/multisum64uint64/parquet_go_xxhash/arm64/)、[MultiSum64Uint8](../corpus/multisum64uint8/parquet_go_xxhash/arm64/)、[Sum64/linux_parquet_go](../corpus/sum64/shared/arm64/parquet_go/)、[blockBitWidthsInt32AVX2](../corpus/blockbitwidthsint32avx2/parquet_go_delta/arm64/)、[blockBitWidthsInt64AVX2](../corpus/blockbitwidthsint64avx2/parquet_go_delta/arm64/)、[blockCheck](../corpus/blockcheck/parquet_go_bloom/arm64/)、[blockDeltaInt32AVX2](../corpus/blockdeltaint32avx2/parquet_go_delta/arm64/)、[blockDeltaInt64AVX2](../corpus/blockdeltaint64avx2/parquet_go_delta/arm64/)、[blockInsert](../corpus/blockinsert/parquet_go_bloom/arm64/)、[blockMinInt32AVX2](../corpus/blockminint32avx2/parquet_go_delta/arm64/)、[blockMinInt64AVX2](../corpus/blockminint64avx2/parquet_go_delta/arm64/)、[blockSubInt32AVX2](../corpus/blocksubint32avx2/parquet_go_delta/arm64/)、[blockSubInt64AVX2](../corpus/blocksubint64avx2/parquet_go_delta/arm64/)、[broadcastAVX2](../corpus/broadcastavx2/parquet_go_bytealg/arm64/)、[broadcastRangeInt32AVX2](../corpus/broadcastrangeint32avx2/parquet_go_parquet/arm64/)、[combinedBoundsFloat32](../corpus/combinedboundsfloat32/parquet_go_parquet/arm64/)、[combinedBoundsFloat64](../corpus/combinedboundsfloat64/parquet_go_parquet/arm64/)、[combinedBoundsInt32](../corpus/combinedboundsint32/parquet_go_parquet/arm64/)、[combinedBoundsInt64/avx512](../corpus/combinedboundsint64/parquet_go_parquet/arm64/avx512/)、[combinedBoundsInt64/default](../corpus/combinedboundsint64/parquet_go_parquet/arm64/default/)、[combinedBoundsUint32](../corpus/combinedboundsuint32/parquet_go_parquet/arm64/)、[combinedBoundsUint64](../corpus/combinedboundsuint64/parquet_go_parquet/arm64/)、[decodeBlockInt32](../corpus/decodeblockint32/parquet_go_delta/arm64/)、[decodeBlockInt64Default](../corpus/decodeblockint64default/parquet_go_delta/arm64/)、[decodeByteArrayAVX2](../corpus/decodebytearrayavx2/parquet_go_delta/arm64/)、[decodeByteArrayAVX2x128bits](../corpus/decodebytearrayavx2x128bits/parquet_go_delta/arm64/)、[decodeByteArrayLengths](../corpus/decodebytearraylengths/parquet_go_delta/arm64/)、[decodeByteArrayOffsets](../corpus/decodebytearrayoffsets/parquet_go_delta/arm64/)、[decodeBytesBitpackBMI2](../corpus/decodebytesbitpackbmi2/parquet_go_rle/arm64/)、[decodeDouble](../corpus/decodedouble/parquet_go_bytestreamsplit/arm64/)、[decodeFloat](../corpus/decodefloat/parquet_go_bytestreamsplit/arm64/)、[dictionaryBoundsBE128](../corpus/dictionaryboundsbe128/parquet_go_parquet/arm64/)、[dictionaryBoundsFloat32](../corpus/dictionaryboundsfloat32/parquet_go_parquet/arm64/)、[dictionaryBoundsFloat64](../corpus/dictionaryboundsfloat64/parquet_go_parquet/arm64/)、[dictionaryBoundsInt32](../corpus/dictionaryboundsint32/parquet_go_parquet/arm64/)、[dictionaryBoundsInt64](../corpus/dictionaryboundsint64/parquet_go_parquet/arm64/)、[dictionaryBoundsUint32](../corpus/dictionaryboundsuint32/parquet_go_parquet/arm64/)、[dictionaryBoundsUint64](../corpus/dictionaryboundsuint64/parquet_go_parquet/arm64/)、[encodeByteArrayLengths](../corpus/encodebytearraylengths/parquet_go_delta/arm64/)、[encodeByteArraySuffixesAVX2](../corpus/encodebytearraysuffixesavx2/parquet_go_delta/arm64/)、[encodeBytesBitpackBMI2](../corpus/encodebytesbitpackbmi2/parquet_go_rle/arm64/)、[encodeDouble](../corpus/encodedouble/parquet_go_bytestreamsplit/arm64/)、[encodeFloat](../corpus/encodefloat/parquet_go_bytestreamsplit/arm64/)、[encodeInt32Bitpack1to16bitsAVX2](../corpus/encodeint32bitpack1to16bitsavx2/parquet_go_rle/arm64/)、[encodeInt32IndexEqual8Contiguous](../corpus/encodeint32indexequal8contiguous/parquet_go_rle/arm64/)、[encodeMiniBlockInt32Default](../corpus/encodeminiblockint32default/parquet_go_delta/arm64/)、[encodeMiniBlockInt32x1bitAVX2](../corpus/encodeminiblockint32x1bitavx2/parquet_go_delta/arm64/)、[encodeMiniBlockInt32x2bitsAVX2](../corpus/encodeminiblockint32x2bitsavx2/parquet_go_delta/arm64/)、[encodeMiniBlockInt32x32bitsAVX2](../corpus/encodeminiblockint32x32bitsavx2/parquet_go_delta/arm64/)、[encodeMiniBlockInt32x3to16bitsAVX2](../corpus/encodeminiblockint32x3to16bitsavx2/parquet_go_delta/arm64/)、[encodeMiniBlockInt64Default](../corpus/encodeminiblockint64default/parquet_go_delta/arm64/)、[encodeMiniBlockInt64x1bitAVX2](../corpus/encodeminiblockint64x1bitavx2/parquet_go_delta/arm64/)、[encodeMiniBlockInt64x2bitsAVX2](../corpus/encodeminiblockint64x2bitsavx2/parquet_go_delta/arm64/)、[encodeMiniBlockInt64x64bitsAVX2](../corpus/encodeminiblockint64x64bitsavx2/parquet_go_delta/arm64/)、[filterCheck](../corpus/filtercheck/parquet_go_bloom/arm64/)、[filterInsert](../corpus/filterinsert/parquet_go_bloom/arm64/)、[filterInsertBulk](../corpus/filterinsertbulk/parquet_go_bloom/arm64/)、[gather128](../corpus/gather128/parquet_go_sparse/arm64/)、[gather32AVX2](../corpus/gather32avx2/parquet_go_sparse/arm64/)、[gather64AVX2](../corpus/gather64avx2/parquet_go_sparse/arm64/)、[gatherBits](../corpus/gatherbits/parquet_go_sparse/arm64/)、[maxBE128](../corpus/maxbe128/parquet_go_parquet/arm64/)、[maxFloat32](../corpus/maxfloat32/parquet_go_parquet/arm64/)、[maxFloat64](../corpus/maxfloat64/parquet_go_parquet/arm64/)、[maxInt32](../corpus/maxint32/parquet_go_parquet/arm64/)、[maxInt64](../corpus/maxint64/parquet_go_parquet/arm64/)、[maxUint32](../corpus/maxuint32/parquet_go_parquet/arm64/)、[maxUint64](../corpus/maxuint64/parquet_go_parquet/arm64/)、[minBE128](../corpus/minbe128/parquet_go_parquet/arm64/)、[minFloat32](../corpus/minfloat32/parquet_go_parquet/arm64/)、[minFloat64](../corpus/minfloat64/parquet_go_parquet/arm64/)、[minInt32](../corpus/minint32/parquet_go_parquet/arm64/)、[minInt64](../corpus/minint64/parquet_go_parquet/arm64/)、[minUint32](../corpus/minuint32/parquet_go_parquet/arm64/)、[minUint64](../corpus/minuint64/parquet_go_parquet/arm64/)、[orderOfFloat32](../corpus/orderoffloat32/parquet_go_parquet/arm64/)、[orderOfFloat64](../corpus/orderoffloat64/parquet_go_parquet/arm64/)、[orderOfInt32](../corpus/orderofint32/parquet_go_parquet/arm64/)、[orderOfInt64](../corpus/orderofint64/parquet_go_parquet/arm64/)、[orderOfUint32](../corpus/orderofuint32/parquet_go_parquet/arm64/)、[orderOfUint64](../corpus/orderofuint64/parquet_go_parquet/arm64/)、[validatePrefixAndSuffixLengthValuesAVX2](../corpus/validateprefixandsuffixlengthvaluesavx2/parquet_go_delta/arm64/)
- **CPU 特性**：sve：45 个函数，见 [index.csv](../index.csv) 的“需要的 CPU 特性”一列；aes：Hash128/linux_parquet_go_aeshash、Hash32、Hash64/linux_parquet_go_aeshash
- **测试**：920B 上先原样跑上游全套测试，全部通过；接入 89 个 arm64 函数后再跑全套，25 个有测试的包全部通过。对照测试覆盖编码解码、布隆过滤器、哈希表、页和字典的边界、读写整个文件、损坏的文件，约 289 万条记录，没有差异（输入不含 NaN，不比较浮点零的符号和错误文字里的数字）。改错检查：81 个函数的错误被测试发现；Hash64 和 validatePrefixAndSuffixLengthValuesAVX2 改错后结果不变，只用计数确认会被调用；minFloat32、minFloat64、maxFloat32、maxFloat64 只由内存缓冲区的 ColumnIndex 调用，用 3000 个随机缓冲区（含 NaN）与 slices.Min、slices.Max 对照，结果相同；其余 2 个走不到。
- **随机输入**：上游 39 个 fuzz 目标各跑 20 或 30 秒，33 个没有发现问题，6 个提前停止：FuzzEncodeFloat、FuzzEncodeDouble 是测试自己用 == 比较 NaN，bitpacked 的 FuzzEncodeLevels 在纯 Go 版也失败；RLE 的 3 个超出 5 GB 内存限制，纯 Go 版同样跑不下去，所以这 3 个几乎没有测到东西。另有同时比较两个版本的 fuzz 跑 60 秒、17164 次，没有差异。
- **接入时注意**：接法：*_purego.go 等文件排除 arm64，另写与 *_amd64.go 对应的 *_arm64.go。移植的函数不需要 amd64 那样的 64 字节填充，DELTA_BYTE_ARRAY 可以整页交给汇编，不必留最后 64 字节给 Go 循环。哈希表接上 aeshash 的三个单值函数后比纯 Go 慢约一成（见 hashprobe Uint32Table），因为批量函数 MultiHash* 没有 arm64 版，只能逐个调用；要速度就让 aeshash.Enabled 在 arm64 上返回 false，继续用 wyhash。上游还有几个函数不在语料里，仍是纯 Go：nullIndex*、dictionaryLookup*、writePointersBE128、multiProbe*、aeshash 和 wyhash 的 MultiHash*。各页的边界按降序排列、其中又有 NaN 时，浮点列索引的 BoundaryOrder 移植版写 UNORDERED，纯 Go 版写 DESCENDING；amd64 原版的结果还取决于有没有 AVX-512（见 [port-defects.md](port-defects.md)）。边界值为零时正负号可能不同。整文件读写的时间大多花在内存分配上，提升只有一到三成。

走不到的：

- [combinedBoundsFloat32](../corpus/combinedboundsfloat32/parquet_go_parquet/arm64/)、[combinedBoundsFloat64](../corpus/combinedboundsfloat64/parquet_go_parquet/arm64/)：浮点页的 Bounds 用自己的跳过 NaN 的 Go 循环，这个函数只有上游测试直接调用

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| DELTA_BINARY_PACKED EncodeInt32 10000 | 57314 | 9914 | 5.78× |
| DELTA_BINARY_PACKED EncodeInt64 10000 | 60350 | 16768 | 3.60× |
| DELTA_BINARY_PACKED DecodeInt32 10000 | 13400 | 10072 | 1.33× |
| DELTA_BINARY_PACKED DecodeInt64 10000 | 13608 | 12342 | 1.10× |
| DELTA_BYTE_ARRAY Encode 10000 | 454248 | 234135 | 1.94× |
| DELTA_BYTE_ARRAY Decode 10000 | 199203 | 43283 | 4.60× |
| DELTA_LENGTH_BYTE_ARRAY Decode 10000 | 25552 | 16125 | 1.58× |
| BYTE_STREAM_SPLIT EncodeDouble 10000 | 26173 | 2317 | 11.29× |
| BYTE_STREAM_SPLIT DecodeDouble 10000 | 22450 | 1666 | 13.47× |
| RLE_DICTIONARY EncodeInt32 10000 | 25800 | 10418 | 2.48× |
| RLE_DICTIONARY DecodeInt32 10000 | 14756 | 14809 | 1.00× |
| RLE EncodeLevels 10000 | 8293 | 6359 | 1.30× |
| RLE DecodeLevels 10000 | 13155 | 6637 | 1.98× |
| bloom MultiSum64Uint64 10000 | 33810 | 7392 | 4.57× |
| bloom XXH64.Sum64 4096B | 376.2 | 200.7 | 1.87× |
| bloom InsertBulk 10000 | 66537 | 12484 | 5.33× |
| bloom Check 10000 | 71600 | 40998 | 1.75× |
| Page.Bounds int64 10000 | 6920 | 1466 | 4.72× |
| Page.Bounds uuid 10000 | 17762 | 7358 | 2.41× |
| Dictionary.Bounds int64 10000/1000 | 7092 | 3701 | 1.92× |
| sparse GatherUint64 10000 | 6262 | 2688 | 2.33× |
| sparse GatherBits 10000 | 6029 | 2679 | 2.25× |
| hashprobe Uint32Table 10000 | 110917 | 122808 | 0.90× |
| GenericWriter 10000 rows | 1620301 | 1407697 | 1.15× |
| GenericWriter 10000 rows bloom | 2137774 | 1665194 | 1.28× |
| GenericReader 10000 rows | 8062723 | 7257943 | 1.11× |

## piotrnar/gocoin

- **包**：lib/others/siphash
- **接入的函数**：[Hash/linux_gocoin](../crypto/corpus/hash/siphash_shared/arm64/gocoin/)、[Hash128/linux_gocoin_siphash](../crypto/corpus/hash128/shared/arm64/gocoin_siphash/)、[blocks/linux_psiphon_tunnel_core_siphash](../crypto/corpus/blocks/shared/arm64/psiphon_tunnel_core_siphash/)、[once/linux_psiphon_tunnel_core](../crypto/corpus/once/psiphon_tunnel_core/arm64/)、[finalize/linux_psiphon_tunnel_core](../crypto/corpus/finalize/psiphon_tunnel_core/arm64/)
- **测试**：整个项目接上后在 920B 上跑 ./...，siphash 和用到它的 client/network、lib/btc、lib/chain 等都通过。失败的包都不用这些函数：client/peersdb（要联网）、lib/others/cgo/sipadll（只能在 Windows 上编译）、memsize 和 speedups（vet 或编译不过）在未改动的上游上同样失败；lib/others/cgo/ec_bench 编译不过，没有拿上游对照。对照测试一致，与 x86 原汇编也一致。改错检查通过。
- **接入时注意**：五个函数一起接：流式接口用 blocks、once、finalize，一次性接口用 Hash 和 Hash128。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| siphash.Hash 32B | 27.74 | 24.93 | 1.11× |
| siphash.Hash128 1KB | 598.1 | 416.3 | 1.44× |

## ProjectClash/Clash-Legacy

### third_party/sing-tun/internal/tschecksum

- **接入的函数**：[Checksum](../corpus/checksum/clash_legacy_tschecksum/arm64/)
- **测试**：只取出 tschecksum 包编译，它没有自带测试，整个项目没有编译。对照测试一致，与 x86 原汇编也一致，长度 0 到约 7 万字节，任意初值和对齐。改错检查通过。
- **接入时注意**：移植的函数名是 checksumNEON，接在 amd64 版 checksumAVX2 的位置，checksum_generic.go 排除 arm64。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| tschecksum.Checksum 1500B | 72.48 | 26.02 | 2.79× |
| tschecksum.Checksum 64KB | 3197 | 642.9 | 4.97× |

### third_party/gvisor/pkg/sync（最小调用）

- **接入的函数**：[addrOfSpinning/linux_clash_legacy](../corpus/addrofspinning/sync_shared/arm64/clash_legacy/)
- **测试**：最小调用：用上游 preGoReadyWakeSuppression、postGoReadyWakeSuppression 的代码，读到的计数随调度在 0 和正数之间变化，加减 2 万次后调度正常。
- **接入时注意**：偏移 116 对应 Go 1.26 的布局，换 Go 版本要重查。上游在 arm64 上不启用这个优化，不接也能用。上游许可证是 GPL，移植按语义重写。

## Psiphon-Labs/psiphon-tunnel-core

### vendor/filippo.io/bigmod、vendor/filippo.io/edwards25519

- **接入的函数**：[montgomeryLoop](../crypto/corpus/montgomeryloop/psiphon_tunnel_core_bigmod/arm64/)、[feMul/linux_golang_go_and_2_more](../crypto/corpus/femul/field_shared/arm64/golang_go_and_2_more/)、[feSquare/linux_tango_and_psiphon_tunnel_core](../crypto/corpus/fesquare/field_shared/arm64/tango_and_psiphon_tunnel_core/)
- **测试**：用 vendor 里同一版本的完整包测试（bigmod v0.0.1、edwards25519 v1.2.0），在 920B 上全部通过。对照测试：bigmod 5.4 万次模乘、平方和模幂，模数 2 至 4200 位，对照 math/big；edwards25519 25 万次，域运算用未约减的和、差作输入，对照 math/big，标量乘、公钥推导和非规范点编码对照标准库。移植版与 x86 原版结果相同。改错检查通过。
- **接入时注意**：接法：nat_noasm.go 和 fe_amd64_noasm.go 排除 arm64，声明文件照抄 amd64 版。BenchmarkExpBig 走 math/big，不受影响。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| bigmod BenchmarkModMul | 3405 | 2459 | 1.38× |
| bigmod BenchmarkExp | 4546190 | 3283477 | 1.38× |
| BenchmarkScalarMult | 60554 | 49308 | 1.23× |

### vendor/github.com/dchest/siphash、vendor/github.com/dgryski/go-metro、vendor/github.com/dgryski/go-farm、vendor/github.com/zeebo/blake3、vendor/github.com/minio/crc64nvme、vendor/github.com/pion/transport/v2/utils/xor、psiphon/common/crypto/Yawning/chacha20

- **接入的函数**：[Hash/linux_psiphon_tunnel_core](../crypto/corpus/hash/siphash_shared/arm64/psiphon_tunnel_core/)、[Hash128/linux_psiphon_tunnel_core_siphash](../crypto/corpus/hash128/shared/arm64/psiphon_tunnel_core_siphash/)、[blocks/linux_psiphon_tunnel_core_siphash](../crypto/corpus/blocks/shared/arm64/psiphon_tunnel_core_siphash/)、[once/linux_psiphon_tunnel_core](../crypto/corpus/once/psiphon_tunnel_core/arm64/)、[finalize/linux_psiphon_tunnel_core](../crypto/corpus/finalize/psiphon_tunnel_core/arm64/)、[Hash64/linux_psiphon_tunnel_core_metro](../corpus/hash64/psiphon_tunnel_core_metro/arm64/)、[Hash64Str](../corpus/hash64str/psiphon_tunnel_core_metro/arm64/)、[Fingerprint32](../corpus/fingerprint32/psiphon_tunnel_core_farm/arm64/)、[Fingerprint64](../corpus/fingerprint64/psiphon_tunnel_core_farm/arm64/)、[HashF](../crypto/corpus/hashf/psiphon_tunnel_core_hash_avx2/arm64/)、[HashP](../crypto/corpus/hashp/psiphon_tunnel_core_hash_avx2/arm64/)、[Compress](../crypto/corpus/compress/psiphon_tunnel_core_compress_sse41/arm64/)、[updateAsm512](../corpus/updateasm512/psiphon_tunnel_core_crc64nvme/arm64/)、[xorBytesSSE2/linux_psiphon_tunnel_core_xor](../corpus/xorbytessse2/psiphon_tunnel_core_xor/arm64/)、[blocksAmd64SSE2/linux_psiphon_tunnel_core](../crypto/corpus/blocksamd64sse2/chacha20_shared/arm64/psiphon_tunnel_core/)
- **CPU 特性**：pmull：updateAsm512；sve：xorBytesSSE2/linux_psiphon_tunnel_core_xor
- **测试**：各依赖按 go.mod 里的版本取完整源码，自带的测试在 920B 上全部通过（chacha20 的副本没有测试，用 Yawning 原仓库的）。对照测试一致，与 x86 原汇编也一致。改错检查通过。没有跑 psiphon 主程序的测试。
- **接入时注意**：siphash 包要五个函数一起接，流式接口才走得到 once 和 finalize。blake3 用 HashFNEON 一次算 8 块，接在上游选 AVX2 的位置。xorBytesSSE2 的移植用 SVE 实现，函数名是 xorBytesSVE。chacha20 在有 AVX2 的 amd64 机器上走另一条汇编，那条在 64 位计数器低 32 位回绕时丢掉进位，密钥流会重复；移植版没有这个问题。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| blake3 Sum256 64KB | 124000 | 29660 | 4.18× |
| crc64nvme.Checksum 64KB | 44950 | 2878 | 15.62× |
| Yawning chacha20 XORKeyStream 1500B | 2898 | 924.8 | 3.13× |

## Ptkatz/OrcaC2

- **包**：Orca_Server/pkg/go-engine/crypto、Orca_Server/pkg/go-engine/crypto/cryptonight、Orca_Server/pkg/go-engine/crypto/cryptonight/inter/aes
- **接入的函数**：[CnRoundsAsm](../crypto/corpus/cnroundsasm/orcac2_aes/arm64/)、[CnSingleRoundAsm](../crypto/corpus/cnsingleroundasm/orcac2_aes/arm64/)、[mul128](../crypto/corpus/mul128/orcac2_cryptonight/arm64/)、[v2Sqrt](../crypto/corpus/v2sqrt/orcac2_cryptonight/arm64/)
- **CPU 特性**：aes：CnRoundsAsm、CnSingleRoundAsm
- **测试**：go-engine/crypto 下全部包的测试在 920B 上通过。对照测试：18 种算法各算一遍，移植版与 x86 原版的哈希相同；mul128 和 v2Sqrt 另用随机数和边界值对照 math/bits 和整数定义。改错检查通过。
- **接入时注意**：接法：密钥扩展用包内的 Go 代码，扩展后要把每个字的字节反转，因为两个轮函数按内存字节顺序读轮密钥。mul128 和 v2Sqrt 单独看比纯 Go 慢，因为多了函数调用；建议用 math/bits.Mul64 代替 mul128，v2Sqrt 直接写 Go。上游许可证是 GPL-3.0，移植按语义重写。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| cn/0 哈希（自写） | 48411201 | 29457512 | 1.64× |
| cn/2 哈希（自写） | 49500806 | 36730511 | 1.35× |

## qtgolang/SunnyNet

- **包**：src/tlsClient/circl/ecc/fourq、src/tlsClient/circl/dh/curve4q
- **接入的函数**：[fqMul/linux_sunnynet](../crypto/corpus/fqmul/fourq_shared/arm64/sunnynet/)、[fqSqr/linux_sunnynet](../crypto/corpus/fqsqr/fourq_shared/arm64/sunnynet/)
- **测试**：fourq 和 curve4q 的全部测试在 920B 上通过。对照测试 109 万次：域乘法和平方对照 math/big，标量乘和点解码含损坏的编码；公开接口的结果与 x86 原版相同。x86 原版的平方有 2634 次算错（两半低 64 位相等且前者较小时丢掉借位，见 [port-defects.md](port-defects.md)），移植版全部正确。改错检查通过。
- **接入时注意**：接法：fq_noasm.go 排除 arm64。新文件中只有 fqMul 和 fqSqr 接移植函数，其余用纯 Go，所以倍数比 cloudflare/circl 整套接入小。仓库里其余的 circl 函数与 cloudflare/circl 相同，在那一节测过。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| dh/curve4q BenchmarkDH/keygen | 57960 | 47105 | 1.23× |
| dh/curve4q BenchmarkDH/shared | 124457 | 94641 | 1.32× |

## RoaringBitmap/roaring

- **包**：根目录、roaring64、BitSliceIndexing
- **接入的函数**：[popcntAndSlice](../corpus/popcntandslice/roaring/arm64/)、[popcntMaskSlice](../corpus/popcntmaskslice/roaring/arm64/)、[popcntOrSlice](../corpus/popcntorslice/roaring/arm64/)、[popcntSlice](../corpus/popcntslice/roaring/arm64/)、[popcntXorSlice](../corpus/popcntxorslice/roaring/arm64/)、[andCardSliceAVX512](../corpus/andcardsliceavx512/roaring/arm64/)、[andNotSliceAVX512](../corpus/andnotsliceavx512/roaring/arm64/)、[andSliceAVX512](../corpus/andsliceavx512/roaring/arm64/)、[orCardSliceAVX512](../corpus/orcardsliceavx512/roaring/arm64/)、[orSliceAVX512](../corpus/orsliceavx512/roaring/arm64/)、[xorSliceAVX512](../corpus/xorsliceavx512/roaring/arm64/)、[fillArrayANDNOTVector](../corpus/fillarrayandnotvector/roaring/arm64/)、[fillArrayANDVector](../corpus/fillarrayandvector/roaring/arm64/)、[fillArraySkipVector](../corpus/fillarrayskipvector/roaring/arm64/)、[fillArrayVector](../corpus/fillarrayvector/roaring/arm64/)、[fillArrayXORVector](../corpus/fillarrayxorvector/roaring/arm64/)、[fillLeastSignificant16bitsVector](../corpus/fillleastsignificant16bitsvector/roaring/arm64/)、[fillLeastSignificant16bitsVectorUnchecked](../corpus/fillleastsignificant16bitsvectorunchecked/roaring/arm64/)
- **CPU 特性**：sve：全部函数
- **测试**：未改动的源码和接入后的源码在 arm64 上都通过 roaring、BitSliceIndexing、roaring64 三个包的全部测试。对照测试：1000 组随机位图（稀疏、转换点附近、游程、全满、周期分布等）做 And、Or、Xor、AndNot、FastOr、HeapXor、ParOr、AndAny、Flip、AddOffset、RemoveRange、NextMany、NextMany64、Rank 等，并读取被破坏的序列化数据；结果的序列化字节、基数、数组和错误与纯 Go 完全相同。改错检查通过。
- **随机输入**：自写的 FuzzPort（578 次，每次做整套位图运算）、上游的 FuzzDeserializePortable（89008 次）和 FuzzBsiStreaming（1210933 次）各跑 35 秒，没有失败。
- **接入时注意**：上游在 arm64 上已有 popcnt 的 NEON 版本，表中的纯 Go 是把它关掉后的时间。与没有关掉的上游相比，AndCardinality 快 7%，其余各项快 1.3 到 4.8 倍。接法：改 bitsetops_generic.go、fillarray_generic.go、fillbits_generic.go 的构建标签，新增 arm64 分派文件，并把常量 useVectorFill 换成变量；用 cpu.ARM64.HasSVE 判断，所以要引入 golang.org/x/sys/cpu。表中的时间是对 8 个容器的位图做一次运算。

走不到的：

- [popcntOrSlice](../corpus/popcntorslice/roaring/arm64/)：只有内部方法 bitmapContainer.orCardinality 调用它，而没有公开函数用到该方法（Bitmap.OrCardinality 用两个基数减去交集计算）；对照测试直接调用了这个内部方法

| 基准 | 纯 Go ns | 上游 arm64 ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|---:|
| And | 28872 | 23766 | 18550 | 1.56× |
| AndToArray | 46843 | 41810 | 20096 | 2.33× |
| Or | 23531 | 23484 | 17155 | 1.37× |
| Xor | 28692 | 23860 | 18548 | 1.55× |
| AndNot | 28508 | 23545 | 18477 | 1.54× |
| AndCardinality | 7311 | 2227 | 2082 | 3.51× |
| OrCardinality | 22347 | 22562 | 16488 | 1.36× |
| ToArray40 | 340857 | 345160 | 146152 | 2.33× |
| ToArray9 | 109124 | 110033 | 54394 | 2.01× |
| NextMany | 277950 | 277861 | 58449 | 4.76× |
| FastOr | 39536 | 35164 | 22008 | 1.80× |

## seccome/Ehoney

- **包**：tool/go/src/vendor/golang.org/x/crypto/curve25519
- **接入的函数**：[cswap/linux_bytom_and_4_more](../crypto/corpus/cswap/bytom_and_4_more/arm64/)、[freeze/linux_codeclass_and_2_more](../crypto/corpus/freeze/codeclass_and_2_more/arm64/)、[mul/linux_codeclass_and_2_more_curve25519](../crypto/corpus/mul/shared/arm64/codeclass_and_2_more_curve25519/)、[square/linux_codeclass_and_2_more](../crypto/corpus/square/codeclass_and_2_more/arm64/)、[ladderstep/linux_goku_lite_and_ehoney](../crypto/corpus/ladderstep/curve25519_shared/arm64/goku_lite_and_ehoney/)
- **测试**：这份 curve25519 与 eolinker/goku_lite 用的是同一版代码，没有重复运行，测试结果见那一节，速度是同一次测量。
- **接入时注意**：接法见 eolinker/goku_lite 的 curve25519。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| curve25519 ScalarMult（自写） | 86976 | 37713 | 2.31× |

## segmentio/asm

- **包**：ascii、base64、bswap、mem、qsort、slices、sortedset、utf8
- **接入的函数**：[Blend](../corpus/blend/asm_mem/arm64/)、[ContainsByte](../corpus/containsbyte/asm_mem/arm64/)、[Copy](../corpus/copy/asm_mem/arm64/)、[EqualFoldString/linux_asm](../corpus/equalfoldstring/asm/arm64/)、[Mask](../corpus/mask/asm_mem/arm64/)、[ValidPrintString/linux_asm](../corpus/validprintstring/asm/arm64/)、[ValidString/linux_asm](../corpus/validstring/asm/arm64/)、[countPair1](../corpus/countpair1/asm_mem/arm64/)、[countPair16](../corpus/countpair16/asm_mem/arm64/)、[countPair2](../corpus/countpair2/asm_mem/arm64/)、[countPair32](../corpus/countpair32/asm_mem/arm64/)、[countPair4](../corpus/countpair4/asm_mem/arm64/)、[countPair8](../corpus/countpair8/asm_mem/arm64/)、[decodeAVX2/linux_asm](../corpus/decodeavx2/asm/arm64/)、[decodeAVX2URI/linux_asm](../corpus/decodeavx2uri/asm/arm64/)、[dedupe1](../corpus/dedupe1/asm_sortedset/arm64/)、[dedupe16](../corpus/dedupe16/asm_sortedset/arm64/)、[dedupe2](../corpus/dedupe2/asm_sortedset/arm64/)、[dedupe32](../corpus/dedupe32/asm_sortedset/arm64/)、[dedupe4](../corpus/dedupe4/asm_sortedset/arm64/)、[dedupe8](../corpus/dedupe8/asm_sortedset/arm64/)、[distributeBackward128](../corpus/distributebackward128/asm_qsort/arm64/)、[distributeBackward256](../corpus/distributebackward256/asm_qsort/arm64/)、[distributeBackward64](../corpus/distributebackward64/asm_qsort/arm64/)、[distributeForward128](../corpus/distributeforward128/asm_qsort/arm64/)、[distributeForward256](../corpus/distributeforward256/asm_qsort/arm64/)、[distributeForward64](../corpus/distributeforward64/asm_qsort/arm64/)、[encodeAVX2/linux_asm](../corpus/encodeavx2/asm/arm64/)、[indexPair1](../corpus/indexpair1/asm_mem/arm64/)、[indexPair16](../corpus/indexpair16/asm_mem/arm64/)、[indexPair2](../corpus/indexpair2/asm_mem/arm64/)、[indexPair32](../corpus/indexpair32/asm_mem/arm64/)、[indexPair4](../corpus/indexpair4/asm_mem/arm64/)、[indexPair8](../corpus/indexpair8/asm_mem/arm64/)、[insertionsort128NoSwap](../corpus/insertionsort128noswap/asm_qsort/arm64/)、[insertionsort256NoSwap](../corpus/insertionsort256noswap/asm_qsort/arm64/)、[intersect16](../corpus/intersect16/asm_sortedset/arm64/)、[sumUint16](../corpus/sumuint16/asm_slices/arm64/)、[sumUint32](../corpus/sumuint32/asm_slices/arm64/)、[sumUint64](../corpus/sumuint64/asm_slices/arm64/)、[sumUint8](../corpus/sumuint8/asm_slices/arm64/)、[swap64](../corpus/swap64/asm_bswap/arm64/)、[union16](../corpus/union16/asm_sortedset/arm64/)、[validateAvx](../corpus/validateavx/asm_utf8/arm64/)
- **CPU 特性**：sve：21 个函数，见 [index.csv](../index.csv) 的“需要的 CPU 特性”一列
- **测试**：接入后全部上游测试通过，purego 标签下也通过。239743 个输入（含不对齐、紧贴保护页）与纯 Go 对照一致，排序另测了各种键，Intersect 另测 90 万组，包括 dst 与输入重叠；用计数器确认 44 个函数都被调用。
- **随机输入**：上游 utf8 FuzzValid 30 秒 625730 次，自写 FuzzAll 60 秒 563224 次，均无失败。
- **接入时注意**：上游的 base64 已有 arm64 汇编，接入时换成了移植版。移植的 URL 解码与 amd64 原版一样，会接受字母表里没有的 /（见 [port-defects.md](port-defects.md)）。qsort、sortedset 的 Go 代码按 x86 特性位选路径，要加 arm64 分支。mem.Copy 不比内建 copy 快，而且目标在源后面、两段又重叠时复制结果不对，不要用它代替 copy。utf8.Valid 在 10 字节左右的输入上比纯 Go 慢。keyset 的 Lookup 上游已有 arm64 汇编，不需要移植。上游的 BenchmarkSumUnit 把准备数据的时间算在内，BenchmarkSort32 把元素大小误传为 0，表中这两项用的是自写基准。

| 基准 | 纯 Go ns | 上游 arm64 ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|---:|
| ascii.ValidString 2000 字节 | 105.8 |  | 28.14 | 3.76× |
| ascii.EqualFoldString 2000 字节 | 1557 |  | 89.97 | 17.31× |
| utf8.Valid 1 KB | 470.3 |  | 137.4 | 3.42× |
| utf8.Valid 10 字节 ASCII | 4.854 |  | 6.133 | 0.79× |
| base64 编码 | 3386 | 578 | 334.8 | 10.11× |
| base64 解码 | 2779 | 1248 | 589.5 | 4.71× |
| mem.Mask 4096 字节 | 2644 |  | 79.2 | 33.38× |
| mem.Copy 4096 字节（纯 Go 即内建 copy） | 59.69 |  | 65.59 | 0.91× |
| mem.CountPair N=1 | 15374 |  | 350.9 | 43.81× |
| bswap.Swap64 | 4674 |  | 954.7 | 4.90× |
| qsort.Sort 8 字节元素 100000 个 | 5814473 |  | 1747305 | 3.33× |
| qsort.Sort 16 字节元素 100000 个 | 6876038 |  | 2573149 | 2.67× |
| qsort.Sort 32 字节元素 100000 个 | 7710604 |  | 3368712 | 2.29× |
| slices.SumUint8 4096 个 | 2400 |  | 78.7 | 30.50× |
| slices.SumUint16 4096 个 | 2868 |  | 152.3 | 18.83× |
| slices.SumUint32 4096 个 | 2389 |  | 295.8 | 8.08× |
| slices.SumUint64 4096 个 | 2416 |  | 606.7 | 3.98× |
| sortedset.Dedupe 4 字节元素 | 54942 |  | 3345 | 16.43× |
| sortedset.Union 16 字节元素 | 93576 |  | 19941 | 4.69× |
| sortedset.Intersect 16 字节元素 | 76734 |  | 21482 | 3.57× |

## slackhq/nebula

- **包**：overlay/checksum
- **接入的函数**：[checksumAVX2](../corpus/checksumavx2/nebula_checksum/arm64/)
- **测试**：上游要求 Go 1.27.3，测试机是 1.26.10，所以只取出 overlay/checksum 包编译，自带的测试在 920B 上通过。对照测试一致，与 x86 原汇编也一致，长度 0 到约 7 万字节，任意初值和对齐。改错检查通过。
- **接入时注意**：checksum_amd64.go 的构建条件加上 arm64，不需要 CPU 判断，checksum_fallback.go 排除 arm64。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| checksum.Checksum 1448B | 71.92 | 24.24 | 2.97× |
| checksum.Checksum 64KB | 3203 | 562.2 | 5.70× |

## smarty/go-disruptor

- **包**：根目录
- **接入的函数**：[storeRelease](../corpus/storerelease/go_disruptor_disruptor/arm64/)
- **测试**：单元测试和端到端测试通过。随机批次的跨圈测试原来用 20 万个序号，接入版在 arm64 上 500 秒没有跑完，x86 上要 220 秒，上游版在 arm64 上没有用这个数量试；减到 8000 个后两版各通过 3 次，上游版 39 到 49 秒，接入版 13 到 47 秒。
- **接入时注意**：不建议替换：arm64 上 atomic.Int64.Store 本来就编译成同一条 STLR 指令，还省去一次函数调用。带 -race 时仍用上游的 atomic 版本。

## solana-foundation/solana-go

- **包**：base58、根目录
- **接入的函数**：[decode32AVX2](../corpus/decode32avx2/solana_go_base58/arm64/)、[decode64AVX2](../corpus/decode64avx2/solana_go_base58/arm64/)、[encode32AVX2](../corpus/encode32avx2/solana_go_base58/arm64/)、[encode64AVX2](../corpus/encode64avx2/solana_go_base58/arm64/)
- **CPU 特性**：asimddp：decode32AVX2、decode64AVX2
- **测试**：base58 和根包的全部测试在 920B 上通过，含上游的 AVX2 专用测试（改为在 arm64 上也编译）。全仓 ./... 超过 9 分钟限时，没有跑完。对照测试 144 万次调用，移植版、纯 Go 和 x86 上的 AVX2 原版结果相同；另在 920B 上用 960 万次调用对照 math/big。输入含全零、前导零、最大值、越界值、非法字符和错误长度。改错检查通过。
- **随机输入**：在 920B 上用汇编版各跑 30 至 40 秒上游的 FuzzEncode32、FuzzEncode64、FuzzDecode32、FuzzDecode64（_MatchesVariable，与变长代码对照），每个 87 万至 227 万次，没有发现不一致。
- **接入时注意**：接法：avx2_amd64.go 复制成 arm64 版，条件改为检查 cpu.ARM64.HasASIMDDP，avx2_other.go 排除 arm64。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| BenchmarkBase58_Encode32 | 144.2 | 62.2 | 2.32× |
| BenchmarkBase58_Decode32 | 103.4 | 18.9 | 5.47× |
| BenchmarkBase58_Decode64 | 405.2 | 42 | 9.65× |

## SolarLune/tetra3d

- **包**：根目录
- **接入的函数**：[Matrix4_Mult](../corpus/matrix4_mult/tetra3d/arm64/)
- **测试**：整个库依赖 ebiten 图形库，没有整体编译，只取了矩阵、向量、四元数的文件，这部分的上游测试通过。Matrix4.Mult 连乘对照 5 万轮（含 NaN、Inf、非规格化数），与不融合乘加的纯 Go 逐位相同，结果摘要与 x86 原汇编相同。
- **接入时注意**：arm64 上直接编译的纯 Go 会融合乘加，末位与汇编不同。Matrix4_Mult 是 Go 包装函数，会被内联。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| Matrix4.Mult | 36.12 | 14.36 | 2.52× |

## sourcegraph/sourcegraph-public-snapshot

- **包**：internal/embeddings、internal/search/casetransform
- **接入的函数**：[dotAVX2/linux_sourcegraph_public_snapshot_embeddings](../corpus/dotavx2/shared/arm64/sourcegraph_public_snapshot_embeddings/)、[dotVNNI](../corpus/dotvnni/sourcegraph_public_snapshot_embeddings/arm64/)、[BytesToLowerASCII](../corpus/bytestolowerascii/sourcegraph_public_snapshot_casetransform/arm64/)
- **CPU 特性**：asimddp：dotAVX2/linux_sourcegraph_public_snapshot_embeddings、dotVNNI；sve：BytesToLowerASCII
- **测试**：整个仓库太大，只取这两个包，casetransform 用标准库的正则代替 grafana 版。取出的上游测试全部通过。Dot 对照 2 万轮（含全 -128），转小写和 casetransform.Regexp 的匹配对照 2 万轮，结果摘要与 x86 原汇编相同。
- **接入时注意**：上游自带 arm64 的 dotSIMD，移植的 dotNEON 比它快约四成。

走不到的：

- [dotAVX2/linux_sourcegraph_public_snapshot_embeddings](../corpus/dotavx2/shared/arm64/sourcegraph_public_snapshot_embeddings/)：dotArch 只能选一个实现，接的是 dotVNNI；这个版本由测试直接调用

| 基准 | 纯 Go ns | 上游 arm64 ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|---:|
| embeddings.Dot 768 维 | 360.6 | 25.85 | 18.32 | 19.68× |
| casetransform.BytesToLowerASCII 8 KB | 4198 |  | 227.2 | 18.48× |

## svent/sift

- **包**：根目录
- **接入的函数**：[bytesToLower](../corpus/bytestolower/sift_main/arm64/)、[countNewlines](../corpus/countnewlines/sift_main/arm64/)
- **CPU 特性**：sve：全部函数
- **测试**：上游没有测试。两个函数对照 2 万轮，结果摘要与 x86 原汇编相同；把整个程序编译后，对 12 个随机文件（最多 6 万行）用 -i -n 查找，输出与用 Go regexp 逐行查找一致。
- **接入时注意**：上游许可证是 GPL，移植按语义重写。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| countNewlines 32 KB | 11385 | 437.2 | 26.04× |
| bytesToLower 32 KB | 19524 | 722.3 | 27.03× |

## TCNOco/TcNo-Acc-Switcher

- **包**：internal/pixelconv
- **接入的函数**：[swizzleOpaque](../corpus/swizzleopaque/tcno_acc_switcher_pixelconv/arm64/)、[swizzleKeepAlpha](../corpus/swizzlekeepalpha/tcno_acc_switcher_pixelconv/arm64/)
- **测试**：只取 pixelconv 包，上游测试通过。两个公开函数对照 2 万轮（长度不等、不对齐、原地、13 MB 大图），结果摘要与 x86 原汇编相同。
- **接入时注意**：汇编处理到 16 字节的整数倍，剩余的由 Go 从该位置继续。amd64 的非临时写入分支不需要。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| BGRAToNRGBAOpaque 64 KB | 12864 | 1127 | 11.41× |
| BGRAToNRGBA 64 KB | 10735 | 989.9 | 10.84× |

## v2fly/v2ray-core

- **包**：transport/internet/kcp
- **接入的函数**：[xorfwd/linux_v2fly_v2ray_core_and_v2ray_v2ray_core_kcp](../corpus/xorfwd/v2fly_v2ray_core_and_v2ray_v2ray_core_kcp/arm64/)、[xorbkd/linux_v2fly_v2ray_core_and_v2ray_v2ray_core_kcp](../corpus/xorbkd/v2fly_v2ray_core_and_v2ray_v2ray_core_kcp/arm64/)
- **CPU 特性**：sve：全部函数
- **测试**：整个项目接上后，920B 上 transport/internet/kcp 的测试通过，testing/scenarios 里走 mKCP 的端到端测试（TestVMessKCP、TestVMessKCPLarge、TestProxyOverKCP、TestTLSOverKCP）也通过。对照测试一致，与 x86 原汇编也一致，另测了被改坏的包。改错检查通过。
- **接入时注意**：接法：xor_amd64.go 的构建条件加上 arm64，xor.go 排除 arm64。这两个函数只在不加密的 SimpleAuthenticator 里用到。v2ray/v2ray-core 是同一份代码。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| kcp SimpleAuthenticator Seal 1350B | 2394 | 1499 | 1.60× |
| kcp SimpleAuthenticator Open 1350B | 2231 | 1465 | 1.52× |

## vllm-project/semantic-router

- **包**：src/semantic-router/pkg/embedding/vecmath
- **接入的函数**：[dotAVX2/linux_semantic_router_vecmath](../corpus/dotavx2/shared/arm64/semantic_router_vecmath/)、[dot64AVX2](../corpus/dot64avx2/semantic_router_vecmath/arm64/)、[squaredDistance64AVX2](../corpus/squareddistance64avx2/semantic_router_vecmath/arm64/)
- **CPU 特性**：sve：全部函数
- **测试**：只取出 vecmath 这一个包编译，上游测试通过。三个公开函数对照 2 万轮（含特殊值、不对齐、b 比 a 长），误差在界内，x86 原汇编也通过同一测试。
- **接入时注意**：上游自带 arm64 的 NEON 汇编。与它相比，Dot、Dot64 快约一成，SquaredDistance64 持平。

| 基准 | 纯 Go ns | 上游 arm64 ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|---:|
| Dot 768 维 | 305.6 | 64 | 57.79 | 5.29× |
| Dot64 768 维 | 303.8 | 111.5 | 98.02 | 3.10× |
| SquaredDistance64 768 维 | 348.4 | 134.1 | 134.7 | 2.59× |

## wazero/wazero

- **包**：internal/engine/wazevo、internal/integration_test、imports、experimental、根目录
- **接入的函数**：[entrypoint](../corpus/entrypoint/wazero_amd64/arm64/)、[afterGoFunctionCallEntrypoint](../corpus/aftergofunctioncallentrypoint/wazero_amd64/arm64/)
- **测试**：删掉上游 arm64 的 abi_entry_arm64.s，换成这两个函数。编译引擎、spectest v1、v2 及各扩展、集成测试、fuzzcases 通过。imports/wasi_snapshot_preview1 只有 socket 和 HTTP 的测试失败，因为测试环境没有网络，未改动的上游失败的测试完全相同。
- **接入时注意**：不需要替换：上游已有等价实现。amd64 与 arm64 的机器码入口约定不同，移植按 wazevo 的 arm64 后端约定，只能放进 backend/isa/arm64。

## weaviate/weaviate

- **包**：adapters/repos/db/vector/hnsw/distancer、adapters/repos/db/vector/hnsw/distancer/asm、adapters/repos/db/vector/compressionhelpers、entities/vectorindex/compression
- **接入的函数**：[Dot](../corpus/dot/weaviate_asm/arm64/)、[L2](../corpus/l2/asm_shared/arm64/)、[DotByteNibble](../corpus/dotbytenibble/weaviate_asm/arm64/)、[DotNibbleNibble](../corpus/dotnibblenibble/weaviate_asm/arm64/)、[dotByteVNNI512Asm](../corpus/dotbytevnni512asm/weaviate_asm/arm64/)、[l2ByteVNNI512Asm](../corpus/l2bytevnni512asm/weaviate_asm/arm64/)、[fwht64AVX](../corpus/fwht64avx/weaviate_compression/arm64/)、[fwht256AVX](../corpus/fwht256avx/weaviate_compression/arm64/)
- **CPU 特性**：sve：Dot、L2、DotByteNibble、DotNibbleNibble、dotByteVNNI512Asm、l2ByteVNNI512Asm；asimddp：DotByteNibble、DotNibbleNibble、dotByteVNNI512Asm、l2ByteVNNI512Asm
- **测试**：整个数据库没有构建，只取了距离、量化和旋转相关的包；compressionhelpers 去掉乘积量化和依赖数据库的部分，删去一个需要 RestoreRQCompressor 的测试。未改动的源码和接入后的源码在 arm64 上都通过这些包的上游测试。对照测试 6000 组随机向量（维数 1 到 3072，含全零、相等和带离群值的向量），经公开的 Provider、RQ8、RQ4、残差量化、标量量化和 FastRotation：整数距离和旋转结果与纯 Go 逐位相同，浮点距离在误差上界内。改错检查通过。
- **随机输入**：上游没有 fuzz 目标。自写的 FuzzPort 跑 35 秒、5074 次，没有失败。
- **接入时注意**：weaviate 自带 arm64 的 NEON 和 SVE 版本。与它相比，浮点点积快约 1.3 倍，旋转快约 1.1 倍；L2 和各种字节、半字节距离基本相同，没有必要替换。分派在 dotProductImplementation、l2SquaredImpl、dotByteImpl、l2SquaredByteImpl、dotByteNibbleImpl、dotNibbleNibbleImpl 这几个变量和 fast_rotation_arm64.go 中。移植的字节函数按指针加长度调用，外层要先处理空切片并检查长度。go.mod 要求 Go 1.27，测试时改低版本号，用 Go 1.26.10 构建。

| 基准 | 纯 Go ns | 上游 arm64 ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|---:|
| dot-128 | 85.8 | 21.66 | 16.36 | 5.24× |
| dot-768 | 534.4 | 80.11 | 61.47 | 8.69× |
| dot-1536 | 1067 | 149.3 | 113.8 | 9.38× |
| l2-squared-128 | 87.29 | 21.64 | 21.01 | 4.15× |
| l2-squared-768 | 537.4 | 80.05 | 78.13 | 6.88× |
| RQ8Distance-768 | 370.1 | 34.09 | 34.69 | 10.67× |
| SQBetween-768 | 557.5 | 29.37 | 29.6 | 18.83× |
| RQ4Distance-768 | 432.5 | 32.83 | 32.4 | 13.35× |
| RQ4Between-768 | 415.7 | 46.02 | 44.33 | 9.38× |
| Rotate-768 | 7190 | 2873 | 2517 | 2.86× |
| Rotate-1536 | 14370 | 5720 | 5006 | 2.87× |

## yaklang/yaklang

- **包**：common/lowtun/netstack/gvisor/pkg/sync（最小调用）
- **接入的函数**：[addrOfSpinning/linux_yaklang](../corpus/addrofspinning/sync_shared/arm64/yaklang/)
- **测试**：只确认返回的地址可读，没有构建项目。
- **接入时注意**：不要接：偏移 92 与原版相同，但在 Go 1.26 里不是 nmspinning，写入会破坏调度器（见 [port-defects.md](port-defects.md)）。要用时改用 addrOfSpinning/linux_clash_legacy。

## yetone/magpie

- **包**：internal/pii/guard
- **接入的函数**：[dot4](../corpus/dot4/magpie_guard/arm64/)、[expSubAVX2](../corpus/expsubavx2/magpie_guard/arm64/)、[geluAVX2](../corpus/geluavx2/magpie_guard/arm64/)、[scoresT](../corpus/scorest/magpie_guard_c19d4669/arm64/)
- **CPU 特性**：sve：expSubAVX2、geluAVX2；asimddp：dot4
- **测试**：上游测试原样通过。接入后给 kernel.go 的浮点式加上 float32() 转换，TestKernelsSameBits 等测试也通过；需要模型文件的测试因没有模型而跳过。2 万轮对照与不融合乘加的纯 Go 逐位相同，结果摘要与 x86 原汇编相同。
- **接入时注意**：arm64 编译器会把纯 Go 的 x*y+z 融合成一条指令，结果末位与汇编不同，而汇编与 amd64 逐位相同。所以不改 kernel.go 时，上游的 TestKernelsSameBits 会失败；要各平台结果一致，就在 expf、gelu、scores 的乘积外加 float32()。表中的纯 Go 是加了 float32() 的版本，不能融合乘加，比上游原来的纯 Go 慢，所以表中的倍数偏高。上游已有 arm64 的 dot4 和 scoresT，与移植版接近；expSub 和 gelu 在上游只有纯 Go。

| 基准 | 纯 Go ns | 上游 arm64 ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|---:|
| geluRow 1536 个 | 27807 |  | 2679 | 10.38× |
| expSub 512 个 | 3817 |  | 481.1 | 7.93× |
| scores 512 个 | 8778 | 1202 | 1026 | 8.56× |
| dot4 384 字节 | 626.1 | 26.1 | 25.07 | 24.97× |

## zboya/golang_runtime_reading

### crypto/rc4、crypto/aes、crypto/elliptic、vendor/golang_org/x/crypto/curve25519

- **接入的函数**：[aesEncBlock](../crypto/corpus/aesencblock/aes_shared/arm64/)、[xorKeyStream](../crypto/corpus/xorkeystream/rc4_shared/arm64/)、[p256Mul](../crypto/corpus/p256mul/elliptic_shared/arm64/)、[p256Sqr](../crypto/corpus/p256sqr/elliptic_shared/arm64/)、[p256SelectBase](../crypto/corpus/p256selectbase/elliptic_shared/arm64/)、[cswap/linux_bytom_and_4_more](../crypto/corpus/cswap/bytom_and_4_more/arm64/)、[freeze/linux_codeclass_and_2_more](../crypto/corpus/freeze/codeclass_and_2_more/arm64/)、[mul/linux_codeclass_and_2_more_curve25519](../crypto/corpus/mul/shared/arm64/codeclass_and_2_more_curve25519/)、[square/linux_codeclass_and_2_more](../crypto/corpus/square/codeclass_and_2_more/arm64/)、[ladderstep/linux_codeclass_and_2_more](../crypto/corpus/ladderstep/curve25519_shared/arm64/codeclass_and_2_more/)
- **CPU 特性**：aes：aesEncBlock
- **测试**：取出仓库收录的旧版标准库 crypto/rc4、crypto/aes、crypto/elliptic，用其中的 Go 代码调用移植的函数，在 920B 上跑包内测试。rc4 和 elliptic 全部通过；aes 只有 TestGCMAble 失败，不接汇编时同样失败，原因是新版标准库不再接受这个测试的假分组密码。对照测试：RC4 21.6 万次（含重置后的状态），AES 和 GCM 3.6 万次，P-256 2400 次，对照当前标准库，移植版与 x86 原版结果相同。curve25519 的代码与 BytomDAO/bytom 收录的相同，没有重复运行，测试、接法和注意事项见那一节，速度是同一次测量。
- **接入时注意**：接入的只是整套 amd64 汇编中的一部分，其余函数（密钥扩展、GHASH、P-256 点运算等）测试时用 Go 写成，所以这里的速度不代表整套移植。aesEncBlock 要求轮密钥按内存字节顺序存放，即 expandKeyGo 的结果逐字反转字节。

| 基准 | 纯 Go ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|
| crypto/rc4 BenchmarkRC4_1K | 3888 | 1506 | 2.58× |
| crypto/elliptic BenchmarkBaseMultP256 | 175792 | 18599 | 9.45× |
| curve25519 ScalarMult（自写） | 87797 | 37690 | 2.33× |

### runtime（最小调用）

- **接入的函数**：[sysSigaction/standalone](../corpus/syssigaction/golang_runtime_reading_runtime/arm64/)
- **测试**：按 cgo_sigaction.go 写最小调用：查询、忽略、恢复 SIGUSR1，恢复后 Go 的 signal.Notify 仍能收到信号；4 种错误参数都返回 -EINVAL。
- **接入时注意**：仓库是 Go 1.10 源码的注释版，没有构建。

## zeebo/xxh3

- **包**：根目录
- **接入的函数**：[accum/xxh3](../corpus/accum/shared/arm64/xxh3/)、[accumBlock](../corpus/accumblock/xxh3/arm64/)、[accumBlocks](../corpus/accumblocks/xxh3/arm64/)
- **测试**：920B 上原样跑上游测试通过，换成移植的三个函数后也通过。对照测试 4 万个输入（长 0 到 1 MB，不同种子、不同对齐、分段写入），Hash、HashSeed、Hash128、Hash128Seed 和 Hasher 与纯 Go 版、上游 NEON 版全部一致。改错检查通过。
- **随机输入**：上游没有 fuzz 目标。自写的 fuzz 同时比较 xxh3 和 cespare/xxhash，跑 40 秒、536800 次，没有差异。
- **接入时注意**：上游在 arm64 上已有 NEON 汇编，函数名和参数与移植版相同，用移植版的三个 .s 换掉 accum_vector_neon_arm64.s 即可。不超过 240 字节的输入不走这些函数，速度不变。

| 基准 | 纯 Go ns | 上游 arm64 ns | 移植版 ns | 相对纯 Go |
|---|---:|---:|---:|---:|
| xxh3 Hash 16B | 6.06 |  | 6.07 | 1.00× |
| xxh3 Hash 100B | 15.28 |  | 15.31 | 1.00× |
| xxh3 Hash 1KiB | 105.2 | 50.88 | 43.74 | 2.41× |
| xxh3 Hash 8KiB | 795.4 | 291.8 | 229.7 | 3.46× |
| xxh3 Hash 64KiB | 6348 | 2247 | 1693 | 3.75× |
| xxh3 Hash 1MiB | 101056 | 35642 | 26812 | 3.77× |
| xxh3 Hasher.Write 64KiB | 6307 | 2315 | 1770 | 3.56× |

## zuoyebang/bitalostored

- **包**：butils/vectormap、butils/vectormap/simd
- **接入的函数**：[MatchMetadata](../corpus/matchmetadata/bitalostored_simd/arm64/)
- **测试**：接入后每组由 8 个元素改为 16 个，上游 vectormap、simd 的测试全部通过。MatchMetadata 的 30 万个输入与 x86 原汇编的结果摘要相同。
- **接入时注意**：把 bits_amd64.go 的构建条件加上 arm64，bits.go 排除 arm64。
