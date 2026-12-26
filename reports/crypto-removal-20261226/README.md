# 密码学相关汇编筛选与验证记录

> 下文记录提交 `cde69449` 当时的筛选操作。全部 374 个实现及其关联源码现已恢复至 [crypto/](../../crypto/README.md)，通用语料在 [upstream/](../../upstream/)。表中路径按原始布局记录。

以 `46d9dc41` 的上游索引为基准，移除 **374 个实现，涉及 265 个原函数名**。双架构配对按一个实现计数。[逐项清单](removed.csv)按实现 ID 列出分类、包、函数名、来源文件及对应的 ARM64 移植或优化目录。清单中的路径表示移除前的位置。

## 识别范围

通过上游包和文件路径确认函数用途，再用实现 ID 关联四个目录中的副本。对 `add`、`block`、`update`、`Compress` 等通用名称逐版本核对。

| 类别 | 实现数 | 涉及的算法或函数示例 |
|---|---:|---|
| 椭圆曲线、配对、同源与专用模运算 | 177 | P-256、P-384、SM2、Curve25519、BLS、BN、SIDH、CSIDH、`bigmod` |
| 密码散列、置换与带密钥哈希 | 62 | SHA、Keccak、MD5、SM3、BLAKE、CryptoNight、SipHash、HighwayHash |
| 格密码与专用多项式运算 | 60 | ML-KEM、Kyber、ML-DSA、Dilithium 包中的变换、采样及编解码 |
| 对称密码、认证与密钥派生 | 52 | AES、GCM、POLYVAL、XTS、SM4、ZUC、ChaCha20、Salsa20、Poly1305、RC4、Argon2 |
| 密码库专用辅助函数 | 11 | 专用特性检测、FIPS 自检取址和 `subtle.xorBytes` |
| AES 轮指令表哈希 | 7 | Parquet 的 `aeshash` 和 MatrixOne 的 4 个 `aes*BatchGenHashStates` |
| 证明系统专用有限域运算 | 5 | gnark-crypto 中的 BabyBear、MamaBear 和 KoalaBear 向量计算 |

AES 表哈希用于哈希表，因直接使用 AES 轮运算一并移除。保留通用 `math/big`、CRC、xxHash、MetroHash、Base58、纠删码、普通异或和通用 CPU 检测。测试框架仍调用 Go 标准库校验数据，硬件测量工具仍保留单条指令计时。历史报告、许可文本和排除记录中仍可能出现原包或函数名。

## 变更范围

| 上游分类 | 清理前 | 移除 | 保留 | 同步移除的派生目录 |
|---|---:|---:|---:|---|
| `amd64` | 705 | 237 | 468 | `arm64` 下 214 个目录，另有 8 个未移植实现从清单移除 |
| `amd64_arm64` | 484 | 137 | 347 | `amd64_arm64_opt` 下 137 个目录 |
| 合计 | 1,189 | 374 | 815 | 351 个目录 |

- 上游整组移除 252 个函数目录。`amd64/add` 保留普通整数加法，`amd64/Hash64` 保留 MetroHash，`amd64/xgetbv` 保留两个通用 CPU 版本。双架构的 `update` 属于 xxHash，继续保留。
- 四套目录共移除 1,213 个 `.s` 文件，以及相应的声明、生成器、参考实现、测试、基准和测试数据。根索引中的独立汇编正文从 1,582 份降至 1,098 份，文件数还包括入口、副本与派生实现。
- [补充基线包](../plan9-selection-20261223/plan9-replacements.zip)移除了 HighwayHash 子包。Nebula 和 FastGo 的文件与原包逐字节一致。
- [当前索引](../../upstream/index.csv)和[累计排除表](../../upstream/excluded.csv)按实现 ID 区分，新增排除原因是 `cryptography`。原有的 15 套附加测试均随对应实现移除。

## 本次验证

使用 Go 1.26.10 在 Linux AMD64 上验证。历史 ARM64 性能数字沿用原始测量，本次未在鲲鹏上运行。

- 校验两个根索引、独立正文、源文件路径、构建入口及两套 ARM64 元数据。保留的 815 条 JSON 实现记录与清理前完全一致，1,098 份独立正文均通过原 SHA-256 校验。
- 上游 718 个 AMD64、315 个 ARM64 测试目录均编译成功，`race` 专用包用 `-race` 单独编译。两个 ARM64 派生模块也分别通过 `GOARCH=arm64 go test -c -o /dev/null ./...`。
- `add`、`Hash64`、两个 `xgetbv` 版本及双架构的 `update` 均通过本机功能测试与单次基准试跑。
- 补充基线包通过 AMD64 功能测试、`noasmtest` 回退测试、ARM64 交叉编译及两端 `go vet`。

### 本机全量功能测试的限制

按索引中的 `test_path` 去重并单独运行 `go test -count=1`，共 718 个目录。套接字相关用例以单独复测结果为准。**676 个目录至少一项测试通过且无失败，2 个目录全部跳过，40 个目录未通过**。详见[未通过与全部跳过的目录](amd64-checks.csv)。

- 本机为 Intel Core i7-10700，缺少 AVX-512。10 个目录明确报告缺少 AVX-512，29 个目录收到非法指令信号（`SIGILL`）。从清理前的 `46d9dc41` 单独取出这 39 个目录复测，逐项结果与本次相同。
- `TestSocket` 解除本机套接字限制后通过。`TestConnect` 在沙箱内跳过，单独复测时回环连接超时并返回 `-110`，不在该用例接受的错误码中。此目录与清理前完全一致。
