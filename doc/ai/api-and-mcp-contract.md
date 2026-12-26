# API / MCP / CLI 契约参考

所有接口字段统一 `snake_case`（控制面 `/cli/v1/*` 与配置文件为 camelCase）。MCP、CLI、REST 管理接口与 Web 控制台共享 `tools.Service` 与同一份内存存储。

## 1. 通用约定

- **Base URL**：`http://127.0.0.1:18090`（可用 `--port` 修改；CLI 用 `--endpoint` 或 `DINGDONG_CLI_ENDPOINT`/`DINGDONG_LAB_ENDPOINT` 指定）。
- **请求体上限**：`1 MiB = 1,048,576` 字节，超过返回 `413 body_too_large`（`/cli/v1/invoke` 内部上限 2 MiB）。
- **错误格式**（HTTP 4xx/5xx 与工具错误 `structuredContent.error` 同构）：
  ```json
  {"ok": false, "error": {"code": "decrypt_failed", "message": "…", "expected_sign": "…"}}
  ```
- **业务诊断响应头**（所有 `/api/lab/*` 业务响应携带）：
  - `X-Lab-Record-Id`：如 `rec-000001`，与检查台记录一一对应。
  - `X-Lab-Scenario`：场景号（如 `s1`；未匹配路径为 `unknown`）。
  - `X-Lab-Request-Sha256`：靶场收到的原始请求体字节 SHA-256（小写 hex）。
  - `X-Lab-Request-Bytes`：原始请求体字节数。

## 1.1 控制面访问控制（`/cli/v1/*` 与 `/mcp`）

- **构建默认**：`dev` 构建（`internal/buildinfo.Mode="dev"`）默认 `enabled=true`；`prod` 构建（发布脚本/Docker/Release 通过
  `-ldflags "-X dingdong-pipeline-range/backend/internal/buildinfo.Mode=prod"` 注入）默认 `enabled=false`。
- **配置优先级**：启动参数 > 环境变量 > 配置文件 > 构建默认。
  - 参数：`--cli auto|on|off`、`--cli-config <path>`、`--cli-token <token>`、`--cli-token-file <path>`、`--cli-remote`（bool）。
  - 环境变量：`DINGDONG_CLI`（`1/0/true/false/on/off`）、`DINGDONG_CLI_REMOTE`（`1/0`）、`DINGDONG_CLI_TOKEN`、`DINGDONG_CLI_CONFIG`
    （另兼容 `DINGDONG_CLI_TOKEN_FILE`）。
  - 配置文件：`--cli-config` / `DINGDONG_CLI_CONFIG` / 默认 `<os.UserConfigDir()>/dingdong/pipeline-range/cli.yaml`；
    缺失则用默认值，不自动创建。YAML（camelCase，建议权限 `0600`）：
    ```yaml
    version: 1
    enabled: true        # 缺省按构建环境
    remoteEnabled: false
    remoteToken: ""
    ```
- **校验**：effective `remoteEnabled=true` 且 token 去空白后长度 <16 → stderr 打印错误并 exit 2；显式 `--cli-remote`
  但无有效 token 同样 exit 2；`remoteEnabled=false` 时忽略 token。
- **访问策略（按顺序）**：
  1. 控制面关闭 → HTTP 403 `{"ok":false,"error":{"code":"cli_disabled","message":"..."}}`（`/mcp` 同样 403 且消息含 `cli_disabled`）。
  2. 任何带非空 `Origin` 头的请求 → 403 `origin_forbidden`；不下发 `*` CORS。
  3. 用 `r.RemoteAddr`（`net.SplitHostPort` + `net.ParseIP(host).IsLoopback()`，不看 `X-Forwarded-For`）判断回环：放行免 token。
  4. 非回环：要求 `remoteEnabled && token 有效`；缺 `Authorization` 头 → 401 `unauthorized`；token 错误（`crypto/subtle.ConstantTimeCompare`）
     或未开启远程 → 403 `forbidden`；正确格式 `Authorization: Bearer <token>` 放行。
  5. 审计日志：每次控制面调用（含鉴权拒绝）经 `log.Printf` 记录 `[cli-audit] command=... source=local|<remote ip> ok=true|false errorCode=... durationMs=...`，
     **不记录 args/body/token**。
