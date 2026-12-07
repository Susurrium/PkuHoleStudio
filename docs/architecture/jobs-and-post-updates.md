# 持久化任务队列与关注洞调度

> 交互式状态图：[持久化任务与持续更新生命周期图](../diagrams/job-and-sse-lifecycle.html)（[GitHub Pages 在线浏览](https://susurrium.github.io/PkuHoleStudio/job-and-sse-lifecycle.html)）

PkuHoleStudio 将耗时操作与定时跟进拆分为两套职责清晰的后台机制：**`internal/jobs.Manager`（15 类显式持久化任务）** 与 **`internal/service.PostUpdateService`（有界关注洞持续更新调度器）**。

## 1. 持久化任务队列（`internal/jobs` + `internal/app/job_handlers.go`）

### 任务类型（15 类）

- **在线采集与同步**：`sync_followed`、`sync_pids`、`sync_latest`、`sync_pages`、`save_raw_json`
- **补全与维护**：`repair_comments`、`repair_media`、`rebuild_search_index`、`rebuild_references`、`cleanup_staging`
- **归档导入与导出**：`import_archive`、`export_archive`
- **旧版兼容 / 已退役**：`fetch_images`、`repair_thumbnails`、`monitor_latest`（已退役，仅允许取消，长期观测交由 Observer）

### 状态机与重启恢复

`jobs.CanTransition` 严格约束状态流转：

- 正常路径：`queued → running → completed`（或存在单项失败时进入 `partial`）。
- 暂停与恢复：`queued` / `running` 可转为 `paused`；`paused` 恢复时回到 `queued` 重新排队。
- 重试机制：`partial` / `failed` / `cancelled` 支持 `Retry`，重置失败项（`ResetFailedItems`）后重新入队。
- **进程重启保护**：`jobs.NewManager()` 启动时立即调用 `store.RecoverRunningToPaused()`，把异常中断的 `running` 任务标记为 `paused` 并写入 `reason: "process_restarted"` 事件，防止启动瞬间无控制重放。
- **特例约束**：`import_archive`（涉及暂存文件与事务原子性）和已退役 `monitor_latest` 仅允许 `cancel`。

### 数据库检查点与 SSE 断线补发

- 任务主记录（`jobs`）、逐项进度（`job_items`）与递增序号事件（`job_events`）全部写入 SQLite。
- `GET /api/v1/jobs/:id/events` 支持标准 `Last-Event-ID` 请求头：连接建立时先从 `job_events` 查询 `sequence > Last-Event-ID` 的缺失事件补发，再无缝切换到内存实时订阅通道，避免刷新页面或网络抖动丢失状态。
- 仅 `web` / `server` 进程启用 `jobs.Manager`；`tui` 以 `DisableJobs: true` 运行，杜绝双进程抢任务。

## 2. 已保存洞刷新与有界持续更新（`internal/service/post_updates.go`）

`PostUpdateService` 服务于两个场景：用户打开已保存洞详情时的**即时刷新**，以及后台**关注洞持续更新**。

### 单洞刷新与并发去重

- 进程内维护 `flights map[int32]*updateFlight`：同一 PID 并发触发增量刷新时直接复用在途 `flight`；若用户发起**完整更新（`full: true`）**，会先等待同 PID 正在进行的增量读取完成再创建完整更新任务。
- 增量刷新按页拉取新增评论，整批成功后再事务提交本地库，并递增进程内原子 `revision`（前端轮询修订号触发 React Query 失效刷新）。

### 后台持续更新调度器

1. **严格配额**：每账号最多 `MaxWatchedPosts = 20` 个已保存且仍在线关注的 PID；周期仅允许 `30` / `60` / `120` 分钟；每轮共享 `UpdateRoundBudget = 100` 次请求预算。
2. **CAS 原子领取与防覆盖**：调度状态按账号哈希存于 `post_update_schedules` 表（迁移 14）。每轮启动与进度落盘均调用 `ComparePostUpdateSchedule(account, expectedStored, newState)`，若期间用户修改了设置，CAS 失败并立即以 `errUpdateScheduleChanged` 终止旧轮次，确保旧进度绝不覆盖新配置。
3. **断点续传与前台让路**：预算耗尽时在对应 `WatchedPost` 记录当前 `page` / `boundary` / `head` / `phase`，下轮接续；前台手动刷新通过 `foreground` 计数器优先执行。
4. **账号与关注校验**：每轮开始前与发包前均核对 `client.AccountID()`；确认取消关注后移出监控集合（保留本地已存内容），检查接口报错则保留目标与错误信息，不做误判。
