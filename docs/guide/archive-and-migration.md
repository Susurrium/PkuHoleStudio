# 归档导入、导出与 Toolkit 迁移

PkuHoleStudio 支持在不依赖任何外部工具的情况下独立完成归档导入与导出，也支持与可选的浏览器端工具 Toolkit 通过本地安全桥接传输入库。

## 1. 支持的归档格式

| 方向 | 格式 | 说明 |
| --- | --- | --- |
| 导入 | 旧版 `{holes, comments}` JSON | 兼容历史导出脚本生成的单文件 JSON |
| 导入 / 导出 | **Archive Contract v2.1.0**（`.treehole.zip`） | 中立可移植归档格式；写入采用 ZIP `STORE`，读取兼容 `STORE` 与 `DEFLATE` |
| 导出 | 逐洞 Markdown ZIP | 适合长期人类阅读与外部分享，自带本地图片及缺失图片占位说明，包含本地标签与笔记 |

Archive v2.1.0 归档除了帖子与评论主体，还通过标准扩展无损往返：

- `io.github.susurrium.pkuhole.media`：图片与缩略图元数据、本地文件及 SHA-256 校验，缺失图片记录为 `missing` 而不是静默丢弃。
- `io.github.susurrium.pkuhole.studio-metadata`：本地标签（含颜色）、帖子笔记与评论笔记。导入采用**合并且不覆盖**策略——目标库中已有的笔记不会被覆盖。
- `io.github.susurrium.pkuhole.studio-sources`：多来源记录（去重、限量并忽略 `contextOnly` 噪声）。
- `io.github.susurrium.pkuhole.availability`：Observer 观察到的删除/恢复状态与完整性标记。

> 契约规范与黄金夹具位于 [SPECIFICATION.md](../../internal/archive/testdata/contract/schemas/SPECIFICATION.md) 与 [v2/archives/README.md](../../internal/archive/testdata/contract/v2/archives/README.md)。

## 2. 导入已有资料

不需要先登录在线树洞，离线即可导入：

1. 打开 **“导入与导出 → 导入文件”**。
2. 选择旧版 JSON、ZIP 或 `.treehole.zip`，点击**“检查文件”**（预检）。
3. 预检会校验文件体积、ZIP 路径安全、CRC 与展开体积，报告 `valid_items`、评论数、来源、引用、媒体、生产者版本、扩展声明以及是否为重复归档。
4. 确认无误后点击**“确认导入”**，创建持久化 `import_archive` 任务并在“导入历史”查看最终报告。

- **重复导入安全**：按归档哈希与 `run_id` 去重，不会产生重复帖子与评论。
- **不可暂停**：归档导入任务只开放取消；若中途中断，重新上传检查即可，过期暂存文件会在启动或清理任务中自动删除（默认清理超过 7 天的孤立暂存文件）。
- **引用上下文隔离**：标记为 `referenced`（`context_only = true`）的引用背景洞会被保存以支持引用图跳转，但默认不混入普通资料列表与搜索结果。

## 3. 导出迁移包与 Markdown

打开 **“导入与导出 → 导出资料”**（也可直接在某个**研究项目**页面一键导出）：

1. 留空 PID 表示导出全部资料，或填入指定 PID / 选定项目。
2. 可选执行**“在线更新 → 下载媒体 → 重建引用”**后再打包；若启用了 Observer 且开启“导出前同步”，会先拉取最新 Observer 事件（同步失败不会静默导出旧数据，会提示重试或由你明确确认使用当前本地数据）。
3. 选择导出为 **Studio 迁移包（Archive v2.1）** 或 **Markdown ZIP**，任务完成后在导出历史下载。

- **缺失 PID 透明报告**：当请求范围中的部分 PID 不在本地时，manifest 与 Markdown 索引会明确记录请求总数、命中数与缺失列表。
- **重新生成与过期清理**：导出产物默认保留 30 天；产物清理后可直接点击**“重新生成”**按原参数创建新任务，原历史任务保持不变。

## 4. 可选：Toolkit 本地桥接

Toolkit 是独立、可选的浏览器归档发送端，**不是 Studio 的运行依赖**。如需从浏览器直接推送归档到本机 Studio：

- **设备信任模式（推荐）**：在 Toolkit 发起设备信任请求 → Studio 页面核对 6 位验证码并批准（仅保存 P-256 公钥，随时可撤销）→ 每次传输由 Toolkit 对 `challenge + 文件名 + 大小 + SHA-256` 签名换取一次性上传票据 → 文件进入受控暂存目录并完成预检 → **仍需在 Studio 页面手动确认**后才入库。
- **一次性接收码模式（兼容）**：在 Studio 生成带端口前缀的一次性配对码（等待上传 15 分钟、确认窗口 30 分钟），供单次传输使用。

> 协议细节与交互时序见 [AI 研究与归档信任设计](../architecture/ai-and-archive-design.md) 与 [Archive 与 Toolkit 桥接时序图](../diagrams/archive-and-toolkit-bridge.html)。
