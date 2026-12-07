# 快速上手与日常使用

本文面向 PkuHoleStudio 的普通使用者，涵盖各平台安装、首次登录、在线/本地双工作区切换、数据位置与升级迁移，以及常见故障排查。

## 1. 安装与启动

PkuHoleStudio 是免安装单二进制程序，不需要额外安装 Go、Node.js 或数据库。

### Windows（推荐）

1. 前往 [GitHub Releases 最新版本](https://github.com/Susurrium/PkuHoleStudio/releases/latest) 下载 `treehole-windows-amd64.zip`。
2. 完整解压到一个固定且可写的目录（例如 `D:\PkuHoleStudio`），**不要直接在压缩包内运行**。
3. 双击 `启动 PkuHoleStudio.cmd`（或直接双击主程序 `treehole-windows-amd64.exe`）。
4. 浏览器会自动打开 `http://127.0.0.1:8080`。使用期间保持终端启动窗口开启，关闭窗口即可停止服务。

> 如果 Windows SmartScreen 提示未签名应用，请先核对文件来自官方 GitHub Release 与对应 `SHA256SUMS.txt`，再选择继续运行。

### macOS（Apple Silicon）

```bash
tar -xzf treehole-darwin-arm64.tar.gz
chmod +x treehole-darwin-arm64
./treehole-darwin-arm64 web
```

首次运行若被系统拦截，请在“系统设置 → 隐私与安全性”中确认允许打开。

### Linux（glibc x86-64）

当前官方构建基于 glibc（不适用于 Alpine / musl）：

```bash
tar -xzf treehole-linux-amd64.tar.gz
chmod +x treehole-linux-amd64
./treehole-linux-amd64 web
```

## 2. 首次使用流程

1. **选择工作区**：首次打开时可选择“在线树洞”或“本地资料库”，之后随时可在顶部/侧边栏切换。
2. **登录北大学号**：进入“在线树洞”后输入北大学号与密码；若本机已有有效会话，程序会自动检测，也可按需点击重新读取。
3. **完成二次验证**：根据页面提示输入短信验证码，或从“北京大学”App → “我的 → 手机令牌”获取 6 位动态口令。密码仅用于本次认证，不由网页保存。
4. **保存第一批资料**：在任意在线帖子详情页点“保存到本地”，或前往“登录与保存”批量保存指定 PID、关注列表或最新时间线（默认勾选“保存全部评论”和“下载图片到本机”）。
5. **查看后台进度**：保存任务创建后可自由离开页面，在“任务中心”实时查看进度，完成后切换到“本地资料库”即可离线检索与整理。

> 如果你已有旧版 JSON 或 `.treehole.zip` 归档，无需先登录，直接打开“导入与导出”检查并确认导入即可。

## 3. 日常功能速查

| 场景 | 操作位置 | 说明 |
| --- | --- | --- |
| 实时浏览、发洞、互动 | 在线树洞 | 支持最新时间线、关注列表、发洞、普通/引用回复、点赞、关注、互动/系统通知与课表成绩 |
| 离线搜索与个人整理 | 本地资料库 | 支持 FTS5 全文搜索、`#PID` / 纯数字精准跳转、本地标签多选筛选、帖子/评论笔记、研究项目与引用关系图 |
| 保持已保存洞最新 | 帖子详情 / 登录与保存 | 打开已保存详情自动增量刷新；可手动“完整更新本地内容”或配置有界关注洞持续更新，见 [内容更新指南](post-updates.md) |
| 补全缺失图片 | 登录与保存 | 运行“补全缺失图片”任务，按内容哈希落盘到本地媒体目录 |
| 切换界面风格 | 账户菜单 / 设置 | 可在 `studio`、经典树洞（`classic`）与 GitHub 风格（`github`）三套内置界面间无缝切换，不触发额外网络请求 |
| 终端键盘界面 | 命令行 `treehole tui` | 适合终端用户使用，TUI 共享同一资料库但不争抢 Web 后台持久任务 |
| 数据迁移与备份 | 导入与导出 | 支持 Archive v2.1 迁移包往返与逐洞 Markdown 导出，见 [归档与迁移指南](archive-and-migration.md) |
| AI 辅助研究 | 设置 → AI 服务 / AI 研究 | 默认关闭，需主动配置 OpenAI-compatible 服务后启用，见 [AI 研究指南](ai-research.md) |
| 24 小时热榜与最近删除 | 设置 → 删除记录与热榜 | 接入自托管 HTTPS Observer 获得完整热榜与删帖记录，见 [Observer 接入指南](self-hosted-observer.md) |

## 4. 本地数据位置、升级与迁移

默认启动后，当前工作目录下会生成两部分本地数据：

- `data/` — 配置文件 `config.json`、登录会话 `cookies.json`、日志（`crawler.log` / `tui.log`）、内容寻址媒体文件、任务导出产物与暂存目录。
- `treehole.db`（及 `-wal` / `-shm`）— SQLite 数据库，存放帖子、评论、本地标签、笔记、研究项目、任务历史、Observer 同步记录与 AI 会话。

### 原地升级

1. 停止正在运行的 PkuHoleStudio（关闭启动窗口或终端进程）。
2. 下载并解压新版本，只替换可执行文件（以及 Windows 下的启动脚本）。
3. 保留原有的 `data/` 与 `treehole.db*`，重新启动后数据库会自动完成增量迁移。

### 固定共享路径（Web 与 TUI 共用）

若希望将资料固定存放在指定路径，或让 Web 与 TUI 共享同一份资料，请每次使用相同的参数：

```powershell
.\treehole-windows-amd64.exe --data-dir D:\PkuHoleStudio\data --db-path D:\PkuHoleStudio\data\treehole.db web
```

## 5. 本地安全边界

- **浏览不自动落盘**：在线浏览的帖子不会悄悄写入数据库，只有主动保存或导入才会持久化。
- **仅回环监听**：`web` 模式只允许绑定 `localhost` 或回环 IP（如 `127.0.0.1`），局域网其他设备无法访问。
- **敏感文件保护**：`config.json`、`cookies.json` 与 AI/Observer Token 仅以本机文件存放，不使用操作系统密钥链；请保护电脑账户，切勿将 `data/` 或 `treehole.db` 上传至公开位置。
- **课表与成绩隔离**：校园课表与成绩默认折叠且仅实时在线展示，不会进入本地数据库、归档、日志或 AI 上下文。

## 6. 常见问题

- **浏览器没有自动打开**：手动访问 `http://127.0.0.1:8080`。
- **8080 端口被占用**：改用其他端口启动，例如 `.\treehole-windows-amd64.exe web --port 8081`，随后访问 `http://127.0.0.1:8081`。
- **启动后看不到原有资料或登录状态**：通常是从不同的工作目录启动，或更换了 `--data-dir` / `--db-path`。回到原目录并使用相同命令即可恢复。
- **本地搜索结果异常或缺失**：先停止 Web 服务，执行 `.\treehole-windows-amd64.exe rebuild-search-index` 重建 FTS5 索引后再启动。
- **需要排查运行错误**：在 Web “运行日志”或“资料库维护”页面导出安全诊断包（不包含数据库、正文、Cookie 或密钥）。
