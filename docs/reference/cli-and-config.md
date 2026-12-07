# CLI 命令与配置参考

所有运行入口共享同一套 `internal/app` 组合根、配置解析、SQLite 数据库和业务服务层。

## 1. CLI 子命令与全局参数

### 全局持久化参数（所有子命令通用）

| 参数 | 默认值 | 说明 |
| --- | --- | --- |
| `--data-dir` | `data` | 资料目录：存放 `config.json`、`cookies.json`、日志、媒体、任务暂存与导出产物 |
| `--db-path` | 空（沿用配置 `./treehole.db`） | 显式覆盖 SQLite 数据库文件路径；需让数据库跟随资料目录时建议同时指定 `--data-dir` 与 `--db-path` |
| `--tui-capture-dir` | 空 | 调试用：将 TUI 原始 ANSI 输出与最新帧快照写入指定目录 |
| `--version` | — | 输出编译注入的版本号 |

### 子命令总览

| 命令 | 说明 | 关键参数与默认行为 |
| --- | --- | --- |
| `treehole` / `treehole web` | 启动本机 Web SPA 与 `/api/v1`（无参数默认执行） | `--host 127.0.0.1`（仅允许 `localhost` 或回环 IP）、`-p/--port 8080`、`--open=true` |
| `treehole tui` | 启动 Bubble Tea v2 键盘终端界面 | 禁用后台持久任务队列（`DisableJobs: true`），不与同时运行的 Web 争抢任务 |
| `treehole server` | 启动 API-only 服务（不含嵌入式 SPA） | `--host 127.0.0.1`、`-p/--port 8081`、`--allow-remote=false`、`--api-token`（非回环监听必须同时启用 `--allow-remote` 并提供 ≥24 字符 Token） |
| `treehole crawler` | 兼容的命令行批量分页采集 | `--start-page 1`、`--max-pages 0`（0=无限）、`--page-interval 1`、`--loop-pages/-k 0`、`--loop-interval 60`、`--save-json=false`、`--posts-per-request 200`、`--comments-per-post 200`、`--fetch-images=false`、`--convert-webp=true` |
| `treehole crawler fetch-images` | 兼容旧版资料批量下载图片至 `--data-dir/images` | `--convert-webp=true`（日常使用建议走 Web“补全缺失图片”） |
| `treehole crawler fetch-thumbnails` | 兼容旧版 TUI 按 media ID 范围缓存缩略图 | `--start-id`（必填）、`--end-id`（必填）、`--convert-webp=false` |
| `treehole rebuild-search-index` | 重建 SQLite FTS5 `posts_fts` / `comments_fts` 全文索引 | 需先停止 Web，且二进制须带 `-tags sqlite_fts5` 编译 |

### 常用命令示例

```powershell
# 指定共享资料目录启动 Web（推荐固定目录长期使用）
.\treehole-windows-amd64.exe --data-dir D:\PkuHoleStudio\profile --db-path D:\PkuHoleStudio\profile\treehole.db web

# 更换本地端口且不自动拉起浏览器
.\treehole-windows-amd64.exe web --port 8081 --open=false

# 局域网 API-only 模式（强校验 Bearer Token ≥ 24 字符）
$env:PKUHOLE_SERVER_API_TOKEN = "请替换为至少24字符的高熵随机值"
.\treehole-windows-amd64.exe server --host 0.0.0.0 --port 8081 --allow-remote
```

## 2. 环境变量

| 变量 | 用途 |
| --- | --- |
| `PKUHOLE_SERVER_API_TOKEN` | `treehole server` 的 Bearer Token（优先于命令行 `--api-token`，避免进程参数泄露） |
| `PKUHOLE_AI_API_KEY` | 覆盖当前活动 AI Provider 的 API Key（适合不将密钥写入 `config.json` 的场景） |
| `PKUHOLE_LIVE_TEST=1` | 开发测试开关：启用 `internal/client` 与 `internal/crawler` 中默认跳过的实时联调测试 |

## 3. 运行目录结构（`--data-dir`）

```text
<data-dir>/
├── config.json           # 主配置（设备 UUID、数据库、CORS、AI、Observer）
├── cookies.json          # 本机树洞会话 Cookie 与 JWT Authorization
├── bridge-devices.json   # 已批准的 Toolkit 信任设备（仅存 P-256 公钥）
├── crawler.log           # 主服务与采集日志（经路径与凭据遮蔽）
├── tui.log               # TUI 运行日志
├── .search_history       # TUI 兼容搜索历史
├── media/                # 内容寻址（SHA-256）本地媒体存储
├── imports/staging/      # 归档上传与 Toolkit 桥接受控暂存目录（0700）
├── exports/              # Archive v2.1 / Markdown 导出产物（默认 30 天过期清理）
├── raw/                  # 受管理的原始 API JSON 缓存产物
└── images/ thumbnails/   # 兼容旧版 CLI/TUI 的图片与缩略图缓存
```

## 4. `config.json` 配置参考

以下示例仅展示脱敏字段结构，实际运行由程序自动生成并校验：

```json
{
  "username": "",
  "password": "",
  "secret_key": "",
  "device_uuid": "由程序首次启动自动生成",
  "database": {
    "type": "sqlite3",
    "db_file": "./treehole.db"
  },
  "cors": {
    "allow_origins": [],
    "allow_methods": ["GET", "POST", "OPTIONS"],
    "allow_headers": ["Origin", "Content-Type", "Accept", "Authorization", "Last-Event-ID"]
  },
  "ai": {
    "enabled": false,
    "allow_live_search": false,
    "max_search_rounds": 5,
    "active_provider": "default",
    "providers": [
      {
        "id": "default",
        "name": "DeepSeek",
        "base_url": "https://api.deepseek.com",
        "api_key": "",
        "model": "deepseek-chat",
        "temperature": 0.2,
        "max_output_tokens": 4096,
        "request_timeout_seconds": 120
      }
    ]
  },
  "observer": {
    "enabled": false,
    "base_url": "",
    "api_token": "",
    "request_timeout_seconds": 30,
    "mirror_removed_locally": false,
    "auto_sync_on_start": true,
    "sync_interval_minutes": 15,
    "sync_before_export": false
  }
}
```

> **安全说明**：`cors.allow_origins` 为空或包含 `*` 时，服务端会自动收缩为仅允许回环来源（`localhost` / loopback IP）；Web 密码登录不会将密码回写进 `config.json`；配置保存统一采用临时文件原子替换。
