# 架构与运行时设计

## 1. 总体拓扑

```text
┌─────────────────────────────────────────────────────────────────┐
│  dingdong-pipeline-range (单二进制, Go 1.26, 默认 127.0.0.1:18090) │
│                                                                 │
│  ┌───────────────┐   ┌──────────────────┐   ┌────────────────┐  │
│  │ Vue 3 SPA (/) │   │ MCP (/mcp)       │   │ REST (/api/..) │  │
│  │ go:embed dist │   │ JSON-RPC 2.0     │   │ 管理 + 业务     │  │
│  └───────┬───────┘   └─────────┬────────┘   └───────┬────────┘  │
│          │ fetch /api            │ 控制面中间件        │           │
│          │                     ▼                  │           │
│          │        ┌─────────────────────────┐     │           │
│          │        │ control.Protect         │     │           │
│          │        │ /mcp + /cli/v1/*        │     │           │
│          │        │ 开关/Origin/回环/Bearer │     │           │
│          │        └────────────┬────────────┘     │           │
│          │                     ▼                  │           │
│          │        ┌─────────────────────────┐     │           │
│          │        │ status / invoke         │     │           │
│          │        └────────────┬────────────┘     │           │
│          ▼                     ▼                  ▼           │
│               ┌─────────────────────────┐           │           │
│               │ tools.Service (7 工具)  │◄──────────┤ 管理路由   │
│               │ info/sample/send/...    │           │           │
│               └────────────┬────────────┘           │           │
│                            │                        ▼           │
│                            │             ┌────────────────────┐  │
│                            │             │ server.handleBusiness│ │
│                            │             │ captureWriter 缓冲  │  │
│                            │             └─────────┬──────────┘  │
│                            ▼                       ▼             │
│               ┌───────────────────────────────────────────┐      │
│               │ scenarios (S1–S14) → crypto / codecs      │      │
│               └────────────────────┬──────────────────────┘      │
│                                    ▼                             │
│               ┌───────────────────────────────────────────┐      │
│               │ store.RecordStore (200) / store.LogStore  │      │
│               │ (2000) · 互斥锁 · 环形覆盖 · Wait 通知     │      │
│               └───────────────────────────────────────────┘      │
└─────────────────────────────────────────────────────────────────┘
         ▲ 可选 --proxy http://127.0.0.1:8080（仅回环）
         │
┌────────┴─────────┐
│ 叮咚 Dingdong 代理 │  ← 流水线 postReceive / preDisplay / preSend 双轨处理
└──────────────────┘
```

## 2. 后端模块职责（`src/backend/`）

| 包 | 关键文件 | 职责 |
|---|---|---|
| `main` | `main.go` | 无参或 `serve` 启动 HTTP 服务（解析 `--cli*` 配置并传给 server）；其余参数分发到 `cli.Run` |
| `server` | `server.go`, `capture.go` | 路由分发、1 MiB 请求体限制（`MaxBytesReader`）、panic 恢复、诊断头、响应缓冲入库、管理接口；挂载 `/mcp` 与 `/cli/v1/*` 到控制面中间件 |
| `control` | `control.go`, `cli.go` | 控制面访问策略（`cli_disabled`/`origin_forbidden`/回环免 token/401/403 常量时间 Bearer）、`/cli/v1/status`、`/cli/v1/invoke`、`/cli-audit` 审计日志 |
| `cliconfig` | `cliconfig.go` | CLI YAML 配置（camelCase，缺省按构建 profile）、启动参数/环境变量/配置文件/构建默认优先级合并与远程 token 校验 |
| `internal/buildinfo` | `buildinfo.go` | `Mode="dev"`（发布构建通过 `-ldflags -X ...Mode=prod` 注入）、`IsProd()`/`Profile()` |
| `scenarios` | `types.go`, `router.go`, `registry.go`, `s1_s2.go`…`s14_hybrid.go`, `samples.go` | 业务端点路由匹配、S1–S14 校验/解密/加密逻辑、场景元数据、确定性样例生成 |
| `crypto` | `keys.go`, `symmetric.go`, `asymmetric.go`, `hash.go` | 7 种对称算法、RSA 3 填充、SM2 2 顺序、4 种摘要；统一解析 PEM / hex / base64 密钥 |
| `codecs` | `codecs.go` | 11 种编解码（base64、base64url、hex、url、html、unicode、gzip、zlib、deflate、brotli、zstd） |
| `tools` | `registry.go`, `send.go` | 7 个工具的 JSON Schema、分发、审计日志；`send` 的 SSRF 防护与重定向逐跳校验 |
| `mcp` | `handler.go` | MCP Streamable HTTP：`initialize`、`notifications/initialized`(202)、`ping`、`tools/list`、`tools/call`（外层由 control.Protect 保护） |
| `cli` | `cli.go`, `client.go`, `newcmds.go`, `usage.go`, `pretty.go` | CLI 客户端：7 个工具子命令经 `POST /cli/v1/invoke` 调用；`status`/`doctor`/`invoke`/`token` 子命令；全局参数/环境变量/token 来源/退出码 0–4 |
| `store` | `records.go`, `logs.go` | 互斥锁保护的定长环形缓冲、单调递增 `seq`/`id`、过滤查询、条件变量式 channel 通知 |
| `web` | `embed.go`, `dist/` | `//go:embed dist` 托管 SPA 静态资源，未知非 API 路径回退 `index.html` |

