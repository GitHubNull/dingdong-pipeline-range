# API / MCP / CLI 契约参考

所有接口字段统一 `snake_case`。MCP、CLI、REST 管理接口与 Web 控制台共享 `tools.Service` 与同一份内存存储。

## 1. 通用约定

- **Base URL**：`http://127.0.0.1:18090`（可用 `--port` 修改；CLI 用 `--endpoint` 或 `DINGDONG_LAB_ENDPOINT` 指定）。
- **请求体上限**：`1 MiB = 1,048,576` 字节，超过返回 `413 body_too_large`。
- **错误格式**（HTTP 4xx/5xx 与工具错误 `structuredContent.error` 同构）：
  ```json
  {"ok": false, "error": {"code": "decrypt_failed", "message": "…", "expected_sign": "…"}}
  ```
- **业务诊断响应头**（所有 `/api/lab/*` 业务响应携带）：
  - `X-Lab-Record-Id`：如 `rec-000001`，与检查台记录一一对应。
  - `X-Lab-Scenario`：场景号（如 `s1`；未匹配路径为 `unknown`）。
  - `X-Lab-Request-Sha256`：靶场收到的原始请求体字节 SHA-256（小写 hex）。
  - `X-Lab-Request-Bytes`：原始请求体字节数。

## 2. REST 管理接口

| 方法 | 路径 | 查询参数 | 对应工具 |
|---|---|---|---|
| GET | `/api/lab/health` | — | 存活探针 `{ok, name, version}` |
| GET | `/api/lab/meta` | `scenario` | `info` |
| GET | `/api/lab/tools` | — | 返回 7 个工具的 JSON Schema 列表 |
| GET | `/api/lab/records` | `scenario`, `limit`, `since_id`, `validation_ok`, `wait_ms` | `records` |
| GET | `/api/lab/records/{id}` | — | `record` |
| POST | `/api/lab/records/reset` | — | `records_reset` |
| POST | `/mcp` | — | MCP Streamable HTTP（JSON-RPC 2.0） |

> REST 查询字符串中的 `limit` / `wait_ms` / `since_seq` 会被转换为整数，`validation_ok` 转换为布尔值，
> 与 MCP JSON 入参行为完全一致。

## 3. MCP Streamable HTTP（`/mcp`）

- **协议版本**：`2025-06-18`，单端点 `POST /mcp`，请求与响应均为 `application/json`（JSON-RPC 2.0）。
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
| `invalid_params` / `invalid_flags` | 400 / CLI 2 | 参数缺失、越界或类型错误 |
| `unknown_scenario` / `unknown_algorithm` / `unknown_scheme` | 400 / 404 | 场景、对称算法或信封方案不存在 |
| `decrypt_failed` / `invalid_encoding` / `invalid_payload` | 400 | 密文解码/解密失败或明文业务校验不通过 |
| `plaintext_too_long` | 400 | 超出 RSA（245/214/190 B）或 SM2（1024 B）明文上限 |
| `body_too_large` | 413 | 请求体超过 1 MiB |
| `ssrf_blocked` / `redirect_blocked` | 400 | `send` 路径、代理或重定向目标越界 |
| `record_not_found` / `not_found` | 404 | 记录或路由不存在 |
| `body_too_large` / `upstream_error` / `timeout` | 502 / 504 | `send` 上游连接失败或超时 |
| `internal_error` | 500 | 未预期异常（已被 `recoverMiddleware` 拦截，进程不崩溃） |
