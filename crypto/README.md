# 密码学相关 Go Plan 9 汇编

[项目首页](../README.md) · [实现索引](index.csv) · [JSON 索引](index.json) · [独立汇编正文](assemblies.csv) · [直接关联测试](direct-tests.csv)

本目录按原始相对布局保存 **374 个上游实现、265 个原函数名**。代码、测试和测速数据来自分组前的 `46d9dc41`。包含密码算法、专用辅助函数、带密钥哈希及使用 AES 轮指令的表哈希。按实现 ID 查询[分类清单](../reports/crypto-removal-20261226/removed.csv)时，原目录和移植或优化目录均从这里起算。

| 上游实现 | 对应的 ARM64 版本 | 索引与历史数据 |
|---|---|---|
| [amd64/](amd64/) · 237 个实现 | [arm64/](arm64/) · 229 个实现对应 214 个移植目录，另有 8 个未移植 | [移植索引](arm64/index.csv) · [469 组输入](arm64/results.csv) · [未移植清单](arm64/not-ported.csv) |
| [amd64_arm64/](amd64_arm64/) · 137 个实现 | [amd64_arm64_opt/](amd64_arm64_opt/) · 96 个目录采用新版本，41 个保留官方实现 | [复核索引](amd64_arm64_opt/index.csv) · [317 组输入](amd64_arm64_opt/results.csv) · [上游复核记录](amd64_arm64_opt/upstream-defects.md) |

上游共 484 份独立汇编正文，其中 AMD64 364 份、ARM64 120 份。配对按一个实现计数。15 套共用正文的附加测试保存在 `index.json` 的 `test_contexts` 中。补充基线包里的 [HighwayHash 子包](baselines/A5-highwayhash/)已单独解包，保留原许可和模块文件。

## 目录与引用

- 本目录中的上游索引、移植索引和复核索引均以 `crypto/` 为基准。各 `results.csv` 的“目录”列相对于该表所在目录。混合来源的 `add`、`Hash64` 和 `xgetbv` 按版本拆分，通用版本在 [upstream/](../upstream/)。
- ARM64 两个模块保留原来的模块路径及各自的 `internal/` 测试依赖。请在各模块内独立使用 Go 工具，避免将同名模块加入同一个 `go.work`。仓库顶层的两套工具默认只读取通用语料。
- 第三方代码来源见[移植版许可说明](arm64/THIRD_PARTY.md)和[优化版许可说明](amd64_arm64_opt/THIRD_PARTY.md)。第一轮 `archive/` 和外部项目快照未随仓库提供，原始来源路径用于追溯。