- **不受影响**：`/api/lab/health`、S1–S14 业务端点、既有管理 REST（`/api/lab/meta|tools|records*`）与 Web 控制台。
  Web 控制台样例改用 `GET /api/lab/sample`，避免浏览器带 `Origin` 调用 `/mcp`。

## 1.2 CLI 控制面端点

### `GET /cli/v1/status`
- 成功 200：
  ```json
  {"ok":true,"result":{"name":"dingdong-pipeline-range","version":"0.3.0","profile":"dev","cliEnabled":true,
   "commands":["info","sample","send","records","record","records_reset","logs"]}}
  ```
- `profile` 为 `dev|prod`。

### `POST /cli/v1/invoke`
- 请求体：`{"command":"<7 工具之一>","args":{...}}`（`args` 缺省 `{}`）。
- 成功 200：`{"ok":true,"result":<工具结果>}`（与 `/mcp` `tools/call` 的 `structuredContent` 同语义）。
- 未知命令 404：`{"ok":false,"error":{"code":"unknown_command","message":"..."}}`。
- 参数/执行错误 400 / 422：`{"ok":false,"error":{"code":"bad_request"|"command_failed","message":"..."}}`
  （工具参数校验错误映射 `400 bad_request`；其余工具执行错误映射 `422 command_failed`）。
- 方法不符 405 `method_not_allowed`；未知子路径 404 `not_found`。

## 2. REST 管理接口

| 方法 | 路径 | 查询参数 | 对应工具 |
|---|---|---|---|
| GET | `/api/lab/health` | — | 存活探针 `{ok, name, version}` |
| GET | `/api/lab/meta` | `scenario` | `info` |
| GET | `/api/lab/tools` | — | 返回 7 个工具的 JSON Schema 列表 |
| GET | `/api/lab/sample` | `scenario`, `algorithm`, `encoding`, `order`, `variant`, `codec`, `message` | `sample`（Web 控制台使用） |
| GET | `/api/lab/records` | `scenario`, `limit`, `since_id`, `validation_ok`, `wait_ms` | `records` |
| GET | `/api/lab/records/{id}` | — | `record` |
| POST | `/api/lab/records/reset` | — | `records_reset` |
| GET | `/cli/v1/status` | — | 控制面状态（受开关/鉴权保护） |
| POST | `/cli/v1/invoke` | — | 控制面通用工具调用（受开关/鉴权保护） |
| POST | `/mcp` | — | MCP Streamable HTTP（JSON-RPC 2.0，受开关/鉴权保护） |

> REST 查询字符串中的 `limit` / `wait_ms` / `since_seq` 会被转换为整数，`validation_ok` 转换为布尔值，
> 与 MCP JSON 入参行为完全一致。

## 3. MCP Streamable HTTP（`/mcp`）

- **协议版本**：`2025-06-18`，单端点 `POST /mcp`，请求与响应均为 `application/json`（JSON-RPC 2.0）。
- **启用与鉴权**：与 `/cli/v1/*` 共用同一中间件（`cli_disabled` / `origin_forbidden` / `unauthorized` / `forbidden` 状态码与错误体），
  原有 JSON-RPC 协议保持不变；非回环请求需 `Authorization: Bearer <token>`。
- **生命周期**：`initialize` → 客户端发送 `notifications/initialized`（服务端返回 `202 Accepted` 空体）→ `tools/list` / `tools/call`。
- **工具调用返回**：
  ```json
  {
    "jsonrpc": "2.0",
    "id": 1,
    "result": {
      "content": [{"type": "text", "text": "{...JSON 字符串...}"}],
      "structuredContent": { "...": "结构化结果（失败时为 {error:{code,message}}）" },
      "isError": false
    }
  }
  ```
- 未知方法返回 JSON-RPC `-32601`；未知工具在 `tools/call` 中返回 `isError: true` 且 `error.code="unknown_tool"`，连接不断开。

### 客户端 `mcp.json`

```json
{
  "mcpServers": {
    "dingdong-pipeline-range": {
      "url": "http://127.0.0.1:18090/mcp"
    }
  }
}
```

## 3.5 CLI 客户端契约

