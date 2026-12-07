# PkuHoleStudio 交互式架构与流程图

本目录收录 7 张基于仓库真实源码证据（基线提交 `6ef79f8`）通过 **Archify** 生成的独立交互式 HTML 图表，支持明暗主题切换、无损缩放、节点定位、源码行级引用跳转以及 PNG / SVG / WebM 导出。

- **在线直接浏览（推荐）**：访问 GitHub Pages 画廊 [https://susurrium.github.io/PkuHoleStudio/](https://susurrium.github.io/PkuHoleStudio/)（推送到 `main` 后由 `.github/workflows/pages.yml` 自动部署）。
- **本地离线浏览**：克隆仓库后直接用任意现代浏览器打开下方对应的 `.html` 文件即可（单文件自包含，无外链依赖）。

## 图表索引

| 图表 | 模式 | 本地文件 | 在线预览 | 对应文档 |
| --- | --- | --- | --- | --- |
| 系统全景架构 | Architecture | [system-architecture.html](system-architecture.html) | [在线打开](https://susurrium.github.io/PkuHoleStudio/system-architecture.html) | [系统架构总览](../architecture/overview.md) |
| 双阶段登录与串行请求控制 | Sequence | [auth-and-traffic-control.html](auth-and-traffic-control.html) | [在线打开](https://susurrium.github.io/PkuHoleStudio/auth-and-traffic-control.html) | [认证流程与串行请求控制](../architecture/auth-and-request-control.md) |
| 持久化任务队列与恢复生命周期 | Lifecycle | [job-and-sse-lifecycle.html](job-and-sse-lifecycle.html) | [在线打开](https://susurrium.github.io/PkuHoleStudio/job-and-sse-lifecycle.html) | [持久化任务队列与关注洞调度](../architecture/jobs-and-post-updates.md) |
| AI 证据化研究与核查工作流 | Workflow | [ai-research-workflow.html](ai-research-workflow.html) | [在线打开](https://susurrium.github.io/PkuHoleStudio/ai-research-workflow.html) | [AI 研究与归档信任设计](../architecture/ai-and-archive-design.md) |
| Observer 热榜降级与删除事件数据流 | Dataflow | [observer-hot-and-sync-dataflow.html](observer-hot-and-sync-dataflow.html) | [在线打开](https://susurrium.github.io/PkuHoleStudio/observer-hot-and-sync-dataflow.html) | [自托管 Observer 接入指南](../guide/self-hosted-observer.md) |
| Archive v2.1 与 Toolkit 设备信任桥接 | Sequence | [archive-and-toolkit-bridge.html](archive-and-toolkit-bridge.html) | [在线打开](https://susurrium.github.io/PkuHoleStudio/archive-and-toolkit-bridge.html) | [AI 研究与归档信任设计](../architecture/ai-and-archive-design.md) |
| 本地 SQLite 核心表 ER 图 | ERD | [sqlite-schema-erd.html](sqlite-schema-erd.html) | [在线打开](https://susurrium.github.io/PkuHoleStudio/sqlite-schema-erd.html) | [存储架构与 FTS5 全文检索](../architecture/storage-and-search.md) |

## 源码维护说明

- 所有图表的结构化声明源文件保存在 `docs/diagrams/src/*.json`。
- `.gitignore` 已显式放行 `docs/diagrams/*.html` 与 `docs/diagrams/src/*.json`；请勿提交临时的 `.archify/`、`.finalize.json` 或 `.delivery.json` 辅助回执文件。
- 修改图表源码后，在仓库根目录使用 Archify `finalize` 重新渲染并校验对应 HTML。
