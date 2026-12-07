# 系统架构总览

> 交互式全景图：[系统全景架构图](../diagrams/system-architecture.html)（[GitHub Pages 在线浏览](https://susurrium.github.io/PkuHoleStudio/system-architecture.html)）

PkuHoleStudio 采用**单二进制、本地优先（local-first）**的分层架构：通过 `internal/app.Open()` 组合全部基础设施与 15 个领域服务，供 Web SPA、Bubble Tea TUI、兼容 CLI 采集器与 API-only 模式共用。

## 1. 四类运行入口与所有权边界

| 入口 | 代码位置 | 职责与边界 |
| --- | --- | --- |
| `web`（无参数默认） | `cmd/web.go`、`server/spa.go` | 仅绑定回环地址（`127.0.0.1` / `localhost`），挂载嵌入式 React SPA 与 `/api/v1`，独占持久化任务队列与关注洞后台调度器 |
| `tui` | `cmd/root.go`、`internal/tui/` | Bubble Tea v2 键盘终端界面，共享同一 `--data-dir` 与 SQLite 数据库，但以 `DisableJobs: true` 打开，**不争抢后台持久任务**，也不启动关注洞定时调度 |
| `server` | `cmd/server.go`、`server/router.go` | API-only 模式（不含 SPA），默认监听 `127.0.0.1:8081`；非回环监听必须显式 `--allow-remote` 且配置 ≥24 字符的 Bearer Token |
| `crawler` / `rebuild-search-index` | `cmd/crawler.go`、`cmd/search.go` | 兼容 PKUHoleTUI 的分页采集、旧版图片/缩略图缓存及离线 FTS5 索引重建工具 |

## 2. 应用组合根 `internal/app`

`internal/app/app.go` 中的 `App` 结构体负责统一装配并在关闭时按所有权逆序清理资源（配置、数据库、树洞客户端、任务管理器、AI 运行态）：

- **内容与检索**：`PostService`、`SearchService`、`LocalLibraryService`、`MediaService`
- **在线交互与同步**：`AuthService`、`SyncService`、`PostUpdateService`、`NotificationService`、`LogService`
- **热点与外部集成**：`ObserverService`、`DashboardService`（优先读 Observer，自动降级至缓存或在线最近 100 贴近似热榜）
- **归档、AI 与任务**：`archive.Importer`、`ai.Service`、`jobs.Manager`（注册 15 类持久化任务处理器）、`SettingsService`（持有 Observer 与 AI 的运行时热重载钩子）

## 3. 核心设计不变量

1. **在线与本地严格分离**：`source=live` 仅做实时浏览与交互，绝不悄悄落盘；只有显式保存、同步任务、导入确认或 Observer 按需保存才会写入本地 SQLite。
2. **所有树洞请求统一节流**：上游请求统一经过 `internal/client/request_control.go` 的 `controlledTransport`，保证全局串行、响应体读毕才释放槽位、≥1 秒启动间隔与指数退避。
3. **本机信任与显式确认**：Web 仅听回环且默认只放行回环 CORS；密码与验证码接口拒绝非本机来源；Toolkit Bridge 无论是一次性配对还是 P-256 设备信任，归档入库前均须通过受控暂存预检与用户显式确认。
4. **外部服务全部可选**：Observer（仅 HTTPS、禁止跨源重定向）、AI（默认关闭、多 Provider 运行时原子切换）、Toolkit（独立发送端）彼此解耦，缺失任意一项都不影响核心浏览与本地资料库。

## 4. 专题架构索引

- [认证流程与串行请求控制](auth-and-request-control.md)
- [持久化任务队列与关注洞调度](jobs-and-post-updates.md)
- [存储架构与 FTS5 全文检索](storage-and-search.md)
- [AI 研究与归档信任设计](ai-and-archive-design.md)
- [三套 Web UI 预设架构](web-ui-presets.md)
