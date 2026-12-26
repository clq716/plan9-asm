# 原版汇编的缺陷

> 统计和行号对应分组前的 `46d9dc41`。以下链接已按新目录调整，当前通用语料见[移植索引](../index.csv)，密码学语料见[独立索引](../crypto/index.csv)。

给 `amd64/` 里的汇编写 arm64 版本时，移植和复查的 AI 代理记下了原版的 104 处可疑行为。之后由另一批代理逐处核对：写测试运行原汇编，能拿到上游源码的还检查了它的调用方式。其中 46 处不收录，大多是因为只有违反调用前提才会出现、原项目走不到，或者本来就不算错。其余 58 处整理成下面 60 条。

不收录的 46 处里有九处是真实的错误，只是不在本仓库的汇编里。前六处错在 Go 代码，后三处的汇编本仓库没有收录：

- fastgo 的 `huffmanOnly.Flush`：用 HuffmanOnly 级别压缩，写入后调用 Flush，得到的数据可能解不开。
- fastgo 解压时的 `readLitDistLens` 和 `genForDists`（header.go 第 395 行和第 595 行）：损坏的动态块头会让 Read 发生 panic（index out of range），标准库返回错误。
- parquet-go 的 `decodeFixedLenByteArray`：定长列里的值与列的长度不一致时（只有损坏的文件才会这样），最后一段数据解码错误，不报错。各种列长都会这样，与下面 decodeByteArrayAVX2x128bits 的缺陷是两回事；用 purego 标签编译时正确。
- gonum 里 `GemvT` 的 Go 版：beta 为 0、incY 为 1 时把整个 y 切片清零，向量后面的数据丢失。
- klauspost/compress 1.18.0 的 huff0 `Decompress1X`：提前结束的数据可能被当作正常数据，多出来的内容是凑出来的。
- spago 的 `Log32`：0 的对数应为 -Inf，汇编按约定返回 NaN，由外层的 Go 代码改成 -Inf，但循环没有覆盖汇编处理过的全部元素。8 个 0 得到 8 个 NaN，公开的 Dense.Log 也是这样；输入和输出是同一个切片时，汇编处理的 0 都得到 NaN。
- simdjson-go 的 `_parse_string_validate_only` 和 `_parse_string`：`\u` 后面的空格到 / 这些字符（引号除外）被当作十六进制的 0。
- Yawning/chacha20 的 `blocksAmd64AVX2`（psiphon-tunnel-core、codeclass 收录）：64 位块计数器的低 32 位溢出时可能不向高位进位，密钥流会重复前面的内容。用 8 或 24 字节的 nonce、一次处理多块时才会出现；不用 Seek 的话，要用同一个 nonce 加密 256 GiB 才会碰到。同一个包的 `blocksAmd64SSE2` 正确。
- templexxx/xor 的 `bytesAVX2big` 和 `matrixAVX2big`（codeclass 收录）：dst 没有按 32 字节对齐时程序崩溃，注释里没有写明这个要求。公开的 Bytes 和 Matrix 处理超过 8 KiB 的数据时就会用到；长度不超过 8 KiB 时任何地址都可以。对应的 SSE2 版要求按 16 字节对齐。

60 条全部实际复现：59 条在 x86 上，1 条在鲲鹏 920B 上，没有只读代码就列入的条目。某一条里只有部分函数运行过，或者某个后果只是从代码推断的，会在该条写明。

这些问题都没有由本项目报告给上游；各版本 `upstream/` 里的汇编保持原样。上游的新版本可能已经改正：条目里写了新版本情况的核对过，其余没有核对。

| 类别 | 条数 |
|---|---:|
| 得到错误结果 | 33 |
| 崩溃或停不下来 | 11 |
| 读写切片之外的内存 | 7 |
| 结果正确但变慢 | 7 |
| 本仓库自带测试的问题 | 2 |

第一类的最后三条，输入本身不合法或已损坏；这一类的其余各条，输入合法，或者函数没有写明限制。每一类里，正常使用能碰到的大体排在前面。

每条里，“位置”是原版汇编的文件和行号，几个项目用同一份代码时列出所有来源；“结果正确但变慢”一类的用时来自两种 x86 处理器：支持 AVX-512 的英特尔至强服务器处理器（CPUID family 6、model 173），以及只支持 AVX2 的桌面处理器 Core i7-10700。变慢多少取决于处理器型号，其他型号没有测。“arm64 版”说明移植后的行为，没有写“已改正”或“不受影响”的，请看具体说明。

## 得到错误结果（33 条）

### encodeTokensArchV3 写出错误的比特，压缩数据静默损坏（intel/fastgo）

token 每 8 个一组。后 4 个 token 的码长加上前面剩下的不足一字节的位，合计少于 8 位，这 4 个 token 的码里有为 1 的位，并且后面还有下一组时，输出里会多出错误的比特。原项目的正常调用能走到：在有 AVX2、不满足 AVX-512 条件的 Intel CPU 上（ArchLevel 3），用 `NewWriterwWith4KWindow`、级别 2 压缩普通整数数组就会碰到。压缩时不报错，用标准库解压得到的内容与原文不同，错误值可能是 nil。默认的 32K 窗口试了 800 个 1 MB 的输入，没有碰到。

