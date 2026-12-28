# Go Plan 9 汇编在鲲鹏 920B 上的移植与优化

[AI 阅读指南](AGENTS.md) · [通用语料](corpus/) · [密码学语料](crypto/README.md) · [索引字段与上游测试](docs/upstream.md) · [验证证据](reports/README.md)

按函数找源码时，先查实现 ID。上游源码、测试和鲲鹏版本放在同一个版本目录中。是否有官方 ARM64 汇编、最终选用哪个版本、测速与谁比较，分别记录在索引里。

## 查一个函数

在仓库根目录使用 Python 3。第一条命令返回两个版本，第二条限定上游项目，第三条按唯一 ID 查询。

```bash
python3 tools/corpus.py checksumAVX2
python3 tools/corpus.py checksumAVX2 --project slackhq/nebula
python3 tools/corpus.py v_bee6d00320ba5660
```

以 [Nebula 的 checksumAVX2](corpus/checksumavx2/nebula_checksum/) 为例，先看 [meta.json](corpus/checksumavx2/nebula_checksum/meta.json)，再看 [上游源码与测试](corpus/checksumavx2/nebula_checksum/upstream/)和 [ARM64 实现](corpus/checksumavx2/nebula_checksum/arm64/)。Nebula 在 ARM64 上调用官方 `checksumNEON`。[Clash-Legacy 的同名入口](corpus/checksum/clash_legacy_tschecksum/)在对应快照里走 Go 回退，它借用 Nebula 的汇编做对照。

## 当前语料

| 分区 | 实现 | 移植 | 优化替换 | 保留官方 | 未移植 | 索引与测速 |
|---|---:|---:|---:|---:|---:|---|
| 通用 | 815 | 424 | 186 | 161 | 44 | [JSON](index.json) · [CSV](index.csv) · [3,174 组输入](results.csv) |
| 密码学 | 374 | 229 | 96 | 41 | 8 | [JSON](crypto/index.json) · [CSV](crypto/index.csv) · [786 组输入](crypto/results.csv) |
| 合计 | 1,189 | 653 | 282 | 202 | 52 | [通用正文](assemblies.csv)和[密码学正文](crypto/assemblies.csv)共 1,582 份 |

一条实现 ID 可以包含两种架构。多个 ID 可以共享正文、测试或同一个 ARM64 版本。两区分别使用一个 Go 模块和一套同格式索引，目录按 `corpus/<小写逻辑名>/<来源版本>/` 组织。原始 Go 名和汇编符号保留大小写。例如 [Read](corpus/read/go_fuse_barrier/) 是屏障，[read](corpus/read/runtime_shared/) 是系统调用。共享正文的多个来源保留在同一个版本目录内。

官方 ARM64 汇编按项目快照和包判断。562 个实现的全部来源已确认有，41 个仅部分来源有，586 个在选定包中没有完整对应入口。查询具体项目时用 `--project` 限定来源。CSV 的“官方 ARM64 源码链接”可定位到原项目的固定提交。详见[判定依据](docs/upstream.md#官方实现处理结果与对照)。

## 通用语料的 920B 实测

| 处理方式 | 测速范围 | 加速倍数中位数 |
|---|---|---:|
| [从 AMD64 移植](docs/port.md) | 359 个目录中，344 个有纯 Go 对照 | 2.85× |
| [复核已有 ARM64 汇编](docs/opt.md) | 315 个目录中，154 个换用新实现，与官方汇编比较 | 1.48× |

按同一输入的对照耗时除以新实现耗时，先在目录内取中位数，再跨目录取中位数。以上是原始实测结果。短输入可能变慢，例如 Nebula 的校验和在 40 字节时为 0.88×，在 1,500 字节时为 2.90×。接入前请核对具体输入、CPU 特性和声明中的参数约束。

## 校验与复查

```bash
python3 tools/corpus.py --check
```

该命令只核对本地索引、路径和校验值。需要进一步查证时，见[上游接入](docs/integration.md)、[硬件测量](docs/hardware.md)、[移植版许可](docs/port-licenses.md)和[复核版许可](docs/opt-licenses.md)。历史报告沿用当时的目录名，按实现 ID 回查现在的位置。
