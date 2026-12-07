# 三套 Web UI 预设架构

PkuHoleStudio 的 Web 前端位于 `web/`（React 19 + TypeScript 7 + Vite 8 + Tailwind CSS 4 + TanStack Query 5 + Zustand 5），编译产物通过 Go `embed` 直接打入单一可执行文件，并由 `server/spa.go` 托管。

## 1. 预设注册与按需懒加载

系统内置三套官方布局预设，在 `web/src/presets/registry.tsx` 中统一注册并通过 `localStorage` 键 `pkustudio:layout-preset` 持久化：

| 预设标识 | 界面名称 | 定位与加载策略 | 详细规格 |
| --- | --- | --- | --- |
| `studio` | Studio（默认） | 面向现代资料研究与双工作区的标准布局，随主包同步加载 | 主应用内置 |
| `classic` | 经典树洞 | 还原原版树洞双层顶栏、固定背景、主洞纵向 + 回复横向展开与右侧详情抽屉，`React.lazy` 动态分包 | [经典树洞 UI 规格](../reference/ui-specs/classic-treehole-ui-spec.md) |
| `github` | GitHub 风格 | 基于 Primer 设计令牌与 Octicons 的 Issues / Conversation 风格布局，`React.lazy` 动态分包，支持 `system`/`light`/`dark` 配色 | [GitHub 风格 UI 规格](../reference/ui-specs/github-ui-spec.md) |

## 2. 强制共享业务层

三套预设仅负责信息架构、视觉表现与响应式排版，**严禁在各自页面里重复实现业务规则**。以下核心逻辑集中在共享层：

- `web/src/lib/api.ts`、`types.ts` — `/api/v1` 请求客户端、统一错误解析与类型契约。
- `web/src/features/posts/usePostsExplorer.ts`、`usePostDetail.ts`、`updates.ts` — 帖子列表筛选、评论游标分页与 `#comment-CID` 自动恢复（上限 2000 条）、已保存洞自动增量刷新与完整更新触发。
- `web/src/features/online/` — 在线会话状态、连通性与 24 小时热榜来源/新鲜度解释。
- `web/src/store/ui.ts` — 工作区切换（在线树洞 / 本地资料库）、布局预设与最近浏览位置恢复。

核心约束：**切换任意 UI 预设绝不触发同步、发洞、回复、点赞、关注或已读副作用**；在线只读或未登录态不得渲染可提交的假操作按钮。

## 3. 嵌入托管与 `/posts` 兼容分流（`server/spa.go`）

`AttachSPA` 在注册路由前挂载中间件以兼容历史 PKUHoleTUI REST 客户端：

- 当收到 `GET /posts` 且 `Accept` 包含 `text/html`，同时**不含**旧版查询参数（`begin`、`limit`、`keyword`、`order_by`）时，直接返回 React SPA 的 `index.html`，确保在“资料库”页面按 `Ctrl+R` 刷新不会落入旧版 JSON 接口；
- 其余非 `/api/` 且非静态资源后缀的路径通过 `NoRoute` 回退至 `index.html`，支持 React Router 任意深链接；`/api/*` 缺失路由保持 404。

## 4. 测试与视觉回归基线

- **单元与组件测试**：`web/` 下执行 `npm test`（Vitest + Testing Library + jsdom），覆盖三套预设的自动刷新、热榜降级展示、评论身份与 API 封装。
- **E2E 与视觉回归**：`npm run e2e`（Playwright Chromium），其中 `e2e/classic-quality.spec.ts` 与 `e2e/github-quality.spec.ts` 覆盖 390px / 1024px / 1280px 响应式布局、键盘无障碍与截图基线。
- **Windows 平台对齐**：提交的 `*-chromium-win32` 视觉基线固定在 Windows 采样，因此 `.github/workflows/ci.yml` 与 `release.yml` 均在 `windows-latest` 运行 `web-e2e`，避免跨平台字体栅格差异造成误报。
