# Studio HTTP API v1 参考

PkuHoleStudio 的主 HTTP 接口挂载在 `/api/v1`（由 `server/router.go` 与 `server/api_v1.go` 注册），同时保留顶层旧版 PKUHoleTUI 兼容路由。

## 1. 响应包络、错误格式与鉴权

- **成功响应**：`{"data": ...}`
- **错误响应**：
  ```json
  {
    "error": {
      "code": "invalid_input",
      "message": "cursor must be between 0 and 100",
      "details": { "field": "cursor" }
    }
  }
  ```
- **监听与鉴权边界**：
  - `web` 模式仅监听回环地址；生产 SPA 同源访问，无需放开公网 CORS。
  - `server --allow-remote` 启用全局 `Authorization: Bearer <token>` 常量时间校验（≥24 字符）。
  - 密码登录、验证码提交及 Bridge 审批等高敏感接口额外校验请求来源必须为本机浏览器，拒绝跨站伪造。
  - Toolkit Bridge v2 协议请求携带自定义头 `X-PkuHole-Bridge-Protocol: 2`，并在路由处理器中强制校验 P-256 签名与一次性票据。

## 2. `/api/v1` 路由分组总表

### 健康检查、能力协商与系统运维

| 方法与路径 | 说明 |
| --- | --- |
| `GET /api/v1/health` | 服务健康检查 |
| `GET /api/v1/capabilities` | 暴露 FTS5、Archive Contract v2.1.0（扩展、ZIP 方式、体积上限）、`post_updates`、AI、Observer 等能力声明 |
| `GET /api/v1/logs` / `GET /api/v1/logs/events` / `POST /api/v1/logs/clear` | 读取/SSE 订阅/清空脱敏后的运行日志 |
| `GET /api/v1/diagnostics/bundle` | 导出不含数据库、正文、Cookie 与密钥的安全诊断包 |

### 帖子、评论、搜索、媒体与在线互动

| 方法与路径 | 说明 |
| --- | --- |
| `GET /api/v1/posts` | 列表查询（支持 `source=local\|live`、分页、标签、含图、关注筛选、排序） |
| `POST /api/v1/posts` | 在线发洞（仅本机可写会话） |
| `GET /api/v1/posts/hot?limit=10` | 24 小时热榜（`limit` 1–20；Observer 优先，带缓存与在线近似降级） |
| `GET /api/v1/posts/:pid` | 帖子详情（含来源、可用性、媒体与本地元数据） |
| `GET /api/v1/posts/:pid/comments` | 游标分页评论列表 |
| `GET /api/v1/posts/:pid/references` | 有界引用关系图（1–2 层，最多 100 节点） |
| `POST /api/v1/posts/:pid/comments` / `praise` / `follow` | 在线回复、点赞、关注切换 |
| `GET /api/v1/tags` | 上游树洞标签树 |
| `GET /api/v1/search` / `GET /api/v1/search/history` | 本地 FTS5 / 兼容全文搜索（支持裸数字与 `#PID` 精准匹配）及搜索历史 |
| `GET /api/v1/media/:id` / `GET /api/v1/remote-media/:id` / `POST /api/v1/media/uploads` | 本地内容寻址媒体、在线远程媒体代理与发洞图片上传 |

### 已保存洞刷新与有界持续更新

| 方法与路径 | 说明 |
| --- | --- |
| `POST /api/v1/posts/:pid/refresh` | `{"full":false}` 后台增量刷新；`{"full":true}` 创建完整更新任务 |
| `GET /api/v1/post-updates` / `PUT /api/v1/post-updates` | 读取/更新当前账号的关注洞持续更新计划（上限 20 个、30/60/120 分钟）与本进程内容修订号 |

### 会话认证、通知与校园信息

| 方法与路径 | 说明 |
| --- | --- |
| `GET /api/v1/session` / `POST /api/v1/session/probe` / `reload` / `login` / `sms` / `challenge` / `logout` | 会话状态检测、热加载、密码登录、短信发送、SMS/OTP 挑战提交与注销清除 |
| `GET /api/v1/notifications` / `POST /api/v1/notifications/:id/read` / `read-all` | 互动消息（`int_msg`）与系统通知（`sys_msg`）查询及已读标记 |
| `GET /api/v1/campus/schedule` / `GET /api/v1/campus/scores` | 实时在线课表与成绩查询（不写入数据库、归档、日志或 AI） |

### 本地整理（标签、研究项目、笔记）

