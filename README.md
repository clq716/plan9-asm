# Go Plan 9 汇编在鲲鹏 920B 上的移植与优化

**[arm64/](arm64/README.md)** 收录从 AMD64 移植到 ARM64 的实现。**[amd64_arm64_opt/](amd64_arm64_opt/README.md)** 收录对上游已有 ARM64 汇编的复核结果，包括提速后采用的新版本和保留的官方版本。

## 选用哪个目录

| 上游情况 | 从这里开始 | 鲲鹏 920B 实测 | 查函数与耗时 |
|---|---|---|---|
| 只有 AMD64 汇编 | [arm64/](arm64/README.md) · 359 个移植目录 | 344 个目录有纯 Go 对照，加速倍数中位数 **2.85×** | [移植索引](arm64/index.csv) · [1,755 组输入](arm64/results.csv) |
| 已有 ARM64 汇编 | [amd64_arm64_opt/](amd64_arm64_opt/README.md) · 315 个复核目录 | 154 个目录换用新实现，相对官方 ARM64 汇编的加速倍数中位数 **1.48×**。其余 161 个目录保留官方实现 | [替换结论](amd64_arm64_opt/index.csv) · [1,419 组输入](amd64_arm64_opt/results.csv) |

两行使用不同的对照。每组按“对照耗时 ÷ 新实现耗时”计算，先取同一目录各组输入的中位数，再跨目录取中位数。第一行只统计有纯 Go 对照的目录，第二行只统计采用新实现的目录。数据来自原始 920B 实测，按当前通用语料重新汇总。

## 从两个例子开始

| 函数 | 输入 | 对照 | ARM64 实现 | 加速倍数 |
|---|---|---:|---:|---:|
| [网络校验和 checksumNEON](arm64/checksumAVX2/) | 40 字节 | 纯 Go 5.544 ns | 6.270 ns | 0.88× |
| [网络校验和 checksumNEON](arm64/checksumAVX2/) | 1,500 字节 | 纯 Go 70.95 ns | 24.43 ns | 2.90× |
| [xxHash Sum64](amd64_arm64_opt/Sum64/linux_xxhash_and_5_more/) | 1,024 字节 | 官方 ARM64 汇编 85.67 ns | 63.31 ns | 1.35× |

在 Linux ARM64 上使用 Go 1.24 或更高版本，从仓库根目录运行功能测试和基准。两个示例都不要求可选 CPU 特性。

```bash
go -C arm64 test -count=1 -bench=. ./checksumAVX2
go -C amd64_arm64_opt test -count=1 -bench=. ./Sum64/linux_xxhash_and_5_more
```

接入其他函数前，先在索引中核对 CPU 特性，再看对应目录的 `decl_arm64.go` 和 `port.json` 或 `opt.json`。长度、重叠和对齐要求因函数而异。部分实现在短输入上会变慢，可在逐项测速表里查找接近实际负载的输入。

## 查找源码与验证记录

- [upstream/](upstream/README.md) 收录 815 个通用上游实现。[仅 AMD64](upstream/amd64/) 与 [AMD64、ARM64 配对](upstream/amd64_arm64/) 共用一套 [CSV 索引](upstream/index.csv)和 [JSON 索引](upstream/index.json)。按实现 ID 可从优化版追溯到原始汇编和测试。
- [crypto/](crypto/README.md) 单独收录 374 个密码学相关实现及其移植版、优化版、测试和历史测速数据。该目录有自己的[索引](crypto/index.csv)，不计入上表。
- [reports/](reports/README.md) 保存筛选与验证记录。另见 [ARM64 移植版的上游接入测试](arm64/integration.md)和 [920B 指令测量](amd64_arm64_opt/hardware.md)。

原始 `amd64/`、`amd64_arm64/`、索引和筛选文档已移至 `upstream/`。两套主目录的路径保持不变。仓库中有仅大小写不同的函数名，请使用区分大小写的文件系统。
