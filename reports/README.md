# 筛选与验证记录

[项目首页](../README.md) · [移植版测速](../arm64/results.csv) · [优化版测速](../amd64_arm64_opt/results.csv)

历史报告保留生成时的统计范围。原始 1,189 个实现目前分为 [815 个通用实现](../upstream/index.csv)和 [374 个密码学相关实现](../crypto/index.csv)。查阅旧报告中的路径时，可用实现 ID 在这两份索引中定位。

| 要查的内容 | 记录 |
|---|---|
| 移植范围、验证标准和硬件特性 | [ARM64 移植方案](arm64-port-plan-20261225/README.md) · [920B 测量](../amd64_arm64_opt/hardware.md) |
| 功能测试与基准覆盖 | [双架构验证](validation-set-final-20261223/README.md) · [上游接入测试](../arm64/integration.md) |
| 汇编正文筛选和复用 | [Linux 筛选](linux-only-20261222/README.md) · [去重](dedup-20261222/README.md) · [跨项目合并](cross-project-20261222/README.md) |
| 密码学语料的分组依据 | [分类及先前验证](crypto-removal-20261226/README.md) · [当前独立目录](../crypto/README.md) |
| 性能验证项目 | [项目选型](../upstream/Go源码迁移Skill-Plan9性能验证项目选型.md) · [小型替换项目](plan9-selection-20261223/小型替换项目.md) |
