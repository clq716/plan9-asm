# 密码学相关 Go Plan 9 汇编

[项目首页](../README.md) · [AI 阅读指南](../AGENTS.md) · [源码](corpus/) · [JSON](index.json) · [CSV](index.csv) · [统计](statistics.json) · [逐项测速](results.csv)

本区有 374 个实现，按 253 个小写逻辑名、255 个来源版本归组。265 个原函数名保留大小写。与通用区同样，每个版本的 `meta.json` 关联上游、测试和 ARM64 代码。使用 `python3 tools/corpus.py v_2465cb864eeae0ad` 可从仓库根目录查询。

| 收录时的切片 | 实现 | ARM64 处理结果 | 测速输入 |
|---|---:|---|---:|
| 未配对 ARM64 | 237 | 移植 229 个实现，对应 214 个目录，另有 8 个未移植 | 469 |
| 配对 ARM64 | 137 | 96 个替换，41 个保留官方 | 317 |

[独立正文](assemblies.csv)有 AMD64 364 份、ARM64 120 份。`test_contexts` 另存 15 套附加用例。374 个实现都有功能测试和基准，165 个与原项目用例直接关联。[直接关联测试表](direct-tests.csv)仅列早期提取的 103 条。部分上游文件标记 `blsadx`，默认用例通过 `load_amd64.s` 或 `isolated/` 接入。详见[用例说明](../docs/upstream.md)。

本区所有索引路径从 `crypto/` 起算。这里有独立的 `go.mod`、`internal/` 和 `licenses/`，开发工具共用仓库的 `tools/`，命令前加 `--crypto` 选择本区。原始归档及外部快照路径仅供追溯。[分类清单](../reports/crypto-removal-20261226/removed.csv)保留分区前路径，可按实现 ID 查询现址。

[移植版许可](docs/port-licenses.md) · [复核版许可](docs/opt-licenses.md) · [上游复核记录](docs/opt-defects.md) · [独立的 HighwayHash 基线包](baselines/A5-highwayhash/)
