# AGENTS.md

PkuHoleStudio 是一个本地优先的北大树洞桌面/Web/TUI 客户端与资料研究工作台（Go 1.26.5 + `CGO_ENABLED=1` SQLite FTS5 + 嵌入式 React 19 / TypeScript / Vite 8 前端）。

## 目录速览

- `cmd/` — Cobra CLI 入口：`web`（无参数默认）、`tui`、`crawler`（含 `fetch-images` / `fetch-thumbnails`）、`server`、`rebuild-search-index`
- `internal/app/` — 应用组合根 `App` 与 15 类持久化任务处理器
- `internal/client/` — IAAA/Treehole 登录握手、短信/手机令牌挑战、统一串行流控 `controlledTransport` 与账号隔离
- `internal/service/` — TUI / Web / 任务共用的业务层（Post、PostUpdates、Search、Sync、Media、Dashboard、Observer、Notifications、Logs、Library、Settings、Auth）
- `internal/db/` — GORM + SQLite WAL（兼容 PostgreSQL）、14 个增量迁移、FTS5 trigram 全文检索与任务/AI/Observer 持久化
- `internal/jobs/` — 持久化任务队列、状态机、检查点与 SSE 事件补发
- `internal/archive/` — Archive Contract v2.1.0 预检、导入、导出与契约黄金测试（`testdata/contract/`）
- `internal/ai/` — 多 OpenAI-compatible Provider、`selected`/`local`/`course` 检索工作流与句子级证据核查
- `internal/tui/` — Bubble Tea v2 键盘终端界面与 Kitty 图片渲染
- `server/` — Gin 兼容旧路由、`/api/v1`、嵌入式 SPA 托管与 Toolkit 设备信任桥接（P-256 签名）
- `web/` — React 19 + Vite 8 + Tailwind 4 客户端，内置 `studio`、`classic`、`github` 三套布局预设与 Vitest/Playwright 测试
- `packaging/windows/` — Windows 发布包双击启动脚本与说明
- `docs/` — 简体中文活跃文档（`guide/`、`architecture/`、`reference/`、`diagrams/`），外加 `releases/` 与只读 `archive/`

## 开发注意事项

- **CGO 与 FTS5 构建**：SQLite 使用 `mattn/go-sqlite3`，正式构建与测试务必带 `-tags sqlite_fts5`（Windows 需 MSYS2 UCRT64 `gcc`）。`server` 与嵌入式 Web 始终参与正式构建，先在 `web/` 执行 `npm run build` 再编 Go。
- **不泄露隐私与凭据**：日志、错误返回、文档样例、测试和提交中不得出现真实学号、密码、Cookie、JWT、TOTP 密钥、AI API Key、Observer Token、课表成绩或真实树洞正文；不提交 `data/`、`*.db*`、`work/`、`.out/`。
- **严守安全与流量边界**：
  - `web` 仅允许绑定回环地址；`server` 非回环监听必须显式 `--allow-remote` 且配置至少 24 字符的 Bearer Token。
  - 在线浏览不自动写库；密码与验证码接口拒绝非本机来源且不落盘；Observer 只接受 HTTPS 且禁止跨源重定向；Toolkit 归档入库前必须经过预检与用户显式确认。
  - 树洞请求统一走 `controlledTransport`（单槽串行至 `Body.Close`、≥1 秒间隔、429/5xx 指数退避 + `Retry-After`、JWT `AccountID` 核对），不要绕过。
- **SQLite 迁移只追加不改旧**：`internal/db/migrations.go` 中已有版本号（1–14）不要修改，新结构递增版本号追加并补测试。
- **三套 Web 预设共用业务层**：数据请求、权限判断、URL 查询参数与副作用集中在 `web/src/features/` 与 `web/src/lib/`，不要在 `studio` / `classic` / `github` 中各写一套规则。Playwright 视觉基线（`*-chromium-win32`）固定在 Windows 采样。
- **归档契约与来源边界**：修改 Archive v2.1 需通过 `internal/archive` 契约/黄金包测试；不要擅自修改 `NOTICE.md` 的来源与授权声明。

## 常用开发与验证命令

```bash
# 前端测试与构建（嵌入 Go 二进制前必须先 build）
cd web
npm ci
npm test
npm run build
npm run e2e   # 含经典/GitHub 布局视觉回归（Windows Chromium 基线）

# Go 测试、检查与构建（根目录）
go test -tags sqlite_fts5 ./...
go vet -tags sqlite_fts5 ./...
go build -tags sqlite_fts5 -o treehole ./cmd

# 前后端联调
go run -tags sqlite_fts5 ./cmd server --host 127.0.0.1 --port 8080
# 另一终端：cd web && npm run dev
```

## 文档归属约定

活跃文档统一使用简体中文，按主题归类，避免在单篇文档末尾堆砌杂项：

- 安装、日常使用、持续更新、归档迁移、AI、Observer 接入 → `docs/guide/`
- 系统架构、认证流控、任务调度、存储检索、AI/归档设计、多预设 UI → `docs/architecture/`
- CLI/配置、API v1、上游树洞接口笔记、UI 详细规格 → `docs/reference/`
- Archify 交互式架构与流程图 → `docs/diagrams/`（源码 JSON 放 `docs/diagrams/src/`，受 `.gitignore` 白名单保护，推送 `main` 后由 `.github/workflows/pages.yml` 自动发布至 GitHub Pages）
- 历史验收、上游基线与发布说明 → `docs/archive/`、`docs/releases/`（一般不回改）

## 发布流程

CI（`.github/workflows/ci.yml`）与发布（`.github/workflows/release.yml`）均运行在 GitHub Actions 上：

1. 更新 `CHANGELOG.md`（把 `Unreleased` 归档到目标版本）并新增 `docs/releases/vX.Y.Z.md`（`release.yml` 直接读取该文件作为 Release 正文，**`docs/releases/` 路径不可改动**），同步更新 `README.md` 中的当前版本号。
2. 本地与 PR 上跑通 Go 测试、`npm test`、`npm run build` 及 Windows Playwright E2E，合入 `main` 并确认 `CI` 通过。
3. 推送 `v*` 标签（或在 Actions 中手动触发 `workflow_dispatch`）：
   ```powershell
   git tag -a vX.Y.Z -m "PkuHoleStudio vX.Y.Z"
   git push origin vX.Y.Z
   ```
4. `release.yml` 自动重跑测试与 E2E，构建 Linux、macOS、Windows（含 `packaging/windows/` 启动脚本）产物与 `SHA256SUMS.txt`，并创建 GitHub Release（含 `-` 后缀的标签自动标记为 Prerelease）。