| 方法与路径 | 说明 |
| --- | --- |
| `GET/POST /api/v1/local-tags` · `PATCH/DELETE /api/v1/local-tags/:id` | 本地标签与颜色 CRUD |
| `GET/PUT /api/v1/posts/:pid/tags` · `POST /api/v1/posts/batch/tags` | 帖子标签设置与批量打标 |
| `GET/POST /api/v1/projects` · `PATCH/DELETE /api/v1/projects/:id` | 研究项目 CRUD |
| `GET /api/v1/projects/:id/posts` · `POST .../remove` · `GET/PUT /api/v1/posts/:pid/projects` · `POST /api/v1/posts/batch/projects` | 项目内帖子管理与批量归类 |
| `GET/PUT /api/v1/posts/:pid/note` · `GET/PUT /api/v1/comments/:cid/note` | 帖子级与评论级本地笔记 |

### 持久化任务与 SSE

| 方法与路径 | 说明 |
| --- | --- |
| `GET/POST /api/v1/jobs` · `GET /api/v1/jobs/:id` | 列出、创建、查看持久化后台任务 |
| `GET /api/v1/jobs/:id/events` | SSE 实时事件流；支持 `Last-Event-ID` 从数据库补发缺失事件后再接续实时推送 |
| `POST /api/v1/jobs/:id/pause` \| `resume` \| `cancel` \| `retry` | 任务控制（`import_archive` 与已退役 `monitor_latest` 仅开放 `cancel`） |

### 归档导入导出、原始 JSON 与 Toolkit Bridge

| 方法与路径 | 说明 |
| --- | --- |
| `POST /api/v1/imports` · `GET /api/v1/imports` · `GET /api/v1/imports/:id` | 创建与查询归档导入记录 |
| `POST /api/v1/imports/preflight` · `POST .../preflight/:token/confirm` \| `cancel` | 归档上传预检与本机显式确认/取消 |
| `POST /api/v1/exports` · `preview` · `GET/POST /api/v1/exports/jobs` · `GET .../download` · `POST .../regenerate` | 同步/异步导出 Archive v2.1 或 Markdown ZIP、预览、下载与重新生成 |
| `GET /api/v1/raw-json/jobs` · `GET /api/v1/raw-json/:id/download` | 缓存原始 API JSON 产物列表与下载 |
| `POST/GET /api/v1/bridge/pairings...` | 兼容版一次性接收码配对上传、预检、确认与取消 |
| `POST/GET /api/v1/bridge/device-requests...` · `GET/DELETE /api/v1/bridge/devices...` · `POST /api/v1/bridge/challenges` · `POST/GET /api/v1/bridge/transfers...` | Bridge v2 设备公钥信任注册、撤销、Challenge 签发、签名上传票据与确认入库 |

### 设置、Observer 集成与 AI 研究

| 方法与路径 | 说明 |
| --- | --- |
| `GET/PUT /api/v1/settings` | 通用与 AI 行为设置读写 |
| `GET/PUT /api/v1/settings/observer` · `POST .../test` | Observer HTTPS 地址/Token 配置与连通性测试 |
| `GET /api/v1/observer/status` · `POST /api/v1/observer/sync` · `POST /api/v1/observer/auth/challenge/submit` \| `resend` · `POST /api/v1/observer/auth/retry` | Observer 状态透传、增量同步触发与远端 2FA 挑战协同 |
| `GET /api/v1/removed` · `GET /api/v1/removed/:pid` · `POST /api/v1/removed/:pid/save` | 最近删除列表直读、按需快照详情与显式保存到本地 |
| `POST/PATCH/DELETE /api/v1/settings/ai/providers...` · `POST .../activate` \| `test` | 多 AI Provider 管理、原子切换与连通性探测 |
| `GET /api/v1/ai/providers` · `GET/POST /api/v1/ai/sessions` · `GET /api/v1/ai/sessions/:id` · `POST .../messages` · `GET .../events` · `POST .../cancel` | AI 会话管理、流式 SSE 生成（含检索轨迹与证据报告）及中断 |

## 3. 旧版 PKUHoleTUI 兼容路由

以下顶层路由保留用于兼容既有脚本与旧客户端：

- `GET /health`、`GET /help`
- `GET /posts`（浏览器带 `Accept: text/html` 且无 `begin`/`limit`/`keyword`/`order_by` 查询参数时返回 React SPA，否则返回旧版 JSON）
- `GET /post/:pid`、`GET /comment`、`GET /comments/:pid`、`GET /media/image`
