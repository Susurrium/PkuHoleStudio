# PkuHoleStudio

PkuHoleStudio 是一款本地优先的北大树洞桌面客户端与个人资料研究工作台。它一方面覆盖树洞的大部分日常浏览、发布与互动操作，另一方面提供 24 小时热榜、自托管 Observer 最近删除追踪、离线 SQLite/FTS5 资料库、研究项目、Archive v2.1 归档迁移与可选 AI 证据研究能力。

当前正式发布版：**`v0.1.1`** · [最新版本下载](https://github.com/Susurrium/PkuHoleStudio/releases/latest) · [变更记录](CHANGELOG.md) · [在线交互式架构图](https://susurrium.github.io/PkuHoleStudio/) · [完整文档索引](docs/README.md)

> PkuHoleStudio 的 TUI、采集器与部分旧版兼容接口沿用并改造自 [PKUHoleTUI](https://github.com/dfshfghj/PKUHoleTUI)。来源与授权边界见 [NOTICE.md](NOTICE.md)。

## 核心特性

PkuHoleStudio 由**在线树洞**和**本地资料库**两个独立工作区组成：在线浏览不会自动写库，只有明确点击保存或创建任务的内容才会落盘，标签、笔记与研究项目默认只留在你的电脑上。

- **日常树洞操作**：浏览最新时间线与关注列表、按 PID/关键词搜索、查看完整评论与图片、发洞/回复/引用/点赞/关注、查看互动与系统通知，以及课表与成绩查询（仅实时展示，不落盘）。
- **24 小时热榜与最近删除**：接入可选的自托管 Observer 后展示 24 小时热度 Top 10（超时自动降级至缓存或在线最近 100 贴近似热榜）并直读已确认删除/恢复记录，按需再保存到本地。
- **离线资料库与有界持续更新**：支持单洞、关注列表与时间线保存；打开已保存洞时自动后台增量刷新，并可配置每账号最多 20 个关注洞的有界定时更新。
- **研究整理与归档迁移**：支持本地标签、帖子/评论笔记、研究项目与引用关系图；支持旧版 JSON、Archive Contract v2.1.0 迁移包、Markdown 导出及可选 Toolkit 设备信任桥接。
- **证据化 AI 研究（默认关闭）**：支持多 OpenAI-compatible Provider 与 `selected` / `local` / `course` 三种模式，回答保留 `[#PID/CID]` 句子级引用与证据核查结果。
- **多界面与多入口**：内置 `studio`、`classic`（经典树洞）、`github` 三套 Web 布局预设，同时提供 Bubble Tea 终端 TUI、兼容 CLI 采集器与 API-only 模式。

## 架构速览

```mermaid
flowchart LR
    subgraph Entry["本地入口（共享 internal/app）"]
        Web["Web SPA\nstudio / classic / github"]
        TUI["终端 TUI\nBubble Tea v2"]
        CLI["CLI 采集 / 维护\ncrawler / server"]
    end

    subgraph Core["本地核心（Go + Gin）"]
        Services["15 个领域服务\nPost / Sync / Updates / AI / Observer"]
        Jobs["持久化任务与 SSE\n15 类任务 + 检查点"]
        Ctrl["串行请求控制\n1s 间隔 · 退避 · 账号隔离"]
    end

    subgraph Local["本机数据目录"]
        DB[("SQLite WAL + FTS5\n14 次迁移")]
        Files[("data/\n配置 · 会话 · 媒体 · 产物")]
    end

    subgraph External["外部与可选服务"]
        PKU["IAAA & 北大树洞 v3"]
        Obs["自托管 Observer\nHTTPS 可选"]
        AI["OpenAI-compatible AI\n默认关闭"]
        TK["Toolkit Bridge\nP-256 信任可选"]
    end

    Web & TUI & CLI --> Services
    Services <--> Jobs
    Services <--> DB & Files
    Services --> Ctrl --> PKU
    Services -. "HTTPS + Token" .-> Obs
    Services -. "按需开启" .-> AI
    TK -. "签名票据 + 预检确认" .-> Services
```

交互式可缩放版本与 6 张专题图见 [架构与流程图索引](docs/diagrams/README.md)（或直接访问 [GitHub Pages 在线画廊](https://susurrium.github.io/PkuHoleStudio/)）。

## 快速开始

PkuHoleStudio 提供免安装单文件发行包，普通使用无需安装 Go、Node.js 或数据库。

- **Windows（推荐）**：从 [Releases](https://github.com/Susurrium/PkuHoleStudio/releases/latest) 下载 `treehole-windows-amd64.zip`，完整解压到固定可写目录（如 `D:\PkuHoleStudio`），双击 `启动 PkuHoleStudio.cmd`，浏览器将自动打开 `http://127.0.0.1:8080`。使用期间保持启动窗口开启。
- **macOS（Apple Silicon）**：解压 `treehole-darwin-arm64.tar.gz` 后执行 `chmod +x treehole-darwin-arm64 && ./treehole-darwin-arm64 web`。
- **Linux（glibc x86-64）**：解压 `treehole-linux-amd64.tar.gz` 后执行 `chmod +x treehole-linux-amd64 && ./treehole-linux-amd64 web`。

需要终端界面时运行 `treehole tui`；指定固定数据目录时请始终使用同一组 `--data-dir` 与 `--db-path`。完整安装、首次登录与升级步骤见 [快速上手与日常使用](docs/guide/getting-started.md)。

## 文档导航

| 主题 | 文档 | 说明 |
| --- | --- | --- |
| 文档总索引 | [docs/README.md](docs/README.md) | 按普通用户 / 进阶功能 / 开发者整理的完整目录 |
| 使用指南 | [快速上手](docs/guide/getting-started.md) · [内容更新](docs/guide/post-updates.md) · [归档与迁移](docs/guide/archive-and-migration.md) · [AI 研究](docs/guide/ai-research.md) · [自托管 Observer](docs/guide/self-hosted-observer.md) | 从安装登录到持续更新、迁移、AI 与 Observer 接入 |
| 系统架构 | [总览](docs/architecture/overview.md) · [认证与流控](docs/architecture/auth-and-request-control.md) · [任务与更新](docs/architecture/jobs-and-post-updates.md) · [存储与检索](docs/architecture/storage-and-search.md) · [AI 与归档](docs/architecture/ai-and-archive-design.md) · [三套 Web 预设](docs/architecture/web-ui-presets.md) | 内部模块职责、协议边界、不变量与设计权衡 |
| 交互式图表 | [docs/diagrams/README.md](docs/diagrams/README.md) · [在线画廊](https://susurrium.github.io/PkuHoleStudio/) | 7 张基于源码证据生成的 Archify 交互式图表 |
| 技术参考 | [CLI 与配置](docs/reference/cli-and-config.md) · [Studio API v1](docs/reference/api-v1.md) · [上游接口笔记](docs/reference/upstream-treehole-api.md) · [UI 规格](docs/reference/ui-specs/classic-treehole-ui-spec.md) | 命令参数、配置文件、HTTP 接口与界面基线 |
| 开发与发布 | [AGENTS.md](AGENTS.md) · [变更记录](CHANGELOG.md) · [发布说明](docs/releases/v0.1.1.md) | 源码构建、测试验证、文档归属与发版流程 |
