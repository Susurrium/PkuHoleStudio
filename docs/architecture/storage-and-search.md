# 存储架构与 FTS5 全文检索

> 交互式数据库图：[本地 SQLite 核心表 ER 图](../diagrams/sqlite-schema-erd.html)（[GitHub Pages 在线浏览](https://susurrium.github.io/PkuHoleStudio/sqlite-schema-erd.html)）

PkuHoleStudio 默认采用本地 SQLite（`mattn/go-sqlite3`，CGO + `-tags sqlite_fts5`），同时在 `internal/db/db.go` 保留 PostgreSQL 基础兼容。

## 1. SQLite 连接与 WAL 策略

打开 SQLite 时（`internal/db/db.go`）：

- 连接池设为 `SetMaxOpenConns(1)` / `SetMaxIdleConns(1)`，从源头避免 SQLite 进程内写锁竞争；
- 开启 `WAL` 模式、忙等待（`busy_timeout`）与外键约束；
- 数据写入统一过滤 NUL 字节，并在列表查询中通过 `visibleLibraryPostSQL` 将仅作为引用上下文保存的帖子（`post_sources.context_only = true`）从常规资料库与搜索视图中隔离。

## 2. 14 次增量迁移演进（`internal/db/migrations.go`）

`schema_migrations` 记录已应用的版本号，启动时按版本号升序事务执行；若检测到未建迁移表的旧版 PKUHoleTUI 库（同时具备 `posts` 与 `comments` 且核心列齐全），`establishLegacyBaseline()` 会无损收编为版本 1 而不改写原表。

| 版本 | 迁移内容 | 核心表 |
| --- | --- | --- |
| 1 | PKUHoleTUI 基线 | `posts`、`comments`、`exclusive_id_infos` |
| 2 | 本地资料库、任务、导入与 AI 基础表 | `sync_runs`、`sync_run_items`、`import_runs`、`post_sources`、`local_tags`、`post_tags`、`notes`、`references`、`media`、`search_history`、`ai_sessions`、`ai_messages`、`ai_sources`、`jobs`、`job_items`、`job_events` |
| 3 | SQLite FTS5 全文索引与触发器（Postgres 为空操作） | `posts_fts`、`comments_fts` 及 6 个同步触发器 |
| 4 | 媒体归档元数据与本地可用状态 | `media` 复合唯一索引 `idx_media_owner_remote(owner_type, owner_id, variant, remote_id)` 与远程媒体回填 |
| 5–11 | AI 研究范围、运行态、证据来源、Provider 快照、消息序号、检索轨迹与结论证据报告 | `ai_runs`、`ai_event_records`、`ai_queries` 及 `ai_sessions`/`ai_messages`/`ai_sources` 扩展列 |
| 12 | 本地研究项目 | `research_projects`、`project_posts` |
| 13 | Observer 增量同步游标、幂等收据与帖子可用性 | `observer_sync_states`、`observer_event_receipts`、`post_availability` |
| 14 | 关注洞有界持续更新计划 | `post_update_schedules`（按账号哈希主键存储 JSON 状态） |

> **开发规范**：已发布的迁移 1–14 只追加不回改；字段兼容通过新版本号的增量迁移完成。

## 3. FTS5 Trigram 全文检索与兼容回退（`internal/db/fts.go`）

- 当二进制带 `-tags sqlite_fts5` 编译时（通过 `SELECT sqlite_compileoption_used('ENABLE_FTS5')` 运行时探测），迁移 3 创建 `posts_fts` 与 `comments_fts` 两张虚拟表，使用 **`tokenize='trigram'`** 以无需外部中文分词器即可支持中英文子串检索，并配合 `AFTER INSERT / UPDATE / DELETE` 触发器保持索引实时同步。
- 精确 PID 查询（如 `8133824` 或 `#8133824`）走 `parsePostSearchQuery` 直接按主键命中；当构建未启用 FTS5 或查询词过短无法使用 trigram 时，自动回退到转义通配符后的 `LIKE` 兼容查询。
- 出现索引不一致时，可停止 Web 后运行 `treehole rebuild-search-index` 或在 Web 维护页触发 `rebuild_search_index` 持久任务全量重建。

## 4. 内容寻址媒体与引用图谱

- **媒体存储（`media` 表 + `<data-dir>/media/`）**：记录 `(owner_type, owner_id, variant, remote_id)` 唯一键、`content_hash`（SHA-256）、`status`（`available` / `missing` / `failed`）与 `last_error`。导入归档或采集图片失败时仍保留远程元数据与缺失状态，供 `repair_media` 任务按需补全。
- **引用关系（`references` 表）**：统一存储帖子/评论间的明确 PID 引用、上下文推断与回复引用，支持前向/反向查询与 1–2 层有界关系图（单次最多返回 100 个节点），可随时由 `rebuild_references` 任务重新解析重建。