> 访问策略顺序：控制面关闭（403 `cli_disabled`）→ 非空 `Origin`（403 `origin_forbidden`）→ `r.RemoteAddr` 回环放行免 token →
> 非回环缺 Authorization 头 401 `unauthorized` → token 错误/未开启远程 403 `forbidden`。业务端点与 `/api/lab/*` 管理 REST 不经过控制面中间件。
> Web 控制台样例改走 `GET /api/lab/sample`，不向 `/mcp` 发送带 `Origin` 的浏览器请求。

## 3. 业务请求生命周期（关键不变量）

`server.handleBusiness` 的执行顺序是检查台数据正确性的核心：

1. `readBodyLimited` 读取请求体，超过 1 MiB（1,048,576 B）立即返回 `413 body_too_large`（不记入业务记录）。
2. `scenarios.Match(method, path)` 匹配端点；未匹配时记录 `scenario="unknown"` 的 404 记录。
3. 调用 `handler(in)` 得到 `out`（状态码、响应头、响应体、校验结论）与可选 `*laberr.Error`。
4. 将响应完整写入**内存** `captureWriter`（成功写 `out.Status` + `out.Body`；失败写结构化 JSON 错误）。
5. `buildRecord` 从 `captureWriter` 提取**已最终确定**的状态码、响应头、响应字节数、SHA-256 与预览。
6. `s.Records.Add(rec)` 原子分配 `rec-%06d` 与 `seq` 并唤醒长轮询等待者。
7. `setDiagnosticHeaders` 注入 `X-Lab-Record-Id` / `X-Lab-Scenario` / `X-Lab-Request-Sha256` / `X-Lab-Request-Bytes`。
8. `logRequest` 写入运行日志，`cw.flushTo(w)` 将响应一次性刷给客户端。

> 为什么必须先缓冲再入库？如果先 `Add` 再写响应体，长轮询（`records --wait-ms`）会在响应体尚未捕获时
> 被唤醒，读到 `response_bytes=0` 的不完整记录；如果写完再入库，又无法在同一次响应中携带 `X-Lab-Record-Id`。
> 内存缓冲同时满足「记录完整可见」与「响应头携带记录 ID」。

## 4. 双轨语义（与叮咚流水线对齐）

- **线上副本（Wire Copy）**：叮咚代理未拦截修改时逐字节直通。靶场记录的 `body_sha256` / `body_bytes`
  即线上真实请求字节，可与客户端发出的密文摘要直接比对。
- **展示副本（Display Copy）**：叮咚在 `postReceive → preDisplay` 展示链解密后用于历史与拦截编辑；
  拦截修改放行时，由 `preSend` 重新加密/编码写回线上。
- **失败放行（Fail-Open）**：流水线节点失败时整图放弃，靶场收到的字节应与未配置流水线时完全一致；
  S9 的四个 `/api/lab/fail/*` 与 `/api/lab/plain/json` 始终返回 200，用于对照验证。

## 5. 前端架构（`src/frontend/src/`）

- **入口**：`main.ts` → `App.vue`（深色顶栏、视图切换 `lab | inspector | access`、中英切换、全局弹窗与 Toast）。
- **数据层**：`api.ts` 封装 REST（含 `/api/lab/sample`，避免浏览器带 `Origin` 调 `/mcp`）与业务发送；
  `types.ts` 定义与后端 `snake_case` 对齐的接口；`i18n.ts` 提供 `zh`（默认，持久化 `localStorage['lab-locale']`）/ `en` 切换。
- **实验台**：`LabView.vue` = `ScenarioNav`（粘性侧栏 + 搜索）+ `OverviewHero` + 10 张 `ScenarioCard`
  （参数复制、变体选择、样例发送/预览、SHA-256 一致性徽章、叮咚配置步骤与预期）。
- **检查台**：`InspectorView.vue` 每 2.5s 静默轮询 `GET /api/lab/records?limit=200`，支持搜索/场景/结论过滤、
  手动刷新、重置与失败底栏提示；点击行打开 `RecordDetailModal`（双栏请求/响应、UTF-8/HEX 切换、导出 JSON）。
- **接入页**：`AccessView.vue` 展示 MCP 配置与控制面开关/鉴权说明、7 工具 + `status`/`doctor`/`invoke`/`token` CLI 速查、REST 路由表与运行时 `/api/lab/meta` 原文。