- **传输**：7 个工具子命令调用 `POST /cli/v1/invoke`（命令名同工具名），不再直接 POST `/mcp`；成功输出工具结果 JSON。
- **全局参数**：`--endpoint/-e`、`--pretty`、`--token`、`--token-file`、`--timeout-ms`（默认 15000；
  `send` 子命令的 `--timeout-ms` 仍保留为工具 `timeout_ms` 语义）。
- **客户端环境变量**：endpoint `DINGDONG_CLI_ENDPOINT`（兼容回退 `DINGDONG_LAB_ENDPOINT`）；
  token `DINGDONG_CLI_TOKEN` / `DINGDONG_CLI_TOKEN_FILE`；token 优先级 flag > env > none。
- **输出约定**：成功 stdout 单个 JSON（`--pretty` 对工具子命令输出人类摘要，其余控制面命令输出缩进 JSON）；
  失败 stderr `{"ok":false,"error":{"code":"...","message":"..."}}`；token 不写入日志、URL、输出。
- **退出码**：`0` 成功；`1` 服务端或命令执行失败（`command_failed` 等）；`2` 参数错误/未知命令
  （含 `bad_request`、`unknown_command`、`invalid_flags`/`invalid_args`）；`3` 鉴权或远程拒绝（HTTP 401/403，包括
  `unauthorized`/`forbidden`/`cli_disabled`/`origin_forbidden`）；`4` 连接失败或超时（`connection_failed`/`timeout`）。
- **新增子命令**：
  - `doctor`：输出 JSON 自检（`endpoint`、`endpointSource`、`tokenSource`、`tokenConfigured`、`connectivity`、`auth`、
    `name`、`version`、`profile`、`cliEnabled`、`commands`），按上述退出码返回（连通性失败 4、鉴权/禁用 3）。
  - `status`：调用 `GET /cli/v1/status` 并输出其 `result`。
  - `invoke <command> [--args '<json>' | --args @file | --args -]`：通用 escape hatch，参数缺省 `{}`。
  - `token`：离线生成 32 字节随机数 base64url（无填充，43 字符）token，输出 `{"ok":true,"token":"..."}`。

## 4. 7 个工具契约（MCP 与 CLI 1:1）

### 4.1 `info`
- **入参**：`scenario?: string`（如 `s1`）。
- **返回**：`{name, version, base_url, mcp_url, notice, uptime_seconds, endpoints[], scenarios[], keys, limits}`。
- **CLI**：`dingdong-pipeline-range info [--scenario s1]`

### 4.2 `sample`
- **入参**：`scenario`（必填，`s1`–`s14`）、`algorithm?`、`encoding?`(`base64`|`hex`)、`order?`(`c1c3c2`|`c1c2c3`)、`variant?`、`codec?`、`message?`。
- **返回**：`{scenario, variant, request: {method, path, query?, headers, body, body_encoding}, expected, plaintext, notes}`。
  - `request.body_encoding` 为 `text` 或 `base64`（二进制压缩体如 gzip/zstd 使用 `base64`）。
  - `expected` 含 `status`、`validation_ok`、`wire_body_sha256`（发出文本字节的 SHA-256）等断言字段。
- **CLI**：`dingdong-pipeline-range sample --scenario s2 --algorithm aes-256-gcm --encoding hex`

### 4.3 `send`
- **入参**：`method`（必填）、`path`（必填，仅允许 `/api/lab/*` 相对路径，可带 `?query`）、`query?`、`headers?`、
  `body?`、`body_encoding?`(`text`|`base64`)、`proxy_url?`、`follow_redirects?`(默认 false)、`timeout_ms?`(默认 10000，最大 30000)。
- **返回**：`{status, headers, body, body_encoding, record_id, duration_ms, hops[]}`。
- **安全限制**：
  - `path` 禁止绝对 URL、协议相对 `//`、userinfo、反斜杠与 `..` 穿越；禁止访问管理路径以外的外站。
  - `proxy_url` 仅允许 `http://127.0.0.1[:port]` / `http://localhost[:port]` / `http://[::1][:port]`。
  - `follow_redirects=true` 时最多 6 跳，每一跳重新校验必须是回环地址且路径以 `/api/lab/` 开头，否则中止。
