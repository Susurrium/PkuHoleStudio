# 认证流程与串行请求控制

> 交互式时序图：[认证与串行流控时序图](../diagrams/auth-and-traffic-control.html)（[GitHub Pages 在线浏览](https://susurrium.github.io/PkuHoleStudio/auth-and-traffic-control.html)）

PkuHoleStudio 通过 `internal/client` 与 `internal/service/auth.go` 统一处理北大 IAAA / Treehole 双阶段登录，并由 `controlledTransport` 对所有发往上游树洞的 HTTP 请求施加串行与退避保护。

## 1. 双阶段登录握手（`internal/client/auth_flow.go`）

登录流程严格区分 **IAAA 阶段（`iaaa`）** 与 **树洞会话阶段（`treehole`）**，避免将短信或手机令牌提交到错误端点：

1. **已有会话探测**：`BootstrapSession()` 首先调用 `finalizeAuthStatus()` → `ProbeSession()` 检查已加载的 `cookies.json` 与 JWT 是否直接可读在线接口；有效则立即返回，无需重新输密码。
2. **IAAA OAuth 认证**：若需密码登录，调用 `OAuthLoginWithVerification(username, password, smsCode, otpCode)`：
   - 未返回 `token` 时，先从报错信息识别挑战类型，并查询 `lookupIAAAVerificationMode(username)` 区分**短信验证码（`sms`）**与**北京大学 App 手机令牌（`otp`）**；
   - 若为 IAAA 短信挑战且尚未提交验证码，自动调用 `SendIAAASMSCode()` 并返回脱敏后的手机号掩码；若为手机令牌，则明确提示在“北京大学”App → “我的 → 手机令牌”获取 6 位动态口令。
3. **Treehole HTTPS SSO 换取会话**：拿到 IAAA `token` 后执行 `SSOLogin(token)`（首跳强制 HTTPS 并启用系统 CA 校验，按 URL 查询参数精确提取重定向令牌）。
4. **Treehole 二次验证**：SSO 后再次调用 `finalizeAuthStatus()` 探测：
   - 若树洞侧要求二次验证（`ChallengeStage: "treehole"`），且配置了 `secret_key`（TOTP）且挑战为 `otp`，自动用 `pquerna/otp/totp` 生成 6 位动态口令提交 `LoginByToken`；
   - 否则由前端展示真实阶段与挑战类型，用户提交验证码后走 `SubmitSMSCode` / `SubmitOTPCode`，验证通过后自动 `SaveCookies()` 落盘。

> **安全边界**：Web 登录接口拒绝非本机来源，密码只用于本次内存认证，绝不写入 `config.json`、日志或 API 响应；`POST /api/v1/session/logout` 清除内存与磁盘 Cookie/Authorization 并重置 `managedCookieJar`。

## 2. 统一串行流控 `controlledTransport`（`internal/client/request_control.go`）

所有树洞 API 与媒体下载请求共用 `Client` 内部的 `controlledTransport`（`http.RoundTripper` 包装层）：

| 机制 | 实现细节 |
| --- | --- |
| **全局单槽互斥** | `slot: make(chan struct{}, 1)` 在发请求前占位，且**必须等到 `response.Body` 读至 `EOF` 或 `Close()` 时才由 `controlledBody` 释放**，防止大图片或长响应流并发叠加 |
| **最小启动间隔** | 每次发请求前等待至 `t.next`，放行后立即推进 `t.next = time.Now().Add(1 * time.Second)` |
| **指数退避与 `Retry-After`** | 网络错误、HTTP 429 或 5xx（含响应体读取中途断流）累加 `failures`，退避公式为 `min(30s × 2^(failures-1), 30m)`，并与 `Retry-After`（秒数或 HTTP 日期）取较大值；成功响应后 `failures` 归零 |
| **账号切换隔离** | `AccountID()` 解析当前 JWT 中的 `iss + (sub\|uid\|user_id\|student_id)` 并做 SHA-256 哈希；携带 `WithRequestAccount(ctx, expected)` 的后台请求在真正发送前核对当前会话与请求头 Token 是否仍属于同一账号，不一致立即返回 `ErrAccountChanged` |
| **单轮请求预算** | 携带 `WithRequestBudget(ctx, budget)` 的持续更新请求在发包前原子扣减 `RequestBudget`，预算归零立即返回 `ErrRequestBudget`（默认每轮 100 次） |
