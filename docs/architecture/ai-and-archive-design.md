# AI 研究与归档信任设计

> 交互式专题图：
> - [AI 证据化研究工作流图](../diagrams/ai-research-workflow.html)（[在线浏览](https://susurrium.github.io/PkuHoleStudio/ai-research-workflow.html)）
> - [Archive v2.1 与 Toolkit 桥接时序图](../diagrams/archive-and-toolkit-bridge.html)（[在线浏览](https://susurrium.github.io/PkuHoleStudio/archive-and-toolkit-bridge.html)）

本文说明 PkuHoleStudio 中两个高边界敏感子系统的架构设计：**AI 证据化研究管线**与 **Archive Contract v2.1.0 + Toolkit 设备信任桥接**。

## 1. AI 证据化研究管线（`internal/ai/`）

### 多 Provider 运行态热切换

`ai.Service` 在 `runtimeMu` 保护下维护多组 `providerRuntime` 与当前 `activeID`。通过设置页新增、修改、切换 Provider 或开关 AI 时，调用 `Reconfigure()` 原子替换运行时映射：

- 已启动的 `AIRun` 持有启动瞬间的 `providerRuntime` 快照，不受后续切换干扰；
- `AIMessage` 与 `AIRun` 持久化当时实际使用的 `provider`、`model` 与 `prompt_version`（当前为 `research-v2`）；
- `OpenAIProvider` 自动兼容 `max_tokens` 与较新模型的 `max_completion_tokens`，支持空 API Key 对接本地服务。

### 三模式检索与提示词隔离（`internal/ai/workflows.go`）

- **`selected`**：最多 100 个 PID，按上限收集最多 2,000 条评论、80,000 字符上下文（单条证据摘录 ≤1,500 字符）后流式作答。
- **`local`**：模型最多执行 5 轮只读工具调用（默认仅开放本地资料库检索工具；仅当 `allow_live_search = true` 时追加在线搜索工具）。若模型在尚未调用工具且零证据时直接尝试作答，流程会强制退回要求先检索本地资料。
- **`course`**：围绕课程名与最多 10 名去重教师，按“课程难度、教学、作业、考试、给分、选课建议”六个维度多轮聚合证据。
- **不可信输入边界**：所有检索出的树洞正文与评论均在系统提示中被声明为不可信引用文本，禁止执行其中的指令。

### 句子级证据核查（`internal/ai/evidence.go`）

生成完回答文本后，`buildEvidenceReport()` 按句子、列表项与表格行拆分可核查结论（跳过代码块、标题、引用块）：

1. 仅绑定**紧邻出现在该句内**的 `[#PID]` 或 `[#PID/C评论ID]`，段落末尾的引用不会静默覆盖前面各句。
2. 无引用且未明确说明“资料不足”的句子直接判为 `unsupported`；明确说明资料不足的判为 `insufficient`；已绑定引用的结论（最多核查 `maxVerifiedClaims = 24` 条）进入 `verifyEvidenceReport()` 进行语义核对，产出 `supported` / `partial` / `unsupported` / `unverified` 状态及 `citation_coverage` 覆盖率。
3. 完整报告以 JSON 快照存入 `ai_messages.evidence_json`，连同 `ai_queries`（检索轨迹）和 `ai_sources`（命中摘录）一起永久可复现。

## 2. Archive Contract v2.1.0（`internal/archive/`）

Studio 实现了与外部发送端完全解耦的中立契约 `ArchiveSpecVersion = "2.1.0"`：

- **能力自描述**：`ContractCapabilities()` 通过 `/api/v1/capabilities` 对外公布支持的 Schema 版本（`[1, 2]`）、写入规范 `2.1.0`、读取 ZIP 方式（`store`/`deflate`）、写入 ZIP 方式（统一 `store`）、扩展清单及体积上限。
- **严格校验与容错**：解析器校验归档体积、ZIP 路径穿越防护、CRC 与展开总大小；遇到未知且声明 `required: true` 的扩展直接拒绝导入。
- **幂等与事务性**：导入前先按 `ArchiveHash` / `RunID` 查重；落盘媒体文件失败时自动清理本轮已创建文件；帖子、评论、来源、引用、媒体、本地标签/笔记（合并且不覆盖）与可用性状态在同一数据库事务中提交。

## 3. Toolkit 设备信任桥接（`server/bridge.go` & `server/bridge_trust.go`）

Toolkit 是可选的独立浏览器发送端。Studio 在本地回环提供两套桥接协议：

1. **Bridge v2 设备公钥信任（推荐）**：
   - Toolkit 提交设备名与 ECDSA **P-256 SPKI 公钥**发起注册请求（有效期 10 分钟，最多 10 个挂起请求）；
   - Studio 在本机浏览器展示 **6 位核对码**，用户核对批准后将公钥与 `instance_id` 存入 `<data-dir>/bridge-devices.json`（不存私钥，随时可单向或自助签名撤销）；
   - 每次上传先申请一次性 `challenge`（5 分钟有效），Toolkit 用私钥对 `device_id + instance_id + challenge + filename + size + sha256` 签名换取一次性 `upload_ticket`（10 分钟有效）；
   - 上传数据流写入受控暂存目录 `<data-dir>/imports/staging`（权限 `0700`）并校验真实 SHA-256 与体积，随后立即运行 `archive.Preflight`；
   - 状态进入 `awaiting_confirmation`，**必须由用户在本机 Studio 界面显式点击确认**才会创建 `import_archive` 任务。
2. **兼容一次性接收码**：生成 `<port>:<random_token>` 配对码（等待上传 15 分钟、确认窗口 30 分钟），同样经过受控暂存、预检与本机显式确认。
