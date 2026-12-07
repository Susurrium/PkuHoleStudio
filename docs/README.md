# PkuHoleStudio 文档中心

本目录收录 PkuHoleStudio 的全部活跃中文文档、交互式架构图与历史归档。所有活跃文档均与当前主线代码保持同步；历史记录与发版说明分别保存在 `archive/` 与 `releases/`。

## 按角色阅读

### 普通用户

- [快速上手与日常使用](guide/getting-started.md) — Windows / macOS / Linux 安装、首次登录、双工作区切换、数据目录迁移与常见问题
- [树洞内容更新与持续跟进](guide/post-updates.md) — 已保存洞自动刷新、手动完整更新，以及每账号最多 20 个关注洞的有界定时更新
- [归档导入、导出与 Toolkit 迁移](guide/archive-and-migration.md) — 旧版 JSON / Archive v2.1 导入预检、迁移包与 Markdown 导出、可选 Toolkit 设备信任桥接

### 进阶功能配置

- [AI 证据化研究指南](guide/ai-research.md) — 多 OpenAI-compatible Provider 配置、`selected` / `local` / `course` 三种模式与隐私边界
- [自托管 Observer 接入指南](guide/self-hosted-observer.md) — 连接自托管 HTTPS Observer、24 小时热榜降级规则、最近删除直读与导出前同步

### 架构与开发者

- [项目开发约定（AGENTS.md）](../AGENTS.md) — 目录速览、CGO/FTS5 构建、安全与流量不变量、测试命令与发布流程
- [交互式架构与流程图](diagrams/README.md)（[GitHub Pages 在线浏览](https://susurrium.github.io/PkuHoleStudio/)）— 7 张基于源码生成的 Archify 交互式图表
- **系统架构（`architecture/`）**
  - [系统架构总览](architecture/overview.md) — 四入口共享 `internal/app` 组合根、15 个领域服务与安全边界
  - [认证流程与串行请求控制](architecture/auth-and-request-control.md) — IAAA/Treehole 双阶段登录、`controlledTransport` 与账号切换隔离
  - [持久化任务队列与关注洞调度](architecture/jobs-and-post-updates.md) — 15 类任务状态机、重启恢复、SSE 补发与持续更新调度器
  - [存储架构与 FTS5 全文检索](architecture/storage-and-search.md) — SQLite WAL、14 次增量迁移、FTS5 trigram 索引、媒体去重与引用图谱
  - [AI 研究与归档信任设计](architecture/ai-and-archive-design.md) — 证据核查管线、Archive Contract v2.1.0 扩展与 Toolkit P-256 信任协议
  - [三套 Web UI 预设架构](architecture/web-ui-presets.md) — `studio` / `classic` / `github` 共享边界、懒加载与 Windows 视觉回归
- **技术参考（`reference/`）**
  - [CLI 命令与配置参考](reference/cli-and-config.md) — 全部子命令参数、目录布局、`config.json` 与环境变量
  - [Studio HTTP API v1 参考](reference/api-v1.md) — `/api/v1` 路由总表、错误体、SSE 与旧版兼容路由
  - [上游树洞接口字段笔记](reference/upstream-treehole-api.md) — 脱敏虚构示例记录的上游 v3 / 校园接口形态
  - [经典树洞 UI 规格](reference/ui-specs/classic-treehole-ui-spec.md) · [GitHub 风格 UI 规格](reference/ui-specs/github-ui-spec.md) — 两套官方内置预设的详细设计基线

### 历史与发版记录

- [历史文档归档](archive/README.md) — 早期验收清单与上游基线记录（只读留存）
- `releases/` — 各版本 Release 正文（由 `.github/workflows/release.yml` 直接引用，最新为 [v0.1.1](releases/v0.1.1.md)）
- [来源与授权声明（NOTICE.md）](../NOTICE.md) — 源自 PKUHoleTUI 的历史重写记录与授权边界