- **CLI**：
  ```bash
  dingdong-pipeline-range send --method POST --path /api/lab/secret/settlement \
    --header 'Content-Type: text/plain' --body '<密文>' --proxy http://127.0.0.1:8080
  ```

### 4.4 `records`
- **入参**：`scenario?`、`limit?`(默认 20，1–200)、`since_id?`、`validation_ok?`(bool)、`wait_ms?`(0–30000)。
- **返回**：`{records[], count, timed_out, latest_seq}`。
  - 列表项不含大体积 base64 字段（`request_body_base64` / `response_body_base64` 省略），含 1 KiB hex 预览。
  - `since_id` 提供时仅返回 `seq` 更大的记录；`wait_ms > 0` 且无匹配记录时阻塞至有匹配记录或超时（`timed_out: true`）。
- **CLI**：`dingdong-pipeline-range records --scenario s1 --validation-ok true --wait-ms 5000`

### 4.5 `record`
- **入参**：`id`（必填，如 `rec-000001`）。
- **返回**：完整记录（全量请求/响应头、`request_body_base64`、`response_body_base64`、64 KiB 预览、
  `request_body_utf8`、`response_body_utf8`、完整 `validation`）。不存在返回 `404 record_not_found`。
- **CLI**：`dingdong-pipeline-range record rec-000001`（或 `--id rec-000001`）

### 4.6 `records_reset`
- **入参**：无。
- **返回**：`{ok: true, cleared: n}`。
- **CLI**：`dingdong-pipeline-range records_reset`

### 4.7 `logs`
- **入参**：`level?`(`debug`|`info`|`warn`|`error`，过滤该级别及以上)、`scenario?`、`record_id?`、
  `limit?`(默认 50，1–500)、`since_seq?`、`wait_ms?`(0–30000)。
- **返回**：`{logs[], count, timed_out, latest_seq}`。
  - 事件类型：`startup`、`http_inbound`、`scenario_ok`、`scenario_failed`、`redirect`、`records_reset`、`tool_call`、`security_warning`、`panic_recovered`。
  - `tool_call` 审计摘要仅记录 `scenario/method/path/id/proxy_url/wait_ms` 等元数据，**不记录完整请求体或密钥**。
- **CLI**：`dingdong-pipeline-range logs --scenario s1 --level warn --limit 50`

## 5. 常见错误码

| code | HTTP | 含义 |
|---|---|---|
| `invalid_params` / `invalid_flags` / `invalid_args` / `bad_request` | 400 / CLI 2 | 参数缺失、越界或类型错误 |
| `unknown_command` / `unknown_tool` | 404 / CLI 2 | 控制面命令或 MCP 工具名不存在 |
| `command_failed` | 422 / CLI 1 | 控制面命令执行失败（含 `record_not_found`、`upstream_error` 等工具错误的封装码） |
| `cli_disabled` | 403 / CLI 3 | 控制面未启用（prod 默认关闭） |
| `origin_forbidden` | 403 / CLI 3 | 控制面请求携带非空 `Origin` 头 |
| `unauthorized` | 401 / CLI 3 | 非回环请求缺少 `Authorization` 头 |
| `forbidden` | 403 / CLI 3 | 非回环请求 token 错误或未开启 `remoteEnabled` |
| `unknown_scenario` / `unknown_algorithm` / `unknown_scheme` | 400 / 404 | 场景、对称算法或信封方案不存在 |
| `decrypt_failed` / `invalid_encoding` / `invalid_payload` | 400 | 密文解码/解密失败或明文业务校验不通过 |
| `plaintext_too_long` | 400 | 超出 RSA（245/214/190 B）或 SM2（1024 B）明文上限 |
| `body_too_large` | 413 | 请求体超过 1 MiB |
| `ssrf_blocked` / `redirect_blocked` | 400 | `send` 路径、代理或重定向目标越界 |
| `record_not_found` / `not_found` | 404 | 记录或路由不存在 |
| `body_too_large` / `upstream_error` / `timeout` | 502 / 504 | `send` 上游连接失败或超时 |
| `internal_error` | 500 | 未预期异常（已被 `recoverMiddleware` 拦截，进程不崩溃） |
