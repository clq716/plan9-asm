# AI 读取语料

## 先定位，再读源码

从仓库根目录运行。查询只读本地索引，每行输出一个 JSON 对象。

```bash
python3 tools/corpus.py checksumAVX2
python3 tools/corpus.py checksumAVX2 --project ProjectClash/Clash-Legacy
python3 tools/corpus.py v_f043370235664ee1
```

1. 查询支持原函数名、逻辑名、小写组名、ARM64 名、实现 ID 和已收录的合并 ID。用 `projects`、`package`、`signature` 区分同名函数。以 `variant` 为唯一键，保留符号大小写。旧 ID 有附加测试时，读 `test_contexts` 中对应的包、标签和路径。
2. 每个 `corpus/<小写逻辑名>/<来源版本>/` 含 `meta.json`、`upstream/` 和可选的 `arm64/`。定位正文看查询结果中的 `amd64.file` 或 `arm64.file`，入口看 `entry`，声明看 `interface`。共用正文的来源必须保留目录关系。
3. 判断官方实现先读 `origins_by_package`，按项目、提交和包目录核对。`has_upstream_arm64` 为 true 表示选定范围至少有一个来源确认对应汇编，false 表示全部确认没有，null 表示未确认。用 `upstream_arm64_urls` 找固定提交的源码，`upstream_arm64_path` 仅表示仓库内已有切片的位置。用 `source_refs` 和 `review_note` 查分派依据。`category` 只描述最初收录的切片。`comparison_arm64` 可能来自其他项目。例如两个 `checksumAVX2` 共用 Nebula 的测速对照，但 Clash-Legacy 的包在 ARM64 上走 Go 回退。
4. 最终采用的代码看 `target.path`。`target.metadata` 指向 `port.json` 或 `opt.json`，含 CPU、实现方式及注意事项。未移植时查 `target.reason`。`arm64/upstream/` 是派生测试的对照副本。
5. 按 `target.results` 打开测速表，精确匹配“目录”与 `target.directory`，再选“输入”。报告基线、输入、硬件和测量批次。多个 ID 可能共享计时，按目录去重。

## 批量使用

| 内容 | 通用 | 密码学 |
|---|---|---|
| 全部实现 | [JSON](index.json) · [CSV](index.csv) | [JSON](crypto/index.json) · [CSV](crypto/index.csv) |
| 独立正文与 SHA-256 | [assemblies.csv](assemblies.csv) | [assemblies.csv](crypto/assemblies.csv) |
| 逐输入耗时 | [results.csv](results.csv) | [results.csv](crypto/results.csv) |
| 统计 | [statistics.json](statistics.json) | [statistics.json](crypto/statistics.json) |

- 原始 JSON 取 `variants[]`，用 `variant` 关联 CSV 的“实现 ID”。`merged_ids` 和 `test_contexts` 不计为新实现。CSV 用 `utf-8-sig` 和 CSV 解析器读取。
- 索引和 `meta.json` 中的语料路径相对各分区根目录，即仓库根或 `crypto/`。`files[架构]` 中的文件名相对 `path`。查询工具返回的本地文件路径从仓库根起算，`target.directory` 始终是表内连接键。`origins_by_package` 中的文件名相对原项目。
- 处理结果看 `status`。`ported` 为移植，`optimized` 为优化替换，`retained` 为保留官方，`unported` 为未移植。`snapshot` 和 `plan` 记录早期整理状态。历史数据见[证据总览](reports/README.md)。

## 维护与验证

- 现有汇编已经验证。目录、文档或索引调整默认用 `python3 tools/corpus.py --check` 做静态核对。除非用户要求，不要重复编译、运行汇编测试或测速。
- [上游用例说明](docs/upstream.md)解释 `entry_path` 与 `test_path`、`run_test.go`、构建标签及基准豁免。移植与复核工具分别为 [port.py](tools/port.py) 和 [opt.py](tools/opt.py)，默认通用区，使用 `--crypto` 切换分区。`show --brief` 只读索引和文件。涉及远端的命令仅在明确授权时使用。