- 证据：在 x86 上复现。最小用例：前 4 个 token 各 8 位、全为 0，第 5 个的码占 2 位、数值为 1（先写出的一位是 1，后一位是 0），第 6 到 8 个的码是 0（1 位），其余 token 各 8 位、全为 0。位从 0 数起，输出里只应有第 32 位是 1，实测第 32 位和第 69 位都是 1。公开接口：60 个 1 MB 的 uint32 小端数组，两成元素为 0，其余为 0 到 99999 的随机数，4K 窗口、级别 2，有 21 个解压后与原文不同；其中一个（种子 7）解压得到 1048579 字节，应为 1048576，错误值为 nil，从第 792177 字节开始不同。元素为 0 的比例降到 5% 时，60 个里错 1 个。同样的数据改用 fastgo 自己的 Go 版编码循环，错误为 0 个。encodeTokensArchV4 在同一个最小用例上正确。原因：第 176 行取出的剩余字节存进 Y11 后，short_codes 分支（第 200 行）又把整个 Y2 或进 Y11，高半部多留了一份，下一组在第 149 行把它混进输出。
- 位置：[encodeTokensArchV3_amd64.s:200](../corpus/encodetokensarchv3/fastgo_deflate/upstream/encodeTokensArchV3_amd64.s#L200)、[176](../corpus/encodetokensarchv3/fastgo_deflate/upstream/encodeTokensArchV3_amd64.s#L176)、[149](../corpus/encodetokensarchv3/fastgo_deflate/upstream/encodeTokensArchV3_amd64.s#L149)
- arm64 版：[encodeTokensArchV3](../corpus/encodetokensarchv3/fastgo_deflate/arm64/) 没有这个问题，同一最小用例在 920B 上只有第 32 位为 1。这类输入没有录制，在 arm64 上与参考实现比较。

### maxBE128、minBE128 的 AVX-512 路径不比较第 9 字节（parquet-go）

机器有 AVX-512、元素不少于 16 个，并且两个值的前 9 个字节相同、第 9 字节（从 0 数）不同时，返回错误的最大值或最小值。原项目能走到：16 字节定长列和 UUID 列写文件时，writer.go 调用 page.Bounds()，再调用这两个函数。随机 UUID 很少遇到，按大端存放的小整数容易遇到。写进文件的页面最小、最大值因此可能不包含真实数据，按统计值跳过页面的读取方会漏掉数据。

- 证据：在 x86 上复现。字节反转表的低半部分写成 0x08080a0b0c0d0e0f，正确值是 0x08090a0b0c0d0e0f：下标 8 用了两次，下标 9 没有用。实测 n=16、17、100，其余元素第 9 字节为 1，第 5 个元素为 2：正确最大值是 00000000000000000002000000000000，标量路径返回它，AVX-512 返回 00000000000000000001000000000000。最小值同样出错，应返回全 0，AVX-512 返回 00000000000000000001000000000000。16 个字节逐个试过，只有第 9 字节出错；n=15 时正常。写整个文件也复现：100 个 UUID 写成一页，只有第 9 和第 15 字节不为 0，用十六进制写出这两个字节，页面最大值记成 05、63，正确是 09、00；最小值记成 05、00，正确是 01、c8。再用 parquet.Find 查文件里真实存在的值，返回 1（共 1 页），也就是没找到。仓库 README 已把它列为已知缺陷。
- 位置：[maxBE128/tables_amd64.s:2](../corpus/maxbe128/parquet_go_parquet/upstream/tables_amd64.s#L2)、[4](../corpus/maxbe128/parquet_go_parquet/upstream/tables_amd64.s#L4)、[6](../corpus/maxbe128/parquet_go_parquet/upstream/tables_amd64.s#L6)、[8](../corpus/maxbe128/parquet_go_parquet/upstream/tables_amd64.s#L8)、[minBE128/tables_amd64.s:2](../corpus/minbe128/parquet_go_parquet/upstream/tables_amd64.s#L2)、[4](../corpus/minbe128/parquet_go_parquet/upstream/tables_amd64.s#L4)、[6](../corpus/minbe128/parquet_go_parquet/upstream/tables_amd64.s#L6)、[8](../corpus/minbe128/parquet_go_parquet/upstream/tables_amd64.s#L8)
- arm64 版：[maxBE128](../corpus/maxbe128/parquet_go_parquet/arm64/)、[minBE128](../corpus/minbe128/parquet_go_parquet/arm64/) 比较全部 16 个字节，结果正确，有单独的测试。录制的对照数据把第 9 字节固定为 0，避开了这个缺陷。

### dedupe4、dedupe8 的 AVX2 路径原地去重时漏掉重复项（segmentio/asm）

dst 和 src 是同一个切片、机器支持 AVX2，并且 dedupe4 至少有 6 个元素、dedupe8 至少有 4 个元素时，返回的结果里可能仍有重复项，长度偏大，没有任何提示。Dedupe 的文档明确允许原地去重，普通调用者就会遇到。上游测试只传 nil 作 dst，所以没有发现。

- 证据：在 x86 上复现。dedupe4 输入 [0 0 0 0 1 1]，得到 [0 1 1]，应为 [0 1]。dedupe8 输入 [0 0 1 1]，得到 [0 1 1]，应为 [0 1]。随机原地调用各 10000 次，dedupe4 错 393 次，dedupe8 错 131 次；不用 AVX2 时错 0 次，dst 与 src 分开时错 0 次。换成公开的 sortedset.Dedupe 再跑 10000 次，元素为 4 字节的错 116 次，8 字节的错 54 次。同样的测试下 dedupe1、2、16、32 都没有错。原因：每次写满 16 字节，多写的部分盖住了下一轮要用来比较的前一个元素。
- 位置：[dedupe4_amd64.s:126](../corpus/dedupe4/asm_sortedset/upstream/dedupe4_amd64.s#L126)、[174](../corpus/dedupe4/asm_sortedset/upstream/dedupe4_amd64.s#L174)、[200](../corpus/dedupe4/asm_sortedset/upstream/dedupe4_amd64.s#L200)、[216](../corpus/dedupe4/asm_sortedset/upstream/dedupe4_amd64.s#L216)、[dedupe8_amd64.s:118](../corpus/dedupe8/asm_sortedset/upstream/dedupe8_amd64.s#L118)、[162](../corpus/dedupe8/asm_sortedset/upstream/dedupe8_amd64.s#L162)、[186](../corpus/dedupe8/asm_sortedset/upstream/dedupe8_amd64.s#L186)、[201](../corpus/dedupe8/asm_sortedset/upstream/dedupe8_amd64.s#L201)
- arm64 版：[dedupe4](../corpus/dedupe4/asm_sortedset/arm64/)、[dedupe8](../corpus/dedupe8/asm_sortedset/arm64/) 没有这个问题，同样的 10000 次原地测试都错 0 次。

### minFloat32、minFloat64、maxFloat32、maxFloat64 遇到 NaN 时丢掉真正的最小值或最大值（parquet-go）

切片里有 NaN 时，返回值可能既不是 NaN，也不是其余数字的最小（最大）值。两个 min 函数的标量路径三个元素就能触发，任何 x86 机器都会出现；四个函数的 AVX-512 路径在长度不小于 64（float32）或 32（float64）时触发。原项目能走到：page.Bounds() 自己跳过 NaN，写文件的统计值不受影响；但内存缓冲区的 ColumnIndex().MinValue/MaxValue 直接调用这四个函数，没有先去掉 NaN。

- 证据：在 x86 上复现。minFloat32([1, NaN, 3]) 返回 3，minFloat32([1, 3, NaN]) 返回 NaN，minFloat32([NaN, 1, 3]) 返回 1。用 Go 1.26.10 在没有 AVX-512 的 x86 机器上运行上游项目：写入 1、NaN、5 后，缓冲区给出的最小值是 5，用 parquet.Find 查找 1 返回 1（共 1 页），也就是没找到；在有 AVX-512 的机器上结果相同。在 n=128（float32）和 n=64（float64）的数组里放一个极值和一个 NaN，试遍所有位置，结果既不是极值也不是 NaN 的次数：minFloat32 标量 8001/16256、AVX-512 317/16256；minFloat64 标量 1953/4032、AVX-512 126/4032；maxFloat32 标量 0、AVX-512 318/16256；maxFloat64 标量 0、AVX-512 126/4032。另外 [+0, -0] 的最小值返回 +0，[-0, +0] 的最大值返回 -0，与 slices.Min/Max 不同，但数值相等，影响很小。原因：标量 min 用 UCOMISS 加 CMOVLCS（float64 是 UCOMISD 加 CMOVQCS），有 NaN 时进位标志也为 1，所以先换成 NaN，再换成下一个数；VMINPS/VMAXPS 遇到 NaN 总是返回固定一侧的操作数。上游测试的注释承认各实现对 NaN 的处理不同，并说调用方会先去掉 NaN，而 ColumnIndex 这条路没有这样做。
- 位置：[minFloat32_amd64.s:69](../corpus/minfloat32/parquet_go_parquet/upstream/minFloat32_amd64.s#L69)、[34](../corpus/minfloat32/parquet_go_parquet/upstream/minFloat32_amd64.s#L34)、[minFloat64_amd64.s:62](../corpus/minfloat64/parquet_go_parquet/upstream/minFloat64_amd64.s#L62)、[34](../corpus/minfloat64/parquet_go_parquet/upstream/minFloat64_amd64.s#L34)、[maxFloat32_amd64.s:34](../corpus/maxfloat32/parquet_go_parquet/upstream/maxFloat32_amd64.s#L34)、[maxFloat64_amd64.s:34](../corpus/maxfloat64/parquet_go_parquet/upstream/maxFloat64_amd64.s#L34)
- arm64 版：[minFloat32](../corpus/minfloat32/parquet_go_parquet/arm64/)、[minFloat64](../corpus/minfloat64/parquet_go_parquet/arm64/)、[maxFloat32](../corpus/maxfloat32/parquet_go_parquet/arm64/)、[maxFloat64](../corpus/maxfloat64/parquet_go_parquet/arm64/) 按 Go 的 slices.Min/Max 处理：有 NaN 就返回 NaN，-0 小于 +0，有单独的测试。

### nttMatRowVecMulAVX2 累加前少做一次约减（gmsm 的 ML-DSA）

len 至少为 2、输入都在合法范围 [0,q) 内，某一项乘积的蒙哥马利结果略大于 q，而前面的累加值又接近 q 时，返回值不小于 q=8380417，应当小于 q。单看这个函数，结果模 q 仍然正确。但上游紧接着调用 internalInverseNTTAVX2，它做减法时要求输入小于 q：同组的另一个系数更小时，减法变成负数并回绕，最后得到模 q 也不对的系数。签名、验签、生成密钥都直接调用它，正常使用可以碰到，但很少见；这样的例子已经找到：只检查 ML-DSA-87 签名循环的第一轮，试了约 5900 万条消息，有一条的签名无效，Sign 不报错，验签却不通过。

- 证据：在 x86 上复现。随机合法输入，len=2 时 100000 个多项式出现 11 个不小于 q 的，len=4 时 50000 个出现 5 个。len=2：vec=[8376841,8377039]、row=[8377911,8379654] 得到 8383637，正确是 3220；vec=[8379034,8377200]、row=[8377041,8378494] 得到 8393970，正确是 13553。用上游源码连着做逆 NTT：len=4，系数 1 取上面第二组值，系数 0 为 0，1000 个多项式全部算错，第一个里 256 个系数错了 128 个；同样输入走 Go 通用版本结果正确。另外给逆 NTT 的一个随机位置用 c+q 代替 c（c<16352），300000 次有 131 次最终结果不同。整个签名过程：密钥种子为 32 个 0，签名用的随机数全为 0，消息是整数 57711089 的 8 字节小端表示，用公开的 Sign 得到的签名通不过 VerifyWithOptions；用 purego 标签编译，同一消息的签名不同，并且能通过验证。原因：第 107 行直接累加没有约减的乘积，之后只减一次 q；同一上游文件的 nttMulAccAVX2 已经补了这次约减，注释写明是模糊测试发现的。
- 位置：[nttMatRowVecMulAVX2_amd64.s:107](../crypto/corpus/nttmatrowvecmulavx2/gmsm_mldsa/upstream/nttMatRowVecMulAVX2_amd64.s#L107)
- arm64 版：[nttMatRowVecMulAVX2](../crypto/corpus/nttmatrowvecmulavx2/gmsm_mldsa/arm64/) 先累加 64 位乘积，最后完全约减。在 920B 上同样的输入得到 3220 和 13553，随机测试没有出现不小于 q 的值。

### freeze 把一处比较的方向写反（旧版 x/crypto curve25519）

进位之后第 1 到第 4 段都是 2^51-1，即数值在 [2^255-2^51, 2^255) 内时，只有恰好等于 p=2^255-19 时结果正确：p+1 到 p+18 原样返回，没有约减；小于 p 的值被错误地减去 p，最低一段回绕，得到完全不同的数。随机输入碰到的概率约为 2^-204。但知道私钥的人可以构造一个点，让 ScalarMult 的结果落在这个范围，所以公开接口能走到，X25519 会输出错误的共享密钥。bytom 的节点间加密连接（p2p/connection/secret_connection.go）经 nacl/box 用到这个包。

- 证据：在 x86 上复现。单独运行：输入 p-1，应当原样返回，实际得到 [ffffffffffffffff,0,0,0,0]；输入 p-2 得到 [fffffffffffffffe,0,0,0,0]；输入 p+1 原样返回，应当是 1；输入 p 得到 0，正确。再把 BytomDAO/bytom 里的整个旧包编译运行，构造点使正确结果为 p-16：旧包 ScalarMult 输出 f0ffffffffffff 后面全是 0，Go 标准库 crypto/ecdh 输出 ddffff...ff7f（正是 p-16）；p-100 和 p-135 同样出错。原因：CMPQ R10,SI 后接 CMOVQLT，在 2^51-19 小于第 0 段时清除“要减 p”的标记，应当是第 0 段小于 2^51-19 时才清除。
- 位置：[freeze/linux_codeclass_and_2_more/freeze_amd64.s:50](../crypto/corpus/freeze/codeclass_and_2_more/upstream/linux_codeclass_and_2_more/freeze_amd64.s#L50)、[51](../crypto/corpus/freeze/codeclass_and_2_more/upstream/linux_codeclass_and_2_more/freeze_amd64.s#L51)。代码来自 BytomDAO/bytom、Golangltd/codeclass、eolinker/goku_lite、kubernetes-retired/contrib、mit-pdos/biscuit、seccome/Ehoney、zboya/golang_runtime_reading
- arm64 版：[freeze/linux_codeclass_and_2_more](../crypto/corpus/freeze/codeclass_and_2_more/arm64/) 按正确定义实现。同一组输入在 920B 上，p-1、p-2、p-1000、p+1、p+5、p+18 等全部正确。

### fqSqr 的 BMI2 路径丢掉一次借位（SunnyNet 收录的旧版 circl fourq）

输入两个分量的低 64 位相同、并且 a0 小于 a1 时，第一个分量 c0 变成 (a0+a1)\*(a0-a1+2^64)，不是正确的 a0²-a1²。支持 BMI2 的处理器（现在的机器）都走这条路径。随机输入碰到的概率约为 2^-65，但外部传入的坐标可以专门这样选，公开的 Point.Unmarshal 会直接对它做平方，有效的点编码会解码成不在曲线上的点。SunnyNet 里的 curve4q 包导入了它，用公开的 curve4q.Shared 计算共享密钥时，有些合法公钥会被当作非法而拒绝；在 SunnyNet 源码里没有找到再导入 curve4q 的代码。

- 证据：在 x86 上复现。a=(0, 2^64)：c0 得到 7fffffffffffffffffffffffffffffff，即 0，正确是 7ffffffffffffffffffffffffffffffd；a=(5, 2^64+5) 也得到 7fffffffffffffffffffffffffffffff，正确是 7ffffffffffffff5fffffffffffffffd。低 64 位相同的 200000 组随机输入错 100027 组，完全随机的 200000 组没有错。用上游完整源码与 circl 对比：低 64 位相同的 9955 个有效编码中 4936 个解码错误；从正确的点做标量乘，2000 次错 1033 次。公开的 curve4q.Shared：低 64 位相同的 10092 个合法公钥被拒绝 5048 个，没有得到过错误的密钥；随机生成的 9827 个合法公钥没有一个被拒绝。原因：第 148 行 SBBQ 产生的借位应由第 159 行接着用，但中间第 153 行的 ADDQ 改写了进位标志。circl 当前版本把这条 SBBQ 提前了，上面的输入全部正确。
- 位置：[fqSqr/linux_sunnynet/include/a3b7713d8a03c732_fq_amd64.h:148](../crypto/corpus/fqsqr/fourq_shared/upstream/linux_sunnynet/include/a3b7713d8a03c732_fq_amd64.h#L148)、[153](../crypto/corpus/fqsqr/fourq_shared/upstream/linux_sunnynet/include/a3b7713d8a03c732_fq_amd64.h#L153)、[159](../crypto/corpus/fqsqr/fourq_shared/upstream/linux_sunnynet/include/a3b7713d8a03c732_fq_amd64.h#L159)
- arm64 版：[fqSqr/linux_sunnynet](../crypto/corpus/fqsqr/fourq_shared/arm64/sunnynet/) 正确传递借位。同样的输入在 920B 上，低 64 位相同的 200000 组没有错误。

### fqMul、fqSqr 在没有 BMI2 的处理器上少做进位折叠（SunnyNet 收录的旧版 circl fourq）

hasBMI2 为 false，而且中间结果接近一段的边界时（例如 a0\*b0-a1\*b1 为负且低位接近 0，或分量接近 p=2^127-1），第一个分量可能比正确值多 2（模 p 不相等），两个分量都可能大于 p，而后续加法要求输入不大于 p。整体后果是解码出的点不在曲线上，标量乘结果也会错。带 BMI2 的处理器不走这条路径。随机输入 300000 组没有出错，但对方可以选择坐标，公开的 Point.Unmarshal 就能走到。SunnyNet 里只有 curve4q 包导入了它，没有找到再导入 curve4q 的代码。

- 证据：在 x86 上复现。关闭 BMI2：fqMul 计算 (0,p-1)×(0,p-1)，c0 得到 2^128-1（模 p 为 1），正确是 p-1；计算 (p-1,p-1) 的平方，c1 得到 2^127+1，正确是 2；circl 自带测试的一组数，c0 得到 340282366920938463463374607431768211454，正确是 170141183460469231731687303715884105725。fqSqr 对 (0,p-1) 和 (p-1,p-1) 得到同样的错误值。用上游完整源码与 circl 对比（关闭 BMI2）：两个分量各取 0 到 8 或 p-9 到 p-1 的 10082 个有效编码中，435 个解码错误；从正确的点做标量乘，2000 次错 15 次。circl 当前版本的同名宏多了几步折叠，并有专门测试，上面的输入全部正确。
- 位置：[fqMul/linux_sunnynet/include/a3b7713d8a03c732_fq_amd64.h:117](../crypto/corpus/fqmul/fourq_shared/upstream/linux_sunnynet/include/a3b7713d8a03c732_fq_amd64.h#L117)、[129](../crypto/corpus/fqmul/fourq_shared/upstream/linux_sunnynet/include/a3b7713d8a03c732_fq_amd64.h#L129)、[fqSqr/linux_sunnynet/include/a3b7713d8a03c732_fq_amd64.h:117](../crypto/corpus/fqsqr/fourq_shared/upstream/linux_sunnynet/include/a3b7713d8a03c732_fq_amd64.h#L117)、[129](../crypto/corpus/fqsqr/fourq_shared/upstream/linux_sunnynet/include/a3b7713d8a03c732_fq_amd64.h#L129)
- arm64 版：[fqMul/linux_sunnynet](../crypto/corpus/fqmul/fourq_shared/arm64/sunnynet/)、[fqSqr/linux_sunnynet](../crypto/corpus/fqsqr/fourq_shared/arm64/sunnynet/) 按正确定义实现，同样的输入在 920B 上全部正确。

### salsa2020XORKeyStream 一次算四块时重复累加计数器高 32 位（bytom、codeclass 收录的 x/crypto）

长度不小于 256 字节，并且 64 位块计数器的高 32 位不为 0，或在处理中进位到高 32 位时，从出错的那一块起密钥流不对，与其他正确实现不能互相解密；同一次调用里后面的块也都错。公开函数 salsa.XORKeyStream 直接接收计数器，传入这样的值就会触发。如果计数器从 0 开始，要连续加密约 256 GiB 才会遇到；bytom 自己经 nacl/secretbox 使用，每帧只有约 1 KB，不受影响。

- 证据：在 x86 上复现。密钥和随机数全为 0，块从 0 数起。计数器 2^32、256 字节：第 2、3 块错，第 2 块开头得到 7cb5f36d25083f31，应为 542ef270b565257b。计数器 2^32-1、256 字节：第 2、3 块错。计数器 2^32-3、512 字节：第 4 到 7 块错。计数器 2^32、192 字节：正确。计数器 0：都正确。直接调用汇编和经公开的 salsa.XORKeyStream 调用，出错的块相同。原因：DX 里已经有高 32 位，第 111、118、125 行又加了一次。另外两份副本 linux_crypto_and_4_more 和 linux_goku_lite 用同样的输入全部正确。
- 位置：[salsa2020XORKeyStream/linux_bytom_and_codeclass/salsa2020XORKeyStream_amd64.s:111](../crypto/corpus/salsa2020xorkeystream/salsa_shared/upstream/linux_bytom_and_codeclass/salsa2020XORKeyStream_amd64.s#L111)、[118](../crypto/corpus/salsa2020xorkeystream/salsa_shared/upstream/linux_bytom_and_codeclass/salsa2020XORKeyStream_amd64.s#L118)、[125](../crypto/corpus/salsa2020xorkeystream/salsa_shared/upstream/linux_bytom_and_codeclass/salsa2020XORKeyStream_amd64.s#L125)。代码来自 BytomDAO/bytom、Golangltd/codeclass
- arm64 版：[salsa2020XORKeyStream/linux_bytom_and_codeclass](../crypto/corpus/salsa2020xorkeystream/salsa_shared/arm64/bytom_and_codeclass/) 始终使用正确的 64 位计数器，同样的输入在 920B 上全部正确。

### Ger（f64）在步长为负时算错（gonum）

m 大于 1 且 incX 为负时，从错误的位置读 x，会越界读，也会崩溃；incY 为负时直接返回，什么都不做。公开函数 Dger 明确接受负步长，只检查长度，然后原样传给 Ger，所以普通调用方能碰到。

- 证据：在 x86 上复现。gonum v0.18.0 的公开接口（该版本的汇编与这里一致，只差换行符），Dger(m=2, n=3, alpha=1, x=[1 2], y=[10 20 30])：incX=-1 得 [0 0 0 0 0 0]，应为 [20 40 60 10 20 30]；incY=-1 得全 0，应为 [30 20 10 60 40 20]。m=1048576、incX=-1 时 Dger 直接 SIGSEGV。直接调用 Ger，x 是一段 1、2、3……的数组的前 2 个元素，incX=-1：得 [90 180 270 80 160 240]，应为 [20 40 60 10 20 30]，也就是读到了切片外的第 9 和第 8 个元素。m=100、incX=-1、x 紧靠不可访问页时发生访问错误。原因：INC_X 已经乘过 8，第 275 行又乘一次 8，起点偏移大了 8 倍；incY 小于 1 时第 279 行的 JL end 直接返回。gonum 用 noasm 标签编译的 Go 版本结果正确。
- 位置：[Ger/linux_gonum_f64/Ger_amd64.s:275](../corpus/ger/shared/upstream/linux_gonum_f64/Ger_amd64.s#L275)、[279](../corpus/ger/shared/upstream/linux_gonum_f64/Ger_amd64.s#L279)、[444](../corpus/ger/shared/upstream/linux_gonum_f64/Ger_amd64.s#L444)。代码来自 gonum/gonum、nlpodyssey/spago
- arm64 版：[Ger/linux_gonum_f64](../corpus/ger/shared/arm64/gonum_f64/) 已改正。同一测试在 920B 上得到 [20 40 60 10 20 30] 和 [30 20 10 60 40 20]，靠近不可访问页也不出错。

### Ger（f32）在步长为负时算错（gonum）

incX 为负且 m 大于 1，或 incY 为负且 n 大于 1 时，从错误的位置读 x 或 y，结果错误，会越界读，也会崩溃。公开函数 Sger 接受负步长并原样传下来，所以普通调用方能碰到。

- 证据：在 x86 上复现。公开接口 Sger(2, 3, 1, x=[1 2], y=[10 20 30])：incX=-1 得 [300 600 900 200 400 600]，应为 [20 40 60 10 20 30]，多出来的数来自 x 后面的内存；incY=-1 得全 0，应为 [30 20 10 60 40 20]。直接调用，x、y 后面还有数据时：incX=-1 得 [50 100 150 40 80 120]，incY=-1 得 [90 80 70 180 160 140]。m=100、incX=-1、x 紧靠不可访问页时发生访问错误。原因：步长已乘过 4，第 573 和 582 行又乘一次 4。另有一处错误：做完一组行后，第 639 和 701 行把 y 指针恢复成切片开头，而不是负步长的起点；m=3、n=2、incY=-1、y=[32 33] 得 [36 35 36 35 32 31]，每行应为 33 32，前两行和第三行的起点不同。只改乘数还不够。
- 位置：[Ger/linux_gonum_f32/Ger_amd64.s:573](../corpus/ger/shared/upstream/linux_gonum_f32/Ger_amd64.s#L573)、[582](../corpus/ger/shared/upstream/linux_gonum_f32/Ger_amd64.s#L582)、[639](../corpus/ger/shared/upstream/linux_gonum_f32/Ger_amd64.s#L639)、[701](../corpus/ger/shared/upstream/linux_gonum_f32/Ger_amd64.s#L701)。代码来自 gonum/gonum、nlpodyssey/spago
- arm64 版：[Ger/linux_gonum_f32](../corpus/ger/shared/arm64/gonum_f32/) 已改正，同一测试在 920B 上结果都正确，也不出错。

### archLog 对非规格化的正数返回错误的对数（Go 标准库）

x 大于 0 且小于 2.2250738585072014e-308（最小的规格化数）时，几乎都得到错误的结果：x 越小差得越多，5e-324 差约 35；只有紧挨上限的极少数值，误差小到看不出来。math.Log 在 amd64 上直接调用它，任何 Go 程序都能碰到。Go 1.26.10 自带的文件与这里完全相同。

- 证据：在 x86 上复现。math.Log(5e-324) 得 -709.0895657128241，应为 -744.4400719213812；1e-320 得 -709.0895657128236，应为 -736.8272408909739；1e-310 得 -709.0850815488945，应为 -713.801378828154；2e-308 得 -708.4483190807662，应为 -708.5030614616061。最小的规格化数 2.2250738585072014e-308 结果正确。原因：第 36 到 43 行直接取尾数并补上开头的 1，没有先把非规格化数移位。注释里写的 math.Frexp 会做这一步。
- 位置：[archLog/linux_golang_go/archLog_amd64.s:36](../corpus/archlog/golang_go/upstream/linux_golang_go/archLog_amd64.s#L36)
- arm64 版：[archLog/linux_golang_go](../corpus/archlog/golang_go/arm64/) 已改正，在 920B 上 5e-324 得 -744.4400719213812。

### L1Norm、L1NormInc 遇到多个无穷大时可能返回 NaN（gonum）

累加器已经是 +Inf，又加上一个 +Inf 时，返回 NaN，应为 +Inf。累加器变成 +Inf，可能是因为前面有 +Inf 或 -Inf，也可能是有限值相加溢出。不足 8 个元素时所有元素用同一个累加器；元素更多时，下标相差 8 的倍数的元素在主循环里用同一个。后加的是 -Inf 时结果正确。调用方能碰到：Dlangb 用这两个函数，mat.Norm 对带状矩阵求 1 范数和无穷范数时会走到。

- 证据：在 x86 上复现。两个函数都是：[+Inf +Inf] 得 NaN，[+Inf 1] 得 +Inf，[-Inf -Inf] 得 +Inf；16 个元素中 x[0]=x[8]=+Inf 得 NaN。L1Norm 另外测了：[-Inf +Inf] 得 NaN，[+Inf -Inf] 得 +Inf，[1e308 1e308 +Inf] 得 NaN。mat.Norm(2×2 全为 +Inf 的带状矩阵, 1) 和 mat.Norm(..., Inf) 都得 NaN，同样内容的稠密矩阵得 +Inf。原因：绝对值是用 max(p+x, p-x) 算的，p 和 x 都是 +Inf 时 p-x 是 NaN，MAXPD 和 MAXSD 会留下这个 NaN。
- 位置：[L1Norm/linux_gonum_f64/L1Norm_amd64.s:39](../corpus/l1norm/gonum_f64/upstream/linux_gonum_f64/L1Norm_amd64.s#L39)、[75](../corpus/l1norm/gonum_f64/upstream/linux_gonum_f64/L1Norm_amd64.s#L75)、[L1NormInc/linux_gonum_f64/L1NormInc_amd64.s:47](../corpus/l1norminc/gonum_f64/upstream/linux_gonum_f64/L1NormInc_amd64.s#L47)、[83](../corpus/l1norminc/gonum_f64/upstream/linux_gonum_f64/L1NormInc_amd64.s#L83)。代码来自 gonum/gonum、nlpodyssey/spago
- arm64 版：[L1Norm/linux_gonum_f64](../corpus/l1norm/gonum_f64/arm64/)、[L1NormInc/linux_gonum_f64](../corpus/l1norminc/gonum_f64/arm64/) 直接取绝对值再相加，以上输入在 920B 上都得 +Inf。

### GemvT 把 beta=NaN 当成 beta=1（gonum）

beta 为 NaN 且 alpha 不为 0 时，y 没有变成 NaN，NaN 被悄悄丢掉。公开函数 Dgemv 做转置乘法时原样传下 beta，调用方能碰到。

- 证据：在 x86 上复现。公开接口 Gemv(Trans, alpha=1, A=[1 2; 3 4], x=[1 1], beta=NaN, y=[5 6]) 得 [9 12]，应为 [NaN NaN]；同一接口在不转置时，或 alpha=0 时，都得 [NaN NaN]。直接调用，y=[5 6 7]：incY=1 得 [9 12 7]，incY=2 得 [9 6 13]，都等于 beta=1 的结果。原因：COMISD 比较 NaN 时也会把“相等”标志置位，后面的 JE 没有排除这种情况。GemvN 也有类似的比较，但公开接口实测结果是 NaN，不受影响。
- 位置：[GemvT/linux_gonum_f64/GemvT_amd64.s:308](../corpus/gemvt/gonum_f64/upstream/linux_gonum_f64/GemvT_amd64.s#L308)、[542](../corpus/gemvt/gonum_f64/upstream/linux_gonum_f64/GemvT_amd64.s#L542)。代码来自 gonum/gonum、nlpodyssey/spago
- arm64 版：[GemvT/linux_gonum_f64](../corpus/gemvt/gonum_f64/arm64/) 已改正，在 920B 上得 [NaN NaN 7] 和 [NaN 6 NaN]。

### Copy 在源和目标重叠时复制错误（segmentio/asm）

两段内存重叠时，一部分数据错误，不报错。有两种情况。dst 从 src 后面开始时：不用 AVX2 从 65 字节起出错，用 AVX2 从 129 字节起出错。dst 从 src 前面 1 到 62 字节开始时，只有 AVX2 路径出错，而且要长度 n 大于 128、n 除以 128 的余数不为 0、余数加提前的字节数不超过 63；例如用 Copy(b, b[1:]) 删掉开头一个字节，复制 150 字节时就会出错。Copy 是公开函数，注释没有说不能重叠；同一个库的纯 Go 版直接用内建 copy，结果正确，所以换编译选项结果也会不同。

- 证据：在 x86 上复现。不用 AVX2 时，n=65、dst=src+1，第 65 字节得到 185，应为 192；用 AVX2 时，n=129、dst=src+1，第 66 字节得到 192，应为 199。n=200 时，偏移 1 到 199 全部出错。dst 提前 1 字节、n=150 时，AVX2 路径第 87 字节得到 88，应为 87；长度 129 到 1500、提前 1 到 200 字节全部试过，出错的恰好是上面说的那些组合。长度 1 到 600、提前任意字节数，不用 AVX2 时都正确。原因：大块循环总是从前往后复制，dst 在后面时会先覆盖还没读到的源数据；AVX2 路径剩余不足 65 字节时，改为复制最后 64 字节，会重读前面的一段源数据，dst 只提前一点时，这一段已经被上一轮写过。
- 位置：[Copy_amd64.s:42](../corpus/copy/asm_mem/upstream/Copy_amd64.s#L42)、[116](../corpus/copy/asm_mem/upstream/Copy_amd64.s#L116)、[146](../corpus/copy/asm_mem/upstream/Copy_amd64.s#L146)
- arm64 版：[Copy](../corpus/copy/asm_mem/arm64/) 在 dst 提前任意字节数时都正确，有单独的测试。dst 从 src 后面开始时同样会出错，已在函数注释里写明；实测从 129 字节起出错，n=200 时 199 种偏移中有 135 种出错。

### orderOf 系列六个函数的 AVX-512 路径多比较切片后面的一个元素（parquet-go）

机器有 AVX-512，长度是 56 的倍数（64 位类型）或 240 的倍数（32 位类型）时，多读切片后面的一个元素，并拿它参加比较，有序数据会被判断错；切片末尾紧挨不可访问的内存页时直接崩溃。原项目能走到：写文件时用它判断各页最小值、最大值的顺序，一列正好有 56 页（64 位类型）或 240 页（32 位类型）就会触发，字节数组列也用 orderOfUint32 检查偏移。升序的列会被记成无序，查找从二分变为逐页扫描；字节数组列会多做一次整理。这两种情况数据本身不会错。

- 证据：在 x86 上复现。升序数据后面跟一个 0：标量返回 1，AVX-512 返回 0。全部相等、后面跟一个更小的数：标量返回 1，AVX-512 返回 -1。n 从 2 到 1000，64 位的三个函数只在 56、112、168……952 出错，32 位的三个函数只在 240、480、720、960 出错。像原项目那样用 append 得到 56 个递增值（容量 64，后面是 0），标量返回 1，AVX-512 返回 0；240 个 32 位值（容量 256）结果相同。放在不可访问页之前时，n=55、57 和 239、241 正常，n=56 和 240 出错。用 AVX-512 写整个文件也复现：每页的最小值递增时，DOUBLE 和 INT64 列正好 56 页或 112 页，FLOAT 和 INT32 列正好 240 页或 480 页，列索引记成不是升序；55、57 页和 239、241 页等相邻的页数都记成升序。原因：步数按 floor(n/8)\*8/7\*7（32 位是 floor(n/16)\*16/15\*15）计算，n=56 时最后一次从下标 49 读 8 个元素，读到下标 56，已经越界。
- 位置：[orderOfInt64_amd64.s:40](../corpus/orderofint64/parquet_go_parquet/upstream/orderOfInt64_amd64.s#L40)、[orderOfUint64_amd64.s:40](../corpus/orderofuint64/parquet_go_parquet/upstream/orderOfUint64_amd64.s#L40)、[orderOfFloat64_amd64.s:40](../corpus/orderoffloat64/parquet_go_parquet/upstream/orderOfFloat64_amd64.s#L40)、[orderOfInt32_amd64.s:48](../corpus/orderofint32/parquet_go_parquet/upstream/orderOfInt32_amd64.s#L48)、[orderOfUint32_amd64.s:48](../corpus/orderofuint32/parquet_go_parquet/upstream/orderOfUint32_amd64.s#L48)、[orderOfFloat32_amd64.s:48](../corpus/orderoffloat32/parquet_go_parquet/upstream/orderOfFloat32_amd64.s#L48)
- arm64 版：[orderOfInt64](../corpus/orderofint64/parquet_go_parquet/arm64/)、[orderOfUint64](../corpus/orderofuint64/parquet_go_parquet/arm64/)、[orderOfFloat64](../corpus/orderoffloat64/parquet_go_parquet/arm64/)、[orderOfInt32](../corpus/orderofint32/parquet_go_parquet/arm64/)、[orderOfUint32](../corpus/orderofuint32/parquet_go_parquet/arm64/)、[orderOfFloat32](../corpus/orderoffloat32/parquet_go_parquet/arm64/) 不越界。orderOfFloat64 在 920B 上实测：在不可访问页之前，n=55、56、57、112 都返回 1；后面跟一个 0 时也返回 1。这些长度的录制数据只与 amd64 标量路径对照。

### orderOfFloat32、orderOfFloat64 有 NaN 时两条路径给出相反的顺序（parquet-go）

数据中有 NaN 时，标量路径接受升序、拒绝降序，AVX-512 路径正好相反，同样的数据在不同机器上会写出不同的页面顺序标记。原项目能走到：某一页全是 NaN 时，这一页的最小值和最大值就是 NaN，写文件时会传给这两个函数。原项目自己的 Find 发现 NaN 后改为逐页查找，不受影响；其他读取程序是否受影响没有验证。

- 证据：在 x86 上复现。16 个有序值中下标 3 是 NaN：标量路径对升序返回 1、对降序返回 0；AVX-512 对升序返回 0、对降序返回 -1。开启 AVX-512 时，结果还与 NaN 的位置有关：20 个值中 NaN 在下标 10，升序返回 0、降序返回 -1；NaN 在下标 19，由末尾的标量代码处理，升序返回 1、降序返回 0。原因：标量升序用 JBE，降序用 JAE，有 NaN 时前者成立、后者不成立；AVX-512 升序用比较方式 2（小于等于，有 NaN 不成立），降序用比较方式 5（不小于，有 NaN 成立）。上游注释说汇编遇到 NaN 会报告无序，与降序返回 -1 的实测不符；纯 Go 版本又在两个方向都接受 NaN。
- 位置：[orderOfFloat64_amd64.s:50](../corpus/orderoffloat64/parquet_go_parquet/upstream/orderOfFloat64_amd64.s#L50)、[62](../corpus/orderoffloat64/parquet_go_parquet/upstream/orderOfFloat64_amd64.s#L62)、[82](../corpus/orderoffloat64/parquet_go_parquet/upstream/orderOfFloat64_amd64.s#L82)、[96](../corpus/orderoffloat64/parquet_go_parquet/upstream/orderOfFloat64_amd64.s#L96)、[orderOfFloat32_amd64.s:58](../corpus/orderoffloat32/parquet_go_parquet/upstream/orderOfFloat32_amd64.s#L58)、[70](../corpus/orderoffloat32/parquet_go_parquet/upstream/orderOfFloat32_amd64.s#L70)、[90](../corpus/orderoffloat32/parquet_go_parquet/upstream/orderOfFloat32_amd64.s#L90)、[104](../corpus/orderoffloat32/parquet_go_parquet/upstream/orderOfFloat32_amd64.s#L104)
- arm64 版：[orderOfFloat32](../corpus/orderoffloat32/parquet_go_parquet/arm64/)、[orderOfFloat64](../corpus/orderoffloat64/parquet_go_parquet/arm64/) 统一采用 amd64 标量路径的规则：NaN 不破坏升序，但破坏降序。在 920B 上实测 16 个值含一个 NaN，升序返回 1，降序返回 0，不随长度和位置改变。

### encodeInt32IndexEqual8ContiguousAVX2 把 {a,a,a,a,b,b,b,b} 误认为八个全相同（parquet-go）

一组 8 个数里前四个相同、后四个是另一个相同值时，返回的位置错误。普通数据就可能有这样的一组，RLE 编码在支持 AVX2 的机器上总是用这个版本。最终编码仍能正确解码，因为调用方会重新检查这一组，但数据被多切成许多小段，输出变大。

- 证据：在 x86 上复现。输入 {1,1,1,1,2,2,2,2}：SSE 版本返回 1（没有找到，正确），AVX2 版本返回 0。按 parquet-go 的分段规则计算 1000 组 {0,0,0,0,1,1,1,1}、位宽 1 的输出大小：用 SSE 版本为 1002 字节、1 段，用 AVX2 版本为 2000 字节、1000 段。原因：VPSHUFD 在每个 128 位半边里各自复制第一个数，后半边是和自己的第一个数比较。
- 位置：[encodeInt32IndexEqual8ContiguousAVX2_amd64.s:14](../corpus/encodeint32indexequal8contiguous/parquet_go_rle/upstream/encodeInt32IndexEqual8ContiguousAVX2_amd64.s#L14)
- arm64 版：[encodeInt32IndexEqual8Contiguous](../corpus/encodeint32indexequal8contiguous/parquet_go_rle/arm64/) 与 SSE 版本和定义一致，没有这个问题。

### 12 个 lz77Asm 函数把两个哈希表位置各多记了 1，漏掉一些重复内容（intel/fastgo）

一个普通字符后跟 8 字节以上重复时触发，普通文本压缩就会遇到。原项目的 1 级和 2 级压缩会调用其中的 V1 版。压缩结果仍能正确还原，因为使用前会再比较一次内容；只是压缩效果稍差。

- 证据：在 x86 上复现。位置 37 和 38 的内容在表里记成了 38 和 39，12 个函数都这样。压缩效果只在 lz77Asm32kL12V1 上测过，与一个修正版对比：2 MiB 日志文本，原版输出 548755 个记号，修正版 538487 个；大量重复的数据为 50631 个对 49493 个。一个小例子里，原版找到 5 字节的重复，修正版找到 7 字节。原因：compare_second 先正确记下两个位置，再把当前位置加 1 并跳到 compare_first；那里和后面的 len_dist 又用旧的两个哈希值、按新位置各写一次，覆盖了正确的值。
- 位置：[lz77Asm32kL12V1_amd64.s:509](../corpus/lz77asm32kl12v1/fastgo_deflate/upstream/lz77Asm32kL12V1_amd64.s#L509)、[lz77Asm32kL12V3_amd64.s:522](../corpus/lz77asm32kl12v3/fastgo_deflate/upstream/lz77Asm32kL12V3_amd64.s#L522)、[lz77Asm32kL12V4_amd64.s:495](../corpus/lz77asm32kl12v4/fastgo_deflate/upstream/lz77Asm32kL12V4_amd64.s#L495)、[lz77Asm32kL15V1_amd64.s:509](../corpus/lz77asm32kl15v1/fastgo_deflate/upstream/lz77Asm32kL15V1_amd64.s#L509)、[lz77Asm32kL15V3_amd64.s:522](../corpus/lz77asm32kl15v3/fastgo_deflate/upstream/lz77Asm32kL15V3_amd64.s#L522)、[lz77Asm32kL15V4_amd64.s:495](../corpus/lz77asm32kl15v4/fastgo_deflate/upstream/lz77Asm32kL15V4_amd64.s#L495)、[lz77Asm4kL12V1_amd64.s:509](../corpus/lz77asm4kl12v1/fastgo_deflate/upstream/lz77Asm4kL12V1_amd64.s#L509)、[lz77Asm4kL12V3_amd64.s:522](../corpus/lz77asm4kl12v3/fastgo_deflate/upstream/lz77Asm4kL12V3_amd64.s#L522)、[lz77Asm4kL12V4_amd64.s:495](../corpus/lz77asm4kl12v4/fastgo_deflate/upstream/lz77Asm4kL12V4_amd64.s#L495)、[lz77Asm4kL15V1_amd64.s:509](../corpus/lz77asm4kl15v1/fastgo_deflate/upstream/lz77Asm4kL15V1_amd64.s#L509)、[lz77Asm4kL15V3_amd64.s:522](../corpus/lz77asm4kl15v3/fastgo_deflate/upstream/lz77Asm4kL15V3_amd64.s#L522)、[lz77Asm4kL15V4_amd64.s:495](../corpus/lz77asm4kl15v4/fastgo_deflate/upstream/lz77Asm4kL15V4_amd64.s#L495)
- arm64 版：arm64 下的 12 个同名目录（例如 [lz77Asm32kL12V1](../corpus/lz77asm32kl12v1/fastgo_deflate/arm64/)）有意照做，以便与 amd64 的输出完全相同，port.json 里写明了这一点。

### decodeFloat（AVX2）、encodeFloat（AVX-512）的地址偏移只有 32 位（parquet-go）

一次处理的值不少于 715827882 个（约 2.86 GB），并且走向量路径时，解码读到输入之前约 2 GB 的地址，结果错误或程序崩溃；编码把数据写到输出之前约 2 GB 的地址，会破坏别的内存。直接调用公开的 bytestreamsplit 包，用 EncodeFloat、DecodeFloat、EncodeInt32 或 DecodeInt32 处理这么大的切片就能触发，包里没有长度限制。经由 Parquet 文件读写不会触发，因为页大小不超过 2^31-1 字节。

- 证据：在 x86 上复现。n=715827880 时两个函数都正确。n=715827888 时：解码的第一个值应为 0x3f000000，AVX2 路径得到 0x77000000，0x77 是事先放在 src+3n-2^32 处的字节；只映射 src 本身时，在 0x7f2b34200010 出现非法访问，而 src 从 0x7f2bb4200000 开始。编码应写到 dst+3n 的 0x3f 写到了 dst+3n-2^32，dst+3n 处仍为 0。两个函数的标量路径都正确。为了不占用几 GB 内存，测试只开放另一个缓冲区的第一页，处理完这一页就停下。原因：偏移 3\*n 用 VPMULLD 按 32 位计算，向量后一半再加 4，结果被当成有符号数；3\*715827882+4 正好超过 2^31-1。
- 位置：[decodeFloat_amd64.s:36](../corpus/decodefloat/parquet_go_bytestreamsplit/upstream/decodeFloat_amd64.s#L36)、[40](../corpus/decodefloat/parquet_go_bytestreamsplit/upstream/decodeFloat_amd64.s#L40)、[encodeFloat_amd64.s:82](../corpus/encodefloat/parquet_go_bytestreamsplit/upstream/encodeFloat_amd64.s#L82)、[90](../corpus/encodefloat/parquet_go_bytestreamsplit/upstream/encodeFloat_amd64.s#L90)
- arm64 版：[decodeFloat](../corpus/decodefloat/parquet_go_bytestreamsplit/arm64/)、[encodeFloat](../corpus/encodefloat/parquet_go_bytestreamsplit/arm64/) 用 64 位地址。在 920B 上用同样的 n=715827888，两个函数的结果都正确，没有越界。

### gather32AVX2、gather64AVX2 的组内偏移只算 32 位（parquet-go）

gather32AVX2 的步长不小于 306783379 字节，或 gather64AVX2 的步长不小于 1431655766 字节，或 gather64AVX2 的步长为负时，读到别的地址，返回错误的值，地址没有映射时会崩溃。公开的 sparse.GatherUint32、GatherUint64 接受任意步长，不做检查，可以传进去。原项目自己用结构体大小作步长，实际不会这么大，也不会为负。

- 证据：在 x86 上复现。第 i 个元素事先放 100+i。gather64AVX2：步长 1431655760 正确；步长 1431655768 得到 [100 101 102 0 104 105 106 0]，应为 100 到 107；步长 -8 得到 [100 0 0 0 104 0 0 0]。gather32AVX2：步长 306783376 正确；步长 306783380 时第 7 和第 15 个元素得到 0，应为 107 和 115；步长 -8 正确。
- 位置：[gather32AVX2_amd64.s:14](../corpus/gather32avx2/parquet_go_sparse/upstream/gather32AVX2_amd64.s#L14)、[gather64AVX2_amd64.s:14](../corpus/gather64avx2/parquet_go_sparse/upstream/gather64AVX2_amd64.s#L14)
- arm64 版：[gather32AVX2](../corpus/gather32avx2/parquet_go_sparse/arm64/)、[gather64AVX2](../corpus/gather64avx2/parquet_go_sparse/arm64/) 用 64 位偏移，上面这些步长全部正确，长度也没有限制。

### checksumAVX2、checksumSSE2 在数据超过 512 KiB 后可能算错（Clash-Legacy 收录的 sing-tun）

一次传入超过 524288 字节，且字节值较大时，校验和错误，不报错。函数没有写明长度上限。原项目用它算网络包的校验和，而一个 IP 包最多 65535 字节，所以正常使用碰不到。

- 证据：在 x86 上复现。以下初值都是 0xd7c3，按每次 256 字节递增查找。全为 0xff 时，524288 字节正确，524544 字节两个版本都返回 0xd3c3，应为 0xd7c3。随机数据从 1045248 字节开始出错，返回 0x6e4b，应为 0x6f4b。1 MiB 随机数据返回 0xc9b8，应为 0xccb8。全为 0xff 时抽查 65535 字节以内的长度，没有错误。同目录的 checksumAMD64 到 4 MiB 都正确。原因：16 位数累加在 32 位的格子里，最后合并时溢出，进位丢失。
- 位置：[checksumAVX2_amd64.s:189](../corpus/checksum/clash_legacy_tschecksum/upstream/checksumAVX2_amd64.s#L189)、[checksumSSE2_amd64.s:193](../corpus/checksum/clash_legacy_tschecksum/upstream/checksumSSE2_amd64.s#L193)
- arm64 版：[Checksum](../corpus/checksum/clash_legacy_tschecksum/arm64/) 用 64 位累加，同样的数据在 920B 上测到 4194304 字节都正确。

### arm64 版 sysMmap 把无符号的文件偏移当成有符号数（Go 运行时）

映射文件时 off 大于等于 0x80000000，本该成功的映射返回错误 75（EOVERFLOW）。Go 运行时在 Linux 上的调用（查了 cloudflare/go 的源码）都传 0，所以原项目碰不到。同名的 amd64 版没有这个问题。这是本列表里唯一一处原版 arm64 汇编的缺陷。

- 证据：在 920B 上复现。参数声明是 off uint32，第 21 行却用会扩展符号的 MOVW 读取，应为 MOVWU。用 4 GB 的稀疏文件实测：off=0x7fff0000 正常；off=0x80000000 和 0xffff0000 都返回 errno 75。amd64 原版在 x86 上用同样的偏移，映射成功，首字节分别为 0xda、0xa5，都正确。
- 位置：[sysMmap/linux_tango_and_cloudflare_go/sysMmap_arm64.s:21](../corpus/sysmmap/tango_and_cloudflare_go/upstream/linux_tango_and_cloudflare_go/sysMmap_arm64.s#L21)、[sysMmap/linux_tango_and_cloudflare_go/isolated/standalone/_body_arm64.s:21](../corpus/sysmmap/tango_and_cloudflare_go/upstream/linux_tango_and_cloudflare_go/isolated/standalone/_body_arm64.s#L21)。代码来自 bytedance/tango、cloudflare/go、golang/go、seccome/Ehoney、zboya/golang_runtime_reading
- arm64 版：[sysMmap/linux_biscuit/standalone](../corpus/sysmmap/biscuit/arm64/) 用 MOVWU 读取，同样的偏移在 920B 上全部映射成功，内容正确。

### addrOfSpinning 写死了偏移 92，在 Go 1.26 里返回另一个字段的地址（yaklang）

用 Go 1.26 编译时触发（本仓库用的就是 1.26.10）。汇编文件的构建条件只有 amd64，没有限制 Go 版本，编译时不会报错。调用者想临时增减“正在找活的线程数”，实际改的是已释放线程数 nmfreed 的高 32 位，原来要的效果不会发生，也没有任何提示。yaklang 的 go.mod 写的是 1.22.12；按 Go 1.24.6 的源码推算，偏移 92 是对的；1.25 没有核对，1.26 是错的。

- 证据：在 x86 上复现。Go 1.26.10 的调试信息显示 nmspinning 在偏移 116，nmfreed 是偏移 88 处的 8 字节整数。实测函数返回 sched+92；对它加 1 后，偏移 88 处的整数从 0 变成 4294967296。本仓库自带的测试只检查地址非空且两次相同，发现不了这个问题。
- 位置：[addrOfSpinning/linux_yaklang/addrOfSpinning_amd64.s:19](../corpus/addrofspinning/sync_shared/upstream/linux_yaklang/addrOfSpinning_amd64.s#L19)
- arm64 版：[addrOfSpinning/linux_yaklang](../corpus/addrofspinning/sync_shared/arm64/yaklang/) 照原样保留 92，注释写明在 Go 1.26 不要使用。linux_clash_legacy 目录用的是 116，与 Go 1.26 一致。

### asmFunTwiceClosureBody 把结果多写了一份到栈上，会覆盖调用者的局部变量（advanced-go-programming-book）

通过 Go 的函数值调用，而且调用者恰好把局部变量放在栈帧最底部时，返回值正确，但调用者的一个局部变量被悄悄改掉。这个函数只能通过函数值调用。原书示例的 main 没有受影响，用 Go 1.26.10 运行仍输出 2、4、8；别的调用者可能碰到。

- 证据：在 x86 上复现。局部变量原为 0x1234567，调用后变成 0x2；另一个例子里数组 {100,101} 变成 {4,101}。两次的返回值 2 和 4 都正确，因为 AX 里正好也是结果。原因：新版 Go 通过函数值调用时用寄存器返回结果，不在栈上留位置，这个函数仍执行 MOVQ AX, ret+0(FP)，写到了调用者自己的栈上。
- 位置：[asmFunTwiceClosureBody_amd64.s:10](../corpus/asmfuntwiceclosurebody/advanced_go_programming_book_main/upstream/asmFunTwiceClosureBody_amd64.s#L10)
- arm64 版：[asmFunTwiceClosureBody](../corpus/asmfuntwiceclosurebody/advanced_go_programming_book_main/arm64/) 只把结果放在 R0，不写栈，同样的测试在 920B 上局部变量保持不变。

### BLAKE2b 的 hashBlocksSSE4 用有符号比较判断进位（x/crypto，三份副本）

处理完某一块后，c[0] 达到 2^63 或以上时，c[1] 每块多加 1；c[1] 参与压缩计算，后面的摘要也会错。正常计算摘要要输入 2^63 字节才会到，实际不会发生。公开的 UnmarshalBinary 不检查计数器，载入一个计数器很大的状态就能触发。只有没有 AVX 和 AVX2 的机器才走这个函数；不过 x/crypto 的 hashBlocksAVX 和 hashBlocksAVX2（本仓库没有收录）用了同样的比较，实测结果错得一样，所以换机器也避不开。

- 证据：在 x86 上复现。三个副本结果相同。c={2^63, 0}、3 块：得到 c[1]=3，应为 0。c[0]=2^63-384、3 块：得到 c[1]=1，应为 0。c[0]=2^64-256、3 块：得到 c[1]=2，应为 1。公开接口（x/crypto，把处理器特性开关依次改为 AVX2、AVX、SSE4 和纯 Go）：载入 c[0]=2^63-128 的状态，再写入 400 字节，三种汇编得到的 BLAKE2b-256 摘要都以 ac40beae 开头，c[1]=3；纯 Go 得到 47c02d30，c[1]=0。c[0]=2^62+128 时四种结果相同。原因：加 128 之后用 CMPQ R8,$0x80 加 JGE（有符号）判断，应当用无符号的 JAE。普通短消息会让 c[0] 先减成接近 2^64 的数，加 128 后又变小，这种情况结果正确。
- 位置：[hashBlocksSSE4/linux_crypto_and_4_more/hashBlocksSSE4_amd64.s:30](../crypto/corpus/hashblockssse4/blake2b_shared/upstream/linux_crypto_and_4_more/hashBlocksSSE4_amd64.s#L30)、[hashBlocksSSE4/linux_cloudflare_go/hashBlocksSSE4_amd64.s:140](../crypto/corpus/hashblockssse4/blake2b_shared/upstream/linux_cloudflare_go/hashBlocksSSE4_amd64.s#L140)、[hashBlocksSSE4/linux_bytom_and_2_more/hashBlocksSSE4_amd64.s:142](../crypto/corpus/hashblockssse4/blake2b_shared/upstream/linux_bytom_and_2_more/hashBlocksSSE4_amd64.s#L142)。代码来自 Psiphon-Labs/psiphon-tunnel-core、golang/crypto、moby/buildkit、podman-container-tools/buildah、t8y2/motty、cloudflare/go、BytomDAO/bytom、Golangltd/codeclass、eolinker/goku_lite
- arm64 版：[hashBlocksSSE4](../crypto/corpus/hashblockssse4/blake2b_shared/arm64/) 下的三个目录按 128 位计数，同样的输入在 920B 上全部得到正确值。

### LinfDist 遇到 NaN 时会忘掉前面的最大值（gonum）

某个差值是 NaN 时，连有限的最大值也会丢，与注释里的 Go 代码不一致。gonum v0.18.0 里除了测试没有代码调用它，它又是内部函数，外部用户碰不到。

- 证据：在 x86 上复现。各元素的差为 [10 0 NaN 0 1 0] 时返回 1，注释里的循环返回 10。其他例子：[1 0 3 0 NaN] 得 NaN，注释的循环得 3；[NaN 5] 得 NaN，应为 5；[1 2 NaN 3] 得 NaN，应为 3。原因：MAXPD 和 MAXSD 在任一操作数是 NaN 时返回第二个操作数，所以 NaN 会替换已有的最大值，下一个数又会替换 NaN。
- 位置：[LinfDist/linux_gonum_f64/LinfDist_amd64.s:32](../corpus/linfdist/gonum_f64/upstream/linux_gonum_f64/LinfDist_amd64.s#L32)、[50](../corpus/linfdist/gonum_f64/upstream/linux_gonum_f64/LinfDist_amd64.s#L50)、[55](../corpus/linfdist/gonum_f64/upstream/linux_gonum_f64/LinfDist_amd64.s#L55)。代码来自 gonum/gonum、nlpodyssey/spago
- arm64 版：[LinfDist/linux_gonum_f64](../corpus/linfdist/gonum_f64/arm64/) 有意与 amd64 保持一致，在 920B 上实测 6 组输入结果都相同，说明里也写了这一点。只有结果为零时的符号不同，见 CumSum 后面那一条。

### AxpyInc、AxpyIncTo、ScalInc、ScalIncTo 在步长为 0 或错位重叠时与注释里的循环不同（gonum）

目标步长为 0，或目标与输入错位重叠，并且前面写入的值后面还要读时，结果与注释里的循环不同。查看过的 gonum 公开 BLAS 函数遇到步长 0 会 panic，所以步长 0 碰不到。错位重叠能从公开的 Daxpy 走到，但要调用者自己传入互相重叠的 x 和 y；Daxpy 不检查重叠，也没有报错。

- 证据：在 x86 上复现。AxpyInc(alpha=1, x=[1 2 3 4], y=[10], incY=0)：AxpyInc 和 AxpyIncTo 的 f32、f64 四个版本都得 14，应为 20（AxpyIncTo 的 dst 就是 y，步长都为 0）。ScalInc(alpha=2, x=[1], n=4, incX=0) 得 2，应为 16。ScalIncTo 在 dst=x[1:]、x 全为 1 时得 [1 2 2 2 2]，应为 [1 2 4 8 16]。公开接口：a 是 13 个 1，Daxpy(5, 1, a, 1, a[1:], 2) 得 [1 2 1 2 1 2 1 2 1 2 1 1 1]，逐个计算应为 [1 2 1 3 1 2 1 4 1 2 1 1 1]。原因：每组先读完 4 个数，算完再一起写回，后面的读看不到前面的写。
- 位置：[AxpyInc/linux_gonum_f64/AxpyInc_amd64.s:95](../corpus/axpyinc/shared/upstream/linux_gonum_f64/AxpyInc_amd64.s#L95)、[AxpyInc/linux_gonum_f32/AxpyInc_amd64.s:42](../corpus/axpyinc/shared/upstream/linux_gonum_f32/AxpyInc_amd64.s#L42)、[AxpyIncTo/linux_gonum_f64/AxpyIncTo_amd64.s:100](../corpus/axpyincto/shared/upstream/linux_gonum_f64/AxpyIncTo_amd64.s#L100)、[AxpyIncTo/linux_gonum_f32/AxpyIncTo_amd64.s:46](../corpus/axpyincto/shared/upstream/linux_gonum_f32/AxpyIncTo_amd64.s#L46)、[ScalInc/linux_gonum_f64/ScalInc_amd64.s:68](../corpus/scalinc/gonum_f64/upstream/linux_gonum_f64/ScalInc_amd64.s#L68)、[ScalIncTo/linux_gonum_f64/ScalIncTo_amd64.s:75](../corpus/scalincto/gonum_f64/upstream/linux_gonum_f64/ScalIncTo_amd64.s#L75)。代码来自 gonum/gonum、nlpodyssey/spago
- arm64 版：arm64 下的六个同名目录（例如 [AxpyInc/linux_gonum_f64](../corpus/axpyinc/shared/arm64/gonum_f64/)）有意保持同样的结果，说明里写了每 4 个一组先读后写。在 920B 上实测 AxpyInc、AxpyIncTo 的 f32、f64 四个版本都得 14，ScalInc 得 2，ScalIncTo 得 [1 2 2 2 2]。

### CumSum 把开头的 -0 变成 +0（gonum）

s 的开头是 -0 时，结果里零的符号错，数值大小不变，影响很小。公开函数 floats.CumSum 直接调用它，调用方能碰到，但只有看零的符号时才有差别。

- 证据：在 x86 上复现。floats.CumSum([-0 -0 -0]) 得 [0 0 0]，用 noasm 标签编译的 Go 版本得 [-0 -0 -0]。长度 1、2、5 的全 -0 输入，结果都是 +0。原因：累加值从 +0 开始，+0 加 -0 等于 +0；注释里的代码是先复制 dst[0] = s[0]。
- 位置：[CumSum/linux_gonum_f64/CumSum_amd64.s:19](../corpus/cumsum/gonum_f64/upstream/linux_gonum_f64/CumSum_amd64.s#L19)。代码来自 gonum/gonum、nlpodyssey/spago
- arm64 版：[CumSum/linux_gonum_f64](../corpus/cumsum/gonum_f64/arm64/) 有意与 amd64 一致，实测同样得 +0，说明里写了这一点。

### LinfDist 在 s 为 -0、t 为 +0 时返回 -0（gonum）

s 的元素都是 -0、t 的元素都是 +0 时返回 -0，注释里的循环返回 +0。数值相等，只有用 math.Signbit 或 1/x 才看得出差别，影响很小。gonum v0.18.0 里除了测试没有代码调用它，外部用户碰不到。

- 证据：在 x86 上复现。长度 1 到 9 都返回 -0，1/x 得 -Inf；s 和 t 互换，或两边符号相同时，返回 +0。原因：差的绝对值取 t-s 和 s-t 中较大的一个，MAXPD 和 MAXSD 在两个操作数都是零时返回第二个，这里是 s-t，即 -0；它再以同样的方式换掉初值 +0。
- 位置：[LinfDist/linux_gonum_f64/LinfDist_amd64.s:31](../corpus/linfdist/gonum_f64/upstream/linux_gonum_f64/LinfDist_amd64.s#L31)、[49](../corpus/linfdist/gonum_f64/upstream/linux_gonum_f64/LinfDist_amd64.s#L49)。代码来自 gonum/gonum、nlpodyssey/spago
- arm64 版：[LinfDist/linux_gonum_f64](../corpus/linfdist/gonum_f64/arm64/) 直接取绝对值，结果为零时总是 +0，有单独的测试；长度 1 到 39 的各种零符号组合在 920B 上都得 +0。

### decodeHuffmanAsmArchV3 发现距离越界时返回的错误码调用方不认识，损坏的数据被当作正常数据（intel/fastgo）

DEFLATE 数据里某次复制的距离超过已经输出的字节数时，数据是非法的。汇编能发现，返回 errno=-1-距离；但 decode_amd64.go 只认识 -1、-2、-3，距离不小于 3 时不报错，继续往下解码。这次复制的内容是输出缓冲区里原有的字节，其中可能有同一个 Reader 在 Reset 之前解出的数据。ArchLevel 不小于 3 的机器（有 AVX2 的 Intel CPU）用公开的 flate.NewReader 就能碰到，只有损坏或恶意构造的输入才会这样。gzip 和 zlib 有校验和，损坏的数据通常仍会被发现，但构造数据的人可以把校验和也算对。汇编和调用方单独看都说得通，错在两边对不上。

- 证据：在 x86 上复现，标准库作对照。固定码的块，10 个字符后接一次长度 10 的复制，再接 100 个字符：距离从 11 到 32768，fastgo 都返回 120 字节，错误为 nil；标准库返回前 10 个字节和 corrupt input before offset 13。先解一段含 SECRET 的数据，Reset 后再解距离越界的数据，输出里出现了 SECRET。把同样的内容包成 gzip，并填上相符的校验和，fastgo 正常返回，标准库报错。20000 段正常数据各改 1 位：两边都报错 712 段，只有标准库报错 7661 段；用 noasmtest 标签编译的 fastgo 报错 8373 段，与标准库一致。原因：第 281 行起把错误码算成 -1 减距离，而距离 1、2 正好对应调用方认识的 -2、-3。调用方把其余负数都当作距离错误处理就能改正。
- 位置：[decodeHuffmanAsmArchV3_amd64.s:282](../corpus/decodehuffmanasmarchv3/fastgo_flate/upstream/decodeHuffmanAsmArchV3_amd64.s#L282)、[283](../corpus/decodehuffmanasmarchv3/fastgo_flate/upstream/decodeHuffmanAsmArchV3_amd64.s#L283)
- arm64 版：[decodeHuffmanAsmArchV3](../corpus/decodehuffmanasmarchv3/fastgo_flate/arm64/) 有意返回同样的错误码，函数注释里写明了含义。接入时，调用方要补上对其余负数的处理，否则有同样的问题。

### decodeAVX2URI 把 URL 字母表里没有的 / 当作 63 解码（segmentio/asm）

用 URL 字母表解码，输入不少于 45 个字符，前面按 32 个字符一块处理的部分含有 / 时，非法输入被接受并解出数据，而标准库会报错。公开接口 URLEncoding、RawURLEncoding 的 Decode 和 DecodeString 直接调用它，外部输入就能触发。较短的输入，以及末尾由标准库处理的部分，仍会拒绝 /，所以同一个字符在不同位置结果不同。

- 证据：在 x86 上复现。逐个试 256 个字节值，被接受的有 65 个，比字母表多出 /。按原项目 Decode 的写法解码 48 个字符（10 个 A、一个 /、37 个 A）：汇编得到 36 字节，第 8、9 字节是 0f c0，错误为 nil；标准库返回 illegal base64 data at input byte 10。原因：第 61 行把 _ 换成 /，再按 / 的规则查表，没有排除本来就是 / 的字符。
- 位置：[decodeAVX2URI/linux_asm/decodeAVX2URI_amd64.s:60](../corpus/decodeavx2uri/asm/upstream/linux_asm/decodeAVX2URI_amd64.s#L60)、[61](../corpus/decodeavx2uri/asm/upstream/linux_asm/decodeAVX2URI_amd64.s#L61)。代码来自 ccfos/huatuo、segmentio/asm
- arm64 版：[decodeAVX2URI/linux_asm](../corpus/decodeavx2uri/asm/arm64/) 有意保持与原版一致，同样接受 /，在 920B 上实测输出相同。port.json 里已说明。

### decodeByteArrayAVX2x128bits 遇到长度超过 16 字节的值时只写前 16 字节（parquet-go）

定长 16 字节的列使用 DELTA_BYTE_ARRAY 编码，而文件里写的某个值长度超过 16 时，不报错，返回的数据里混有未写入的旧内容。正常文件不会这样，损坏或恶意构造的文件可以。decodeFixedLenByteArray 只检查前缀不超过上一个值、后缀总长不超过输入，不检查每个值是否正好 16 字节。输出缓冲区来自复用池，而且不清零，所以可能把以前处理过的数据带出来，用公开的 GenericReader 读文件时已经实际出现。

- 证据：在 x86 上复现。测试照抄了 parquet-go 的调用代码。前缀全为 0，后缀为 48、16、16、16、16，输出缓冲区事先填满字母 S。第一个值应为三遍 0123456789abcdef，实际是一遍 0123456789abcdef 后跟 32 个 S。总长仍返回 112，没有错误。同一段代码不走汇编时结果正确。公开的 delta.ByteArrayEncoding.DecodeFixedLenByteArray：第一个值为 17、24、32、33、48 字节时都返回错误的数据，错误为 nil，只多 1 字节就会出错。整个文件：把字符串列的类型改成定长 16 字节，第一个值为 48 字节，用 40 到 1000 行各做一个文件，先读一个正常文件再读它，有 97 个没有报错，其中 94 个读出了前一个文件里的内容；用 purego 标签编译时，没有读出前一个文件的内容。之后的 checkPageDataCapacity 只检查数据够不够长，发现不了这个问题。
- 位置：[decodeByteArrayAVX2x128bits_amd64.s:24](../corpus/decodebytearrayavx2x128bits/parquet_go_delta/upstream/decodeByteArrayAVX2x128bits_amd64.s#L24)、[26](../corpus/decodebytearrayavx2x128bits/parquet_go_delta/upstream/decodeByteArrayAVX2x128bits_amd64.s#L26)
- arm64 版：[decodeByteArrayAVX2x128bits](../corpus/decodebytearrayavx2x128bits/parquet_go_delta/arm64/) 没有这个问题，任何长度的值都完整写出，也只读写切片以内的内存，有单独的测试。在 920B 上实测第一个值为 0 到 400 字节，结果全部正确。

## 崩溃或停不下来（11 条）

### xorSrc0、xorSrc1 要求 src1 按 16 字节对齐，不对齐就崩溃（codeclass 收录的 templexxx/xor）

长度不小于 16，且 src1 的地址不是 16 的倍数时，程序因内存访问错误崩溃。公开函数 BytesSrc0、BytesSrc1、BytesSameLen 直接把参数传进来，注释只要求长度，没提对齐，所以普通调用者能碰到。在 codeclass 源码里没找到这个库以外的调用者。

- 证据：在 x86 上复现。长度 16、17、24、32、64、100，src1 地址除以 16 余 1 或余 8 时全部崩溃，余 0 时全部正确；长度 15 不受影响。长度 24 时，崩溃前只写对了末尾 8 字节。Go 1.26.10 里 make([]byte,24) 得到的切片 1000 个中有 500 个不对齐。照原库自带测试的写法，从长度 1 起逐个用 make 分配并调用 xorSrc0，到长度 18 就崩溃；公开的 BytesSrc0、BytesSrc1、BytesSameLen 也都在长度 18 崩溃，Bytes 试到 290 没有崩溃。原因：第 37 行 XORPD (SRC1)(POS\*1), X0 直接以内存作操作数，这条指令要求地址按 16 字节对齐；src0 用的 MOVOU 没有这个要求。
- 位置：[xorSrc0_amd64.s:37](../corpus/xorsrc0/codeclass_xor/upstream/xorSrc0_amd64.s#L37)、[xorSrc1_amd64.s:37](../corpus/xorsrc1/codeclass_xor/upstream/xorSrc1_amd64.s#L37)
- arm64 版：[xorSrc0](../corpus/xorsrc0/codeclass_xor/arm64/) 没有对齐要求，同样的测试在 920B 上 21 组全部正确。[xorSrc1](../corpus/xorsrc1/codeclass_xor/arm64/) 用同样的 21 组测试，也全部正确。

### Sum、Sum2、Search 改写帧指针寄存器 BP 后不恢复，开着执行跟踪时整个程序会崩溃（advanced-go-programming-book、ristretto）

程序开启了 runtime/trace，而 goroutine 恰好在这些函数刚返回、包装函数还没恢复 BP 时被抢占，运行时就会按 BP 逐层回溯调用栈，把残留的数据当地址读，进程以 SIGSEGV 退出，recover 接不住。参数没有特殊要求，普通调用就能碰到。Sum 和 Sum2 来自书中示例；Search 来自 ristretto，正式代码的 B 树查找会调用它。没有开执行跟踪时，计算结果正确，也没有看到异常。

- 证据：在 x86 上复现。在调用前后读 BP：Sum 调用前 0x32e9fe1e0688，调用后 0x1234（就是第二个参数）；Sum2 调用前 0x3e23e1134688，调用后 0x1234（最后一个元素）；Search 调用前 0xb7a2a74c688，调用后 0x100（返回值）。再让 8 个 goroutine 循环调用，开启 trace.Start(io.Discard)，主协程不停执行 runtime.GC()：三个函数各跑一次，都在 40 秒内崩溃，位置都是 runtime.fpTracebackPCs。Sum 和 Sum2 的出错地址是 0x123c，即 0x1234+8；Search 的出错地址是 0xc，即返回值 4 加 8。再用完整的 ristretto 模块，8 个 goroutine 循环调用公开的 Tree.Get 并开启执行跟踪，同样在 runtime.fpTracebackPCs 崩溃。原因：三个函数的栈帧都是 0，汇编器不会自动保存 BP。
- 位置：[Sum/linux_advanced_go_programming_book_sum/Sum_amd64.s:6](../corpus/sum/shared/upstream/linux_advanced_go_programming_book_sum/Sum_amd64.s#L6)、[Sum2_amd64.s:16](../corpus/sum2/advanced_go_programming_book_instr/upstream/Sum2_amd64.s#L16)、[Search_amd64.s:15](../corpus/search/ristretto_simd/upstream/Search_amd64.s#L15)。代码来自 chai2010/advanced-go-programming-book、dgraph-io/ristretto
- arm64 版：[Sum/linux_advanced_go_programming_book_sum](../corpus/sum/shared/arm64/advanced_go_programming_book_sum/)、[Sum2](../corpus/sum2/advanced_go_programming_book_instr/arm64/)、[Search](../corpus/search/ristretto_simd/arm64/) 都不使用帧指针寄存器 R29，没有这个问题。

### mixBlocksSSE2、xorBlocksSSE2 用 BP 计数却不恢复，调用者的帧指针变成 0（goku_lite 收录的 x/crypto argon2）

每次调用都会发生。processBlockSSE（Argon2）每处理一块都会调用这两个函数，正常使用就能触发。异或结果不受影响，但从函数返回到调用者自己返回之前，靠帧指针取得的调用栈会被截断，阻塞分析这类性能分析结果会缺少上层函数。没有看到崩溃。

- 证据：在 x86 上复现。调用前把 BP 设为 0x1234，返回后两个函数都是 0x0。再让 inner 先调用汇编、然后等待通道：阻塞分析只记录到 chanrecv1、inner；不调用汇编时能记录到 chanrecv1、inner、middle、outer、TestD 等完整调用栈。原因与上一条相同：栈帧大小为 0，Go 汇编器不会自动保存 BP。另一份副本 linux_crypto_and_5_more 不用 BP，没有这个问题。
- 位置：[mixBlocksSSE2/linux_goku_lite/mixBlocksSSE2_amd64.s:15](../crypto/corpus/mixblockssse2/argon2_shared/upstream/linux_goku_lite/mixBlocksSSE2_amd64.s#L15)、[xorBlocksSSE2/linux_goku_lite/xorBlocksSSE2_amd64.s:15](../crypto/corpus/xorblockssse2/argon2_shared/upstream/linux_goku_lite/xorBlocksSSE2_amd64.s#L15)
- arm64 版：[mixBlocksSSE2/linux_goku_lite](../crypto/corpus/mixblockssse2/argon2_shared/arm64/goku_lite/)、[xorBlocksSSE2/linux_goku_lite](../crypto/corpus/xorblockssse2/argon2_shared/arm64/goku_lite/) 不使用帧指针寄存器 R29，没有这个问题（只读过代码）。

### blocksAmd64SSE2 要求状态按 16 字节对齐，没有写明，不对齐时程序崩溃（codeclass、psiphon-tunnel-core 收录的 Yawning/chacha20）

状态地址不是 16 的倍数时，程序直接退出，报 unexpected fault address 0x0、fatal error: fault。codeclass 版处理任意块数都会触发，psiphon 版要处理 4 块及以上。NewCipher 单独分配的 Cipher 是 144 字节，地址正好对齐，不会触发；使用者把 Cipher 按值放进自己的结构体（例如前面有一个 uint64），再调用公开的 ReKey，就可能不对齐。机器支持 AVX2 时，codeclass 版处理单块仍走这个函数；psiphon 版的多块会改走 AVX2 函数，所以只在没有 AVX2 的机器上触发。psiphon-tunnel-core 的 QUIC 混淆和 prng 包使用它，都是用 NewCipher 单独分配，实测 501 个地址全部对齐，不会触发；收录的 codeclass 源码里没有找到使用它的代码。

- 证据：在 x86 上复现。结构体第一个字段是 uint64，后面按值放 Cipher，状态地址除以 16 余 8。codeclass 版处理 1、2、3、4、5 块全部崩溃；psiphon 版处理 1、2、3 块正常，4、5 块崩溃。余数为 0 时，两版测的 1 块和 4 块都正常。原因：codeclass 版用 MOVO 读状态，这条指令要求对齐；psiphon 版已把这些读取改成 MOVOU，但第 270 行起的 PADDL 0(AX) 等指令仍要求对齐，漏改了。
- 位置：[blocksAmd64SSE2/linux_codeclass/blocksAmd64SSE2_amd64.s:22](../crypto/corpus/blocksamd64sse2/chacha20_shared/upstream/linux_codeclass/blocksAmd64SSE2_amd64.s#L22)、[348](../crypto/corpus/blocksamd64sse2/chacha20_shared/upstream/linux_codeclass/blocksAmd64SSE2_amd64.s#L348)、[blocksAmd64SSE2/linux_psiphon_tunnel_core/blocksAmd64SSE2_amd64.s:270](../crypto/corpus/blocksamd64sse2/chacha20_shared/upstream/linux_psiphon_tunnel_core/blocksAmd64SSE2_amd64.s#L270)。代码来自 Golangltd/codeclass、Psiphon-Labs/psiphon-tunnel-core
- arm64 版：[blocksAmd64SSE2/linux_codeclass](../crypto/corpus/blocksamd64sse2/chacha20_shared/arm64/codeclass/)、[blocksAmd64SSE2/linux_psiphon_tunnel_core](../crypto/corpus/blocksamd64sse2/chacha20_shared/arm64/psiphon_tunnel_core/) 没有对齐要求，状态地址除以 16 余 8 时，1 到 5 块在 920B 上都正常。

### dictionaryBoundsBE128 收到非 nil 的空切片时停不下来（parquet-go）

indexes 长度为 0、但指针不是 nil 时（例如 s[:0]），把切片后面的内存当作下标一直读，直到遇到无效下标或非法地址。原项目目前走不到：be128Dictionary.Bounds 和 indexedPage.Bounds 都先检查长度大于 0，只有直接调用这个函数才会触发。

- 证据：在 x86 上复现。切片后面是 [2 1 0 3 99] 时，返回最小值第 0 项、最大值第 3 项、err=1，正确结果是 nil、nil、0。切片后面是不可访问的内存页时直接出错。原因：DX 先算成末尾指针（起始地址加长度乘 4），第 21 行再用 CMPQ DX, $0 判断是否为空，只有 nil 切片才成立；当前指针在第一次比较前已经加 4，所以不会停。同组其他 dictionaryBounds 函数用长度判断，没有这个问题。另外，下标只与 len(dict) 的低 32 位比较，长度为 1<<32 时合法下标 1、2 也返回 err=1；但 NewDictionary 不接受超过 2^31-1 个值的字典，所以走不到。
- 位置：[dictionaryBoundsBE128_amd64.s:21](../corpus/dictionaryboundsbe128/parquet_go_parquet/upstream/dictionaryBoundsBE128_amd64.s#L21)
- arm64 版：[dictionaryBoundsBE128](../corpus/dictionaryboundsbe128/parquet_go_parquet/arm64/) 先按长度判断，空切片返回 nil、nil、0，并用完整的 64 位长度检查下标，有单独的测试。

### 8 个 \_\_euclideanDistance 函数在长度为 0 时一直往后读，直到崩溃（monetr）

两个切片长度都为 0 时发生访问错误，应返回 0，外层的纯 Go 版本就是这样。外层函数 EuclideanDistance32 和 EuclideanDistance64 只检查长度能否被 32 或 16 整除，0 能通过检查。项目里现有的调用用的向量至少有 32 个元素，所以目前碰不到。长度不是整数倍时外层函数会先 panic，不算缺陷。

- 证据：在 x86 上复现。8 个函数用长度 0、紧靠不可访问页的切片调用，全部发生访问错误；长度 32 都正常返回。原因：循环先读再减 16，减完才判断是否等于 0，长度 0 变成 -16，之后要绕过整个 64 位范围才会停。
- 位置：[__euclideanDistance32_AVX_amd64.s:34](../corpus/euclideandistance32/monetr_calc/upstream/__euclideanDistance32_AVX_amd64.s#L34)、[__euclideanDistance32_AVX_FMA_amd64.s:32](../corpus/euclideandistance32/monetr_calc/upstream/__euclideanDistance32_AVX_FMA_amd64.s#L32)、[__euclideanDistance32_AVX512_amd64.s:34](../corpus/euclideandistance32/monetr_calc/upstream/__euclideanDistance32_AVX512_amd64.s#L34)、[__euclideanDistance32_AVX512_FMA_amd64.s:32](../corpus/euclideandistance32/monetr_calc/upstream/__euclideanDistance32_AVX512_FMA_amd64.s#L32)、[__euclideanDistance64_AVX_amd64.s:34](../corpus/euclideandistance64/monetr_calc/upstream/__euclideanDistance64_AVX_amd64.s#L34)、[__euclideanDistance64_AVX_FMA_amd64.s:32](../corpus/euclideandistance64/monetr_calc/upstream/__euclideanDistance64_AVX_FMA_amd64.s#L32)、[__euclideanDistance64_AVX512_amd64.s:34](../corpus/euclideandistance64/monetr_calc/upstream/__euclideanDistance64_AVX512_amd64.s#L34)、[__euclideanDistance64_AVX512_FMA_amd64.s:32](../corpus/euclideandistance64/monetr_calc/upstream/__euclideanDistance64_AVX512_FMA_amd64.s#L32)
- arm64 版：[EuclideanDistance32](../corpus/euclideandistance32/monetr_calc/arm64/)、[EuclideanDistance64](../corpus/euclideandistance64/monetr_calc/arm64/) 接受任意长度，长度 0 实测返回 0。

### xorfwd、xorbkd 只能处理不小于 8 的 4 的倍数，其他长度越界读写直到崩溃（v2ray-core、Xray-core 的 mKCP）

长度为 0、4，或不是 4 的倍数时，xorfwd 往缓冲区后面改写，xorbkd 往缓冲区前面改写，都一直到崩溃。同一个包里供其他架构使用的 Go 版接受任何长度，汇编版没有写明限制。原项目碰不到：v2ray 和 Xray 都先丢弃过短的包，再把长度补成 4 的倍数，传进来的至少是 8 字节。

- 证据：在 x86 上复现。长度 0、4、5、6、7、9、13 全部崩溃，长度 8、12 正确。例如 xorfwd 长度 4 时，缓冲区末尾后面第一个字节就触发越界；xorfwd 长度 0 时，崩溃前改掉了后面 47 个字节；xorbkd 长度 4 时，访问到缓冲区前 4 字节处崩溃。原因：循环每次把剩余长度减 4，只在恰好等于 0 时退出，越过 0 以后不会停；比较只看低 32 位，长度 0 和 4 理论上在处理约 4 GiB 后会停，不是 4 的倍数时永远不停。
- 位置：[xorfwd/linux_v2fly_v2ray_core_and_v2ray_v2ray_core_kcp/xorfwd_amd64.s:17](../corpus/xorfwd/v2fly_v2ray_core_and_v2ray_v2ray_core_kcp/upstream/linux_v2fly_v2ray_core_and_v2ray_v2ray_core_kcp/xorfwd_amd64.s#L17)、[xorbkd/linux_v2fly_v2ray_core_and_v2ray_v2ray_core_kcp/xorbkd_amd64.s:20](../corpus/xorbkd/v2fly_v2ray_core_and_v2ray_v2ray_core_kcp/upstream/linux_v2fly_v2ray_core_and_v2ray_v2ray_core_kcp/xorbkd_amd64.s#L20)。代码来自 XTLS/Xray-core、master-coder-ll/v2ray-web-manager、v2fly/v2ray-core、v2ray/v2ray-core
- arm64 版：[xorfwd](../corpus/xorfwd/v2fly_v2ray_core_and_v2ray_v2ray_core_kcp/arm64/)、[xorbkd](../corpus/xorbkd/v2fly_v2ray_core_and_v2ray_v2ray_core_kcp/arm64/) 接受任何长度，同样的长度在 920B 上全部正确，不越界。

### xorBytesSSE2、xorBytes 在 n 为 0 时不退出，一直往后改写内存直到崩溃（psiphon-tunnel-core 收录的 pion/transport、Go 标准库 crypto/subtle）

只有直接用 n=0 调用才会触发，函数注释没有写明这个限制。pion/transport 唯一的调用者 XorBytes，以及 Go 标准库的 subtle.XORBytes，在 n 为 0 时都先返回，所以碰不到。两个函数的指令相同，标准库那份只多了两条 PCALIGN。

- 证据：在 x86 上复现。两个函数结果相同：传入 4096 字节的缓冲区和 n=0，4096 字节全部被改写，随后访问越界崩溃。原因：n=0 被当成 16 的倍数，进入每次 16 字节的循环；循环先加 16，再判断是否等于 n，永远不等于 0。
- 位置：[xorBytesSSE2/linux_psiphon_tunnel_core_xor/xorBytesSSE2_amd64.s:28](../corpus/xorbytessse2/psiphon_tunnel_core_xor/upstream/linux_psiphon_tunnel_core_xor/xorBytesSSE2_amd64.s#L28)、[xorBytes/linux_tango_and_psiphon_tunnel_core/xorBytes_amd64.s:29](../crypto/corpus/xorbytes/tango_and_psiphon_tunnel_core/upstream/linux_tango_and_psiphon_tunnel_core/xorBytes_amd64.s#L29)。代码来自 Psiphon-Labs/psiphon-tunnel-core、bytedance/tango、cloudflare/go、golang/go
- arm64 版：[xorBytesSSE2/linux_psiphon_tunnel_core_xor](../corpus/xorbytessse2/psiphon_tunnel_core_xor/arm64/) 在 n=0 时直接返回，实测改写 0 字节。标准库的 xorBytes 本来就有 arm64 版，不在移植范围内。

### AxpyInc、AxpyIncTo、ScalInc、ScalIncTo（f64）和 DotInc、DdotInc（f32）在 n 为负时越界读写（gonum）

n 转成 int 后为负数时发生访问错误，前四个函数崩溃前已改写数据。注释里的循环是 i < int(n)，应一次也不执行。这些是 gonum 的内部函数，没有发现项目内会传入负数的调用，算作潜在问题。

- 证据：在 x86 上复现。6 个函数用 n=-1 和 8 个元素、末尾紧靠不可访问页的切片，全部发生访问错误；例如 AxpyInc（f64）先把 y 从 8 个 1 改成 [2 3 4 5 6 7 8 9]，然后崩溃。原因：只判断 n 是否等于 0（JE），之后按无符号数右移当作循环次数。同族的 AxpyInc 和 AxpyIncTo（f32）、DotInc（f64）用的是带符号判断，n=-1 时正常返回，不改数据。
- 位置：[AxpyInc/linux_gonum_f64/AxpyInc_amd64.s:60](../corpus/axpyinc/shared/upstream/linux_gonum_f64/AxpyInc_amd64.s#L60)、[AxpyIncTo/linux_gonum_f64/AxpyIncTo_amd64.s:61](../corpus/axpyincto/shared/upstream/linux_gonum_f64/AxpyIncTo_amd64.s#L61)、[ScalInc/linux_gonum_f64/ScalInc_amd64.s:56](../corpus/scalinc/gonum_f64/upstream/linux_gonum_f64/ScalInc_amd64.s#L56)、[ScalIncTo/linux_gonum_f64/ScalIncTo_amd64.s:62](../corpus/scalincto/gonum_f64/upstream/linux_gonum_f64/ScalIncTo_amd64.s#L62)、[DotInc/linux_gonum_f32/DotInc_amd64.s:26](../corpus/dotinc/shared/upstream/linux_gonum_f32/DotInc_amd64.s#L26)、[DdotInc/linux_gonum_f32/DdotInc_amd64.s:26](../corpus/ddotinc/gonum_f32/upstream/linux_gonum_f32/DdotInc_amd64.s#L26)。代码来自 gonum/gonum、nlpodyssey/spago
- arm64 版：arm64 下的六个同名目录在 n 小于等于 0 时什么都不做。例如 [AxpyInc/linux_gonum_f64](../corpus/axpyinc/shared/arm64/gonum_f64/) 和 [DotInc/linux_gonum_f32](../corpus/dotinc/shared/arm64/gonum_f32/)。六个都在 920B 上实测过 n=-1，正常返回且数据不变，也都有单独的测试。

### blocksAVX、blocksSSE2、blocksSSE41 收到不足 64 字节的输入时一直越界读到崩溃（dcrd）

输入不足 64 字节时，不会得到可以恢复的 panic，而是一直往后读内存，直到碰到不可读的地址，整个程序退出。Blocks 的说明要求至少 64 字节，同时写明不足时会 panic，与实际不符。它是内部包，外部不能直接调用；上游唯一的调用者 hasher.go 每次都传入不少于 64 字节，所以目前走不到，影响很小。

- 证据：在 x86 上复现。普通的 63 字节切片：三个版本都以 fatal error: fault 退出，测试里的 recover 没有起作用。数据紧贴不可访问页时，0 和 63 字节都出错；64、65、128 字节都正常。原因：块数算出来是 0，循环末尾先减 1 再判断是否为 0，几乎不会结束。
- 位置：[blocks/linux_dcrd_compress/blocksAVX_amd64.s:120](../crypto/corpus/blocks/shared/upstream/linux_dcrd_compress/blocksAVX_amd64.s#L120)、[1253](../crypto/corpus/blocks/shared/upstream/linux_dcrd_compress/blocksAVX_amd64.s#L1253)、[blocks/linux_dcrd_compress/blocksSSE2_amd64.s:104](../crypto/corpus/blocks/shared/upstream/linux_dcrd_compress/blocksSSE2_amd64.s#L104)、[1678](../crypto/corpus/blocks/shared/upstream/linux_dcrd_compress/blocksSSE2_amd64.s#L1678)、[blocks/linux_dcrd_compress/blocksSSE41_amd64.s:120](../crypto/corpus/blocks/shared/upstream/linux_dcrd_compress/blocksSSE41_amd64.s#L120)、[1309](../crypto/corpus/blocks/shared/upstream/linux_dcrd_compress/blocksSSE41_amd64.s#L1309)
- arm64 版：[blocks/linux_dcrd_compress](../crypto/corpus/blocks/shared/arm64/dcrd_compress/) 只处理完整的块，不足 64 字节时什么也不做，也不会 panic，已在 920B 上运行。

### accumSSE2 要求密钥按 16 字节对齐，没有写明，不对齐时程序崩溃（bytedance/gopkg 的 xxhash3）

输入超过 1024 字节，且密钥地址不是 16 的倍数时，发生内存访问错误。同一个包的 accumAVX2 没有这个要求。原项目只传包内 192 字节的全局密钥，链接器把它放在 32 的倍数上，所以公开函数碰不到；单独使用这个函数的人会遇到。只有没有 AVX2 的机器才走 SSE2 版本。

- 证据：在 x86 上复现。输入 1025、1241、5000 字节，密钥地址除以 16 余 1、2、4、8、15 时都崩溃，余 0 时正常；输入 64 和 1024 字节时不受影响。同样的输入 accumAVX2 全部正常。原因：每 1024 字节做一次的混合直接用 PXOR 读内存里的密钥，这条指令要求 16 字节对齐；其余位置用的是不要求对齐的 MOVOU。
- 位置：[accum/xxhash3/accumSSE2_amd64.s:559](../corpus/accum/shared/upstream/xxhash3/accumSSE2_amd64.s#L559)、[568](../corpus/accum/shared/upstream/xxhash3/accumSSE2_amd64.s#L568)、[577](../corpus/accum/shared/upstream/xxhash3/accumSSE2_amd64.s#L577)、[586](../corpus/accum/shared/upstream/xxhash3/accumSSE2_amd64.s#L586)
- arm64 版：[accum/xxhash3](../corpus/accum/shared/arm64/xxhash3/) 没有对齐要求，同样的长度和密钥地址在 920B 上全部正常。

## 读写切片之外的内存（7 条）

### CopySlice_AVX2 不看参数 len，会写到 dst 之外（advanced-go-programming-book）

它把 len(src) 向上取整到 32 的倍数，至少 32 字节，按这个长度复制。len(src) 不是 32 的正整数倍时，会读到 src 后面；取整后的长度大于 len(dst) 时，会写到 dst 后面：相邻数据可能被覆盖，切片末尾紧挨不可访问的内存时会报错。len 小于 len(src) 时，会复制多于要求的字节。原项目自己的示例就会触发：examples/ch3.x/cfun 里，dst 为 32 字节，src 为 40 字节，len 传 32。

- 证据：在 x86 上复现。写入字节数：dst 32、src 40、len 32（书中示例的参数）写 64 字节，超出 dst 32 字节；三者都为 0 时写 32；都为 10 时写 32；都为 33 时写 64；dst 64、src 64、len 0 写 64；dst 64、src 64、len 32 写 64；dst 128、src 32、len 128 只写 32。把 32 字节的 dst 放在保护页前，用书中示例的参数调用，发生内存访问错误。原因：第 10 行读的是帧偏移 32，那里是 len(src)，参数 len 在偏移 48。
- 位置：[CopySlice_AVX2_amd64.s:10](../corpus/copyslice_avx2/advanced_go_programming_book_asmpkg/upstream/CopySlice_AVX2_amd64.s#L10)、[18](../corpus/copyslice_avx2/advanced_go_programming_book_asmpkg/upstream/CopySlice_AVX2_amd64.s#L18)
- arm64 版：[CopySlice_AVX2](../corpus/copyslice_avx2/advanced_go_programming_book_asmpkg/arm64/) 同样不使用参数 len，但只复制 min(len(dst), len(src)) 字节，不越界。上面的用例在 920B 上分别写 32、0、10、33、64、64、32 字节，保护页用例正常。

### 两个 decompress4x 主循环遇到损坏的输入时写到 dst 后面，最多 6 字节和 2 字节（huatuo 收录的 klauspost/compress）

decompress4x_8b_main_loop_amd64 每轮给四段输出各写 4 字节，decompress4x_main_loop_amd64 各写 2 字节；是否写满只在每轮开头检查，而且只看第一段。dst 的容量不是 16 的倍数（后者是 4 的倍数）时，第四段比第一段短，损坏的输入会让最后一轮写到 dst 后面。公开函数 huff0 的 Decoder.Decompress4X 能走到；实测每次都返回错误，但后面的内存已经改了。文档要求 dst 的容量正好等于解压后的长度；容量给小了，正常数据也会越界。经 zstd 解压时没有发现危害：那里的缓冲区由 Go 分配，多写的字节落在分配时补齐的空余部分。klauspost/compress 1.20.2 已经没有这个问题。

- 证据：在 x86 上用 1.18.0 版复现，汇编和调用代码与 huatuo 收录的相同。两个函数各用 10000 段损坏的数据，解压后长度 1000 到 1199：前者有 4965 段写到 dst 后面，越界 1 到 6 字节；后者有 1 段，越界 1 字节。正常数据解压后为 1200 字节，dst 容量只给 1009 时，前者越界 6 字节，后者 2 字节。dst 后面紧挨不可访问的内存页、容量 1005 或 1009 时，程序崩溃。经 zstd 解压 700 个损坏的帧，相邻数据没有改变。1.20.2 版用同样的损坏数据，越界 0 次。
- 位置：[decompress4x_8b_main_loop_amd64.s:20](../corpus/decompress4x_8b_main_loop_amd64/huatuo_huff0/upstream/decompress4x_8b_main_loop_amd64.s#L20)、[366](../corpus/decompress4x_8b_main_loop_amd64/huatuo_huff0/upstream/decompress4x_8b_main_loop_amd64.s#L366)、[decompress4x_main_loop_amd64.s:19](../corpus/decompress4x_main_loop_amd64/huatuo_huff0/upstream/decompress4x_main_loop_amd64.s#L19)、[245](../corpus/decompress4x_main_loop_amd64/huatuo_huff0/upstream/decompress4x_main_loop_amd64.s#L245)。代码来自 ccfos/huatuo
- arm64 版：[decompress4x_8b_main_loop_amd64](../corpus/decompress4x_8b_main_loop_amd64/huatuo_huff0/arm64/)、[decompress4x_main_loop_amd64](../corpus/decompress4x_main_loop_amd64/huatuo_huff0/arm64/) 与原版写入的范围相同，在 920B 上实测同样最多越界 6 字节和 2 字节，函数注释里写明了需要的空间。

### BytesToLowerASCII 的长度判断写反了（sourcegraph）

dst 和 src 长度不同时按较长的处理，会越界写 dst，或越界读 src。原项目的三处调用都先把两者截成相同长度，所以碰不到。

- 证据：在 x86 上复现。dst 3 字节、src 5 字节时写了 5 字节；20 对 40 时写了 40 字节；dst 为 0、src 为 5 时也写了 5 字节。原因：注释说取两个长度中较小的，以免越界写；第 8 行的 JLT 却在 src 较短时跳过赋值，结果取了较大的。
- 位置：[BytesToLowerASCII_amd64.s:8](../corpus/bytestolowerascii/sourcegraph_public_snapshot_casetransform/upstream/BytesToLowerASCII_amd64.s#L8)
- arm64 版：[BytesToLowerASCII](../corpus/bytestolowerascii/sourcegraph_public_snapshot_casetransform/arm64/) 按注释取较小的长度，同样的输入在 920B 上写入字节数全部正确。

### Search 在长度为 0 或不是 8 的倍数时读到切片之外（ristretto）

它每 8 个字才检查一次长度，最多多读 7 个 8 字节的字，切片后面紧挨不可访问的内存时会报错；切片后面的数据（只有偶数位置的字）还会影响返回值，返回的位置可能超过键的个数。函数是导出的，注释没有写长度要求，同一项目给其他架构用的 Go 版会专门处理这类长度。ristretto 的 B 树在 4 个键以上就调用它，传入长度是键数的两倍，常常不是 8 的倍数。但那里多读的内存仍在同一页内，而且正常建树时，节点里总有一个不小于查找值的键，所以没有得到错误结果。

- 证据：在 x86 上复现。切片末尾紧挨保护页时，长度 0、2、10 都发生内存访问错误，长度 8 和 16 正常，分别返回 4 和 8。空切片后面的内存是 0、7、7、7 等，查找 1 时返回 1，应为 0。用 ristretto 的节点类型手工构造：253 个键 1 到 253，页号 1001，查找 254，返回 255，应为 253；254 个键查找 255，也返回 255，应为 254。用公开接口建一棵 20 万个大键加 2000 个小键的树，2000 个小键全部能正确查到。
- 位置：[Search_amd64.s:19](../corpus/search/ristretto_simd/upstream/Search_amd64.s#L19)、[37](../corpus/search/ristretto_simd/upstream/Search_amd64.s#L37)
- arm64 版：[Search](../corpus/search/ristretto_simd/arm64/) 对任意长度都不越界。同样的用例在 920B 上全部正常：长度 0、2、10 分别返回 0、1、5，后面有数据的空切片返回 0。

### gatherBitsAVX2 会多读最后一个元素后面 3 字节（parquet-go）

它每个元素读 4 字节。步长不小于 4，而布尔字段在结构体的最后几个字节（例如 struct{A [3]byte; B bool}），元素个数是 8 的倍数时，会越过数据末尾读 3 字节。写入布尔列时会这样调用；它的检查只要求步长不小于 4，没有考虑字段在结构体里的位置。只有数据正好结束在内存页末尾、下一页又不可访问时才会崩溃，平时很少见；否则结果正确。

- 证据：在 x86 上复现。8 个这样的结构体从 0x7fea65c05fe0 开始，正好结束在页末 0x7fea65c06000，下一页不可访问。gatherBitsDefault 返回 73，正确；gatherBitsAVX2 在 0x7fea65c06000 出现非法访问。
- 位置：[gatherBitsAVX2_amd64.s:19](../corpus/gatherbits/parquet_go_sparse/upstream/gatherBitsAVX2_amd64.s#L19)
- arm64 版：[gatherBits](../corpus/gatherbits/parquet_go_sparse/arm64/) 只读需要的字节，同样的布局下返回 73，没有越界。

### 12 个 lz77Asm 函数会读到输入末尾之后，最多 3 字节（intel/fastgo）

输入不短于 16 字节，处理到末尾时仍在输出普通字符时发生。后面的内存不可访问时崩溃；可访问时多读的字节不会用到，结果不受影响。原项目碰不到：它的缓冲区总比传入的数据至少多 3 字节，正好够用。函数本身没有写明需要这 3 字节。

- 证据：在 x86 上复现。长度 16 到 199 的随机数据、每种长度两次，后面不可访问时 368 次全部崩溃；后面留 1 字节可读时崩溃 185 次，留 2 字节 1 次，留 3 字节 0 次。12 个函数结果都相同。原因：第 152 行先读下一个位置起的 16 字节，之后才检查是否到了末尾。
- 位置：[lz77Asm32kL12V1_amd64.s:152](../corpus/lz77asm32kl12v1/fastgo_deflate/upstream/lz77Asm32kL12V1_amd64.s#L152)、[lz77Asm32kL12V3_amd64.s:152](../corpus/lz77asm32kl12v3/fastgo_deflate/upstream/lz77Asm32kL12V3_amd64.s#L152)、[lz77Asm32kL12V4_amd64.s:152](../corpus/lz77asm32kl12v4/fastgo_deflate/upstream/lz77Asm32kL12V4_amd64.s#L152)、[lz77Asm32kL15V1_amd64.s:152](../corpus/lz77asm32kl15v1/fastgo_deflate/upstream/lz77Asm32kL15V1_amd64.s#L152)、[lz77Asm32kL15V3_amd64.s:152](../corpus/lz77asm32kl15v3/fastgo_deflate/upstream/lz77Asm32kL15V3_amd64.s#L152)、[lz77Asm32kL15V4_amd64.s:152](../corpus/lz77asm32kl15v4/fastgo_deflate/upstream/lz77Asm32kL15V4_amd64.s#L152)、[lz77Asm4kL12V1_amd64.s:152](../corpus/lz77asm4kl12v1/fastgo_deflate/upstream/lz77Asm4kL12V1_amd64.s#L152)、[lz77Asm4kL12V3_amd64.s:152](../corpus/lz77asm4kl12v3/fastgo_deflate/upstream/lz77Asm4kL12V3_amd64.s#L152)、[lz77Asm4kL12V4_amd64.s:152](../corpus/lz77asm4kl12v4/fastgo_deflate/upstream/lz77Asm4kL12V4_amd64.s#L152)、[lz77Asm4kL15V1_amd64.s:152](../corpus/lz77asm4kl15v1/fastgo_deflate/upstream/lz77Asm4kL15V1_amd64.s#L152)、[lz77Asm4kL15V3_amd64.s:152](../corpus/lz77asm4kl15v3/fastgo_deflate/upstream/lz77Asm4kL15V3_amd64.s#L152)、[lz77Asm4kL15V4_amd64.s:152](../corpus/lz77asm4kl15v4/fastgo_deflate/upstream/lz77Asm4kL15V4_amd64.s#L152)
- arm64 版：[lz77Asm32kL12V1](../corpus/lz77asm32kl12v1/fastgo_deflate/arm64/) 不越界读，同样的 368 次在 920B 上全部正常；其余 11 个目录也各运行了 368 次，全部正常。

### samplePolyCBD3AVX2 最后一次读取越过 192 字节输入的末尾 8 字节（gmsm 的 ML-KEM）

每次调用都会发生。多读的 8 字节不参与计算，结果不受影响；如果 192 字节缓冲区后面紧接着不可访问的页，程序会因非法内存访问而崩溃。上游在 η=3（ML-KEM-512）时直接调用它，传入的是 192 字节的局部数组，后面通常还有可读内存，所以实际使用中一般看不出来。

- 证据：在 x86 上复现。把 192 字节缓冲区放在不可访问页之前，最后一个字节地址是 0x7f60fbeeffff，函数在地址 0x7f60fbef0000 触发内存错误；放在普通缓冲区里则正常返回。原因：每轮读 32 字节，只前进 24 字节，最后一轮从偏移 168 读到 199。
- 位置：[samplePolyCBD3AVX2_amd64.s:75](../crypto/corpus/samplepolycbd3avx2/gmsm_mlkem/upstream/samplePolyCBD3AVX2_amd64.s#L75)
- arm64 版：[samplePolyCBD3AVX2](../crypto/corpus/samplepolycbd3avx2/gmsm_mlkem/arm64/) 不越界：每次处理 48 字节，最后一组从偏移 32 读取。在 920B 上用同样的缓冲区布局，没有触发内存错误。

## 结果正确但变慢（7 条）

### Dot、IP、L2 返回前没有执行 VZEROUPPER，在部分处理器上每次调用多花约 120 ns（weaviate、milvus）

结果正确。在下面的服务器处理器上，任何长度、每次调用都会变慢；在桌面处理器 Core i7-10700 上测 Dot，看不出变慢。milvus 在有 AVX2 的机器上用 IP 和 L2 计算距离，正常使用就会碰到；weaviate 的 Dot 在查看的源码版本里只在测试中用到，正式代码用的是另外的函数。

- 证据：在 x86 上复现。把原文件复制一份，只在 RET 前加 VZEROUPPER，在同一进程里交替测量，每项取 5 轮最小值。3 个元素：Dot 124.1 ns，改后 5.1 ns。1536 个元素：Dot 179.6 对 55.4 ns，IP 179.6 对 55.4 ns，L2 198.0 对 71.3 ns。长度 0：Dot 122.3 对 3.2 ns，IP 121.8 对 3.2 ns，L2 122.6 对 3.5 ns。只把最后的 MOVSS 换成 VMOVSS 没有改善（Dot 3 个元素仍为 124.8 ns）。原函数后面接 1000 步普通浮点运算，总时间是 1859.1 ns，加了 VZEROUPPER 后为 1724.4 ns。以上在服务器处理器上测得。i7-10700 上只测了 Dot 的 3 个和 1536 个元素，原版与改后相差不到 5%；IP 和 L2 没有在它上面测。
- 位置：[Dot_amd64.s:55](../corpus/dot/weaviate_asm/upstream/Dot_amd64.s#L55)、[IP_amd64.s:55](../corpus/ip/milvus_asm/upstream/IP_amd64.s#L55)、[L2_amd64.s:64](../corpus/l2/asm_shared/upstream/L2_amd64.s#L64)。代码来自 weaviate/weaviate、milvus-io/milvus
- arm64 版：[Dot](../corpus/dot/weaviate_asm/arm64/)、[IP](../corpus/ip/milvus_asm/arm64/)、[L2](../corpus/l2/asm_shared/arm64/) 不受影响，arm64 没有这种切换代价。

### validatePrefixAndSuffixLengthValuesAVX2 返回前没有执行 VZEROUPPER，在部分处理器上每次调用多花约 120 ns（parquet-go）

长度个数不少于 8 时触发。每次解码 DELTA_BYTE_ARRAY 数据页都会调用它，正常使用就会遇到。结果正确；函数返回后寄存器高半部分没有清零，在下面的服务器处理器上，之后执行的旧式 SSE 指令要多花时间，在桌面处理器 Core i7-10700 上看不出变慢。

- 证据：在 x86 上复现。8 个值要 123.6 ns，4 个值（不走向量路径）只要 5.0 ns。副本只在 RET 前加一条 VZEROUPPER，其他不变，两者交替测量，结果相同：n=8 降到 5.6 ns，n=64 从 132.7 降到 12.7 ns，n=256 从 160.3 降到 39.7 ns。函数里第 99、109 行的 MOVQ 是旧式 SSE 编码，但只读取向量寄存器，换成 VMOVQ 后用时不变。以上在服务器处理器上测得；i7-10700 上测了 n=8 和 256，原版不比改后慢。
- 位置：[validatePrefixAndSuffixLengthValuesAVX2_amd64.s:145](../corpus/validateprefixandsuffixlengthvaluesavx2/parquet_go_delta/upstream/validatePrefixAndSuffixLengthValuesAVX2_amd64.s#L145)
- arm64 版：[validatePrefixAndSuffixLengthValuesAVX2](../corpus/validateprefixandsuffixlengthvaluesavx2/parquet_go_delta/arm64/) 不受影响，arm64 没有这种切换代价。

### encodeInt32Bitpack1to16bitsAVX2 开头混用一条旧式 SSE 指令，在部分处理器上每次调用多花约 117 ns（parquet-go）

位宽 1 到 16 的任何调用都会触发。RLE 编码对每一段不重复的数据调用一次，正常使用就会遇到，段越短影响越大。结果正确；在下面的服务器处理器上变慢，在桌面处理器 Core i7-10700 上看不出变慢。

- 证据：在 x86 上复现。副本只把第 12、19 行的 MOVQ 换成 VMOVQ，其他不变：1 组 8 个值从 122.3 降到 4.6 ns，4 组从 126.0 降到 9.1 ns，16 组从 150.1 降到 32.2 ns，128 组从 369.0 降到 253.2 ns。原因：第 19 行的 MOVQ DI, X1 是旧式 SSE 编码，这时 Y6 到 Y9 已经写过，高半部分不为零。以上在服务器处理器上测得；i7-10700 上测了 1、16、128 组，原版与改后相差不到 5%。
- 位置：[encodeInt32Bitpack1to16bitsAVX2_amd64.s:19](../corpus/encodeint32bitpack1to16bitsavx2/parquet_go_rle/upstream/encodeInt32Bitpack1to16bitsAVX2_amd64.s#L19)
- arm64 版：[encodeInt32Bitpack1to16bitsAVX2](../corpus/encodeint32bitpack1to16bitsavx2/parquet_go_rle/arm64/) 不受影响，arm64 没有这种切换代价。

### encodeAVX2、decodeAVX2URI 开头混用旧式 PINSRB 指令，在部分处理器上每次调用多花 126 ns 和 234 ns 左右（segmentio/asm）

在下面的服务器处理器上，每次调用都有一次固定开销，数据越短影响越大；在桌面处理器 Core i7-10700 上看不出变慢。编码从 28 字节起、URL 解码从 45 个字符起就会用到它们，公开接口可以走到。结果正确，只是慢。

- 证据：在 x86 上复现。原版和只把 PINSRB 换成 VPINSRB 的版本轮流运行，各取 200 轮最小值，输出相同。编码 28 字节：130.5 ns，改后 4.5 ns；URL 解码 45 个字符：238.8 ns，改后 5.1 ns；对照 decodeAVX2：4.8 ns，改后 4.7 ns。原因：第一条 VPBROADCASTB 写了 YMM 寄存器之后，又执行旧式 SSE 编码的 PINSRB；编码函数有 1 次，URL 解码有 2 次，用时差也大约是一倍。decodeAVX2 只有一条 PINSRB，而且在所有 YMM 指令之前，所以不受影响。以上在服务器处理器上测得；i7-10700 上同样比较，两个函数的原版与改后相差不到 5%。
- 位置：[encodeAVX2/linux_asm/encodeAVX2_amd64.s:18](../corpus/encodeavx2/asm/upstream/linux_asm/encodeAVX2_amd64.s#L18)、[decodeAVX2URI/linux_asm/decodeAVX2URI_amd64.s:42](../corpus/decodeavx2uri/asm/upstream/linux_asm/decodeAVX2URI_amd64.s#L42)、[49](../corpus/decodeavx2uri/asm/upstream/linux_asm/decodeAVX2URI_amd64.s#L49)。代码来自 ccfos/huatuo、segmentio/asm
- arm64 版：[encodeAVX2/linux_asm](../corpus/encodeavx2/asm/arm64/)、[decodeAVX2URI/linux_asm](../corpus/decodeavx2uri/asm/arm64/) 用 NEON，没有这种状态切换，不受影响。

### 四个 ML-KEM 解码函数混用旧式 SSE 指令或返回前缺少 VZEROUPPER，在部分处理器上用时是改后的 7 到 13 倍（gmsm）

ML-KEM 解密时使用这些函数，结果正确。在下面的服务器处理器上，每次调用都会变慢：每个环元素要 136.4 到 154.5 ns，改掉后只要 11.9 到 20.6 ns。在桌面处理器 Core i7-10700 上看不出变慢。

- 证据：在 x86 上复现。原版和只改这几条指令的版本轮流运行，各取 200 轮最小值，输出相同。decodeAndDecompressU10AVX2：136.4 ns，改后 17.5 ns；decodeAndDecompressU11AVX2：141.5 ns，改后 20.6 ns；ringDecodeAndDecompress5AVX2：154.5 ns，改后 14.5 ns；ringDecodeAndDecompress4AVX2：150.9 ns，改后 11.9 ns。前三个只把 MOVOU、MOVQ、PINSRW 换成对应的 VEX 编码指令（VMOVDQU、VMOVQ、VPINSRW），第四个只在 RET 前加 VZEROUPPER，它的代价由返回后执行的 SSE 指令承担。以上在服务器处理器上测得；i7-10700 上同样比较，四个函数的原版与改后相差不到 5%。
- 位置：[decodeAndDecompressU10AVX2_amd64.s:63](../crypto/corpus/decodeanddecompressu10avx2/gmsm_mlkem/upstream/decodeAndDecompressU10AVX2_amd64.s#L63)、[decodeAndDecompressU11AVX2_amd64.s:99](../crypto/corpus/decodeanddecompressu11avx2/gmsm_mlkem/upstream/decodeAndDecompressU11AVX2_amd64.s#L99)、[ringDecodeAndDecompress5AVX2_amd64.s:87](../crypto/corpus/ringdecodeanddecompress5avx2/gmsm_mlkem/upstream/ringDecodeAndDecompress5AVX2_amd64.s#L87)、[89](../crypto/corpus/ringdecodeanddecompress5avx2/gmsm_mlkem/upstream/ringDecodeAndDecompress5AVX2_amd64.s#L89)、[ringDecodeAndDecompress4AVX2_amd64.s:104](../crypto/corpus/ringdecodeanddecompress4avx2/gmsm_mlkem/upstream/ringDecodeAndDecompress4AVX2_amd64.s#L104)
- arm64 版：不受影响，NEON 没有这种状态切换。port.json 记录的 920B 用时：[ringDecodeAndDecompress4AVX2](../crypto/corpus/ringdecodeanddecompress4avx2/gmsm_mlkem/arm64/) 15.8 ns，[ringDecodeAndDecompress5AVX2](../crypto/corpus/ringdecodeanddecompress5avx2/gmsm_mlkem/arm64/) 19.0 ns，[decodeAndDecompressU10AVX2](../crypto/corpus/decodeanddecompressu10avx2/gmsm_mlkem/arm64/) 20.8 ns，[decodeAndDecompressU11AVX2](../crypto/corpus/decodeanddecompressu11avx2/gmsm_mlkem/arm64/) 27.7 ns。

### 8 个 lz77Asm V3、V4 函数用完 AVX 后没有清理寄存器，在部分处理器上处理可压缩数据时比 V1 慢（intel/fastgo）

输入里有 8 字节以上的重复内容，就会走到 AVX2 或 AVX-512 比较，结果正确。在下面的服务器处理器上，本该更快的版本用时反而是 V1 的 2.5 到 3.5 倍；在桌面处理器 Core i7-10700 上，32kL12 的 V3 比 V1 快。fastgo 的代码只调用 V1，V3 和 V4 没有被用到。

- 证据：在 x86 上复现。实测 32kL12 三个版本，每 16 KiB 用时：日志文本 V1 33.4 微秒、V3 115.6、V4 114.0；在比较结束处只加一条 VZEROUPPER 后，V3 和 V4 都是 34.4。大量重复的数据 V1 3.7 微秒、V3 9.2、V4 10.0；加上后分别为 3.3 和 3.6。随机数据几乎没有差别。以上在服务器处理器上测得；i7-10700 上只测了 32kL12 的 V1 和 V3。其余 6 个文件只读过代码：8 个文件都没有 VZEROUPPER，而循环其余部分仍是旧式 SSE 指令，两者混用在一些处理器上会变慢。
- 位置：[lz77Asm32kL12V3_amd64.s:441](../corpus/lz77asm32kl12v3/fastgo_deflate/upstream/lz77Asm32kL12V3_amd64.s#L441)、[lz77Asm32kL12V4_amd64.s:440](../corpus/lz77asm32kl12v4/fastgo_deflate/upstream/lz77Asm32kL12V4_amd64.s#L440)、[lz77Asm32kL15V3_amd64.s:441](../corpus/lz77asm32kl15v3/fastgo_deflate/upstream/lz77Asm32kL15V3_amd64.s#L441)、[lz77Asm32kL15V4_amd64.s:440](../corpus/lz77asm32kl15v4/fastgo_deflate/upstream/lz77Asm32kL15V4_amd64.s#L440)、[lz77Asm4kL12V3_amd64.s:441](../corpus/lz77asm4kl12v3/fastgo_deflate/upstream/lz77Asm4kL12V3_amd64.s#L441)、[lz77Asm4kL12V4_amd64.s:440](../corpus/lz77asm4kl12v4/fastgo_deflate/upstream/lz77Asm4kL12V4_amd64.s#L440)、[lz77Asm4kL15V3_amd64.s:441](../corpus/lz77asm4kl15v3/fastgo_deflate/upstream/lz77Asm4kL15V3_amd64.s#L441)、[lz77Asm4kL15V4_amd64.s:440](../corpus/lz77asm4kl15v4/fastgo_deflate/upstream/lz77Asm4kL15V4_amd64.s#L440)
- arm64 版：不受影响，arm64 没有这种切换代价。V1、V3、V4 对应的目录（例如 [lz77Asm32kL12V3](../corpus/lz77asm32kl12v3/fastgo_deflate/arm64/)）用同一份代码。

### MultiSum64Uint128 的 AVX-512 循环跳过了 VZEROUPPER（parquet-go）

机器有 AVX-512、元素不少于 16 个时，每次调用都会发生。哈希结果不受影响。函数返回后，向量寄存器的高位仍处于使用状态，在部分处理器上可能拖慢后面的 SSE 代码；在测试用的英特尔机器上没有测到变慢，属于轻微问题。原项目计算 16 字节列的布隆过滤器时会走到，但紧接着调用的 filterInsertBulk 会执行 VZEROUPPER（AVX2 路径），把状态清掉；直接使用公开的 bloom/xxhash 包时没有这一步。

- 证据：在 x86 上复现。用 XGETBV 读取寄存器使用状态：调用后为 0xc6，AVX 和 ZMM 高位都在使用；补一条 VZEROUPPER 后为 0x82。随后运行同一段 SSE 循环，最短时间分别为 2.928 微秒和 2.914 微秒，没有明显差别。原因：第 228 行用 JE loop 离开循环，直接跳到第 283 行 VZEROUPPER 之后的 loop 标签；第 282 行又是无条件跳回，所以第 283 行执行不到。同一项目的另外四个 MultiSum64 函数都会执行到 VZEROUPPER。
- 位置：[MultiSum64Uint128_amd64.s:228](../corpus/multisum64uint128/parquet_go_xxhash/upstream/MultiSum64Uint128_amd64.s#L228)、[283](../corpus/multisum64uint128/parquet_go_xxhash/upstream/MultiSum64Uint128_amd64.s#L283)
- arm64 版：[MultiSum64Uint128](../corpus/multisum64uint128/parquet_go_xxhash/arm64/) 不受影响，arm64 没有对应的寄存器高位状态问题。

## 本仓库自带测试的问题（2 条）

### hashBlocks（BLAKE2s）和 hashBlocksSSE4（BLAKE2b）的“固定向量”测试没有比对结果

注释写着“固定住准确的期望值”，代码只检查输出不全为 0，然后打印摘要，汇编算错时测试照样通过。BLAKE2b 的三个目录只有这一项功能测试，等于没有核对结果；BLAKE2s 另有一项测试，比较 SSE2、SSSE3、SSE4 三个版本，三个版本错得一样时也发现不了。直接运行本仓库自带的测试就会遇到，与原项目无关。未改动的汇编算得对。

- 证据：在 x86 上复现。在副本里把三个 BLAKE2s 汇编的常量 0x6a09e667 改成 0x6a09e668，三个目录的两项测试仍全部通过，打印的摘要是 36e7298f...，正确值是 56f34e8b...。把 BLAKE2b 的 0x6a09e667f3bcc908 改成 0x6a09e667f3bcc909，三个目录的测试也都通过，摘要是 9e9b80a1...，正确值以 c3582f71... 开头。未改动的汇编：BLAKE2s 摘要与 Python hashlib 完全一致，BLAKE2b 的前 32 字节与 hashlib 一致。
- 位置：[hashBlocks/linux_crypto_and_2_more/hashblocks_test.go:69](../crypto/corpus/hashblocks/blake2s_shared/upstream/linux_crypto_and_2_more/hashblocks_test.go#L69)、[hashBlocks/linux_bytom_and_2_more/hashblocks_test.go:69](../crypto/corpus/hashblocks/blake2s_shared/upstream/linux_bytom_and_2_more/hashblocks_test.go#L69)、[hashBlocks/linux_cloudflare_go/hashblocks_test.go:69](../crypto/corpus/hashblocks/blake2s_shared/upstream/linux_cloudflare_go/hashblocks_test.go#L69)、[hashBlocksSSE4/linux_crypto_and_4_more/hashblocks_test.go:30](../crypto/corpus/hashblockssse4/blake2b_shared/upstream/linux_crypto_and_4_more/hashblocks_test.go#L30)、[hashBlocksSSE4/linux_bytom_and_2_more/hashblocks_test.go:30](../crypto/corpus/hashblockssse4/blake2b_shared/upstream/linux_bytom_and_2_more/hashblocks_test.go#L30)、[hashBlocksSSE4/linux_cloudflare_go/hashblocks_test.go:30](../crypto/corpus/hashblockssse4/blake2b_shared/upstream/linux_cloudflare_go/hashblocks_test.go#L30)
- arm64 版：[hashBlocks](../crypto/corpus/hashblocks/blake2s_shared/arm64/)、[hashBlocksSSE4](../crypto/corpus/hashblockssse4/blake2b_shared/arm64/) 下的测试另外写了参考实现，并核对摘要（TestPort、TestPortDigest），没有这个问题。

### accum/xxh3 的测试传入的密钥太短，汇编读到密钥切片之外

运行 TestAccumCrossKernel，长度为 64 和 128 的两组就会发生：密钥切片与数据一样长，而这些函数固定使用 192 字节的密钥。平时读到的是相邻的堆内存，三个版本读到的内容相同，所以测试照常通过，看不出问题。原项目 zeebo/xxh3 总是传 192 字节的密钥，不受影响。

- 证据：在 x86 上复现。让密钥切片的末尾紧贴不可访问页：长度 64 和 128 时，accumSSE、accumAVX2、accumAVX512 全部出错；长度 256 和 1024 时都正常。最后一段数据用的是密钥第 121 到 184 字节，AVX-512 版一开始就读完整个 192 字节。
- 位置：[accum/xxh3/accum_test.go:19](../corpus/accum/shared/upstream/xxh3/accum_test.go#L19)
- arm64 版：[accum/xxh3](../corpus/accum/shared/arm64/xxh3/) 的接口说明写明密钥为 192 字节。
