# 场景配置与验证配方（S1–S14）

## 1. S1 核心闭环手把手配置

目标：让叮咚代理把 `POST http://127.0.0.1:18090/api/lab/secret/settlement` 的请求与响应密文，在历史中显示为明文，并支持拦截改包。

### 1.1 准备公开参数（S1 卡片可一键复制）

| 参数 | 值 |
|---|---|
| 算法 | `aes-128-cbc` |
| Key（hex） | `30313233343536373839616263646566` |
| IV（hex） | `31323334353637383930616263646566` |
| Key / IV 编码 | `hex` |
| 输入编码 / 输出编码 | `base64` / `raw` |

### 1.2 在叮咚中创建流水线图

1. **请求展示解密图**（方向：`request`，钩子：`postReceive` 或 `preDisplay`）：
   - 添加节点 `decrypt`：
     - `algorithm`: `aes-128-cbc`
     - `key`: `30313233343536373839616263646566`，`keyEncoding`: `hex`
     - `iv`: `31323334353637383930616263646566`，`ivEncoding`: `hex`
     - `inputEncoding`: `base64`，`outputEncoding`: `raw`
2. **响应展示解密图**（方向：`response`，钩子：`preDisplay`）：
   - 节点 1 `extract`：来源 `header`，字段 `X-Enc-Key`，保存为 `k`。
   - 节点 2 `extract`：来源 `header`，字段 `X-Enc-Iv`，保存为 `iv`。
   - 节点 3 `decrypt`：`algorithm=aes-128-cbc`，`key={{k}}`，`iv={{iv}}`，`keyEncoding=hex`，`ivEncoding=hex`，`inputEncoding=base64`，`outputEncoding=raw`。
3. **拦截改包重加密图**：
   - 请求 `preSend`：`encrypt`（参数同请求展示图，方向为明文 `raw` → `base64` 密文）。
   - 响应 `preSend`：`encrypt`（key/iv 使用 `{{k}}` / `{{iv}}` 或固定 hex，`raw` → `base64`）。

### 1.3 验证三种状态

1. **未配流水线直连**：在 S1 卡片选择「合法密文请求」点击「发送样例请求」，再切换「明文对照 (400)」发送一次。
   - 前者 200，后者 400 `decrypt_failed` —— 证明靶场确实强制校验密文。
2. **开启代理、未改包放行**：通过叮咚发送合法密文请求。
   - 叮咚历史中请求与响应均显示明文 JSON。
   - 靶场检查台 `rec-xxx` 的请求 `body_sha256` 与叮咚发出的密文体 SHA-256 **完全一致**。
3. **拦截改包放行**：在叮咚拦截队列中把 `"amount":128` 改为 `"amount":256` 后放行。
   - 靶场检查台详情的 `validation.decrypted_text` 显示 `"amount":256`。
   - 客户端收到的响应解密后包含 `"settled_amount":256`。

## 2. S2–S14 速查配方

| 场景 | 叮咚配置要点 | 通过标准 |
|---|---|---|
| **S2 对称矩阵** | 对 7 种算法分别配置展示 `decrypt` + `preSend` `encrypt`；GCM 用 12B nonce `nonce1234567`；SM4-ECB 无需 IV | 各算法均回显修改后的 `echo`；错 IV 触发 fail-open 且线上字节不变 |
| **S3 RSA / SM2** | 用 `/api/lab/meta` 中 RSA 公钥加密请求、私钥解响应；SM2 分别测 `c1c3c2` / `c1c2c3` 与 hex / base64 密钥 | 各变体 200；超长明文 400 `plaintext_too_long`；空明文整图 fail-open |
| **S4 摘要与派生** | `digest/display` 用 `hash`（不填 `saveAs`）自哈希；`derived` 用 `hash(header X-Key-Seed, sha256, hex, saveAs=k)` → `decrypt(aes-256-cbc, key={{k}})` | 展示体变为摘要或派生明文，线上响应字节保持原文 |
| **S5 编解码与顺序** | `/codec/{codec}` 配 `decode`/`encode`；`/layered` 配 `postReceive(decode base64url) → preDisplay(decrypt) → decode(base64)`（同一钩子全局只能启用一张图，多层封装放进一张启用图的节点拓扑） | 11 种 codec 全通过；三层封装仅在正确钩子与拓扑顺序下解开 |
| **S11 分支与改写** | `flow/route` 配 switch 分支 + change 改写 `body.kind`；`flow/template` 配 textTemplate 落正文 `dd-template:{{var}}`；`flow/range` 配 range 0..10→0..100；`flow/response` 配 httpResponse 改写状态/头/正文 | 命中分支 port 与改写内容经服务端回显一致；未渲染/未映射返回 400 标记错误 |
| **S12 序列与解析** | 卡片变体按钮覆盖 6 个端点：数组往返（`seq/split-join` 配 split(array) → join(array)）、JSON、XML、YAML、CSV（`parse/{json,xml,yaml,csv}` 按各格式节点校验）、HTML 提取（`parse/html` 用 html 节点提取 `li.item` / `a#link`） | count/items_sha256 与加工一致；各解析产物 200；格式错误 400 |
| **S13 函数与 IO** | `fn/echo` 用 function 包 `dd-fn:` 前缀；`net/callback?code=201/404` 用 httpRequest 验证 2xx/非 2xx 端口与 saveAs/extractPointer；`exec/echo` 用 exec + change 标记头；`file/roundtrip` 用 fileRead 读固定临时文件素材 | 四端点 200；未启用节点时 400 标记错误；副作用行为与本机证据一致 |
| **S14 混合信封与异构双向** | **混合信封**（默认变体）：请求头 `X-Wrapped-Key` 持有 RSA-OAEP-SHA256 包裹的 16B AES 密钥、正文 AES-128-CBC；展示解密可复刻示例 9B —— 对 `headers.x-wrapped-key` 用 RSA-OAEP-SHA256 私钥解出 `k`，再用 AES-128-CBC（key `{{k}}`、iv `1234567890abcdef`、输入 base64）解 `body_text`。**同端点对称→非对称**（`mixed` 变体）：请求 AES-128-CBC 固定密钥密文，响应按 `scheme`（默认 `rsa-pkcs1`，可选 RSA-OAEP / SM2）与 `enc`（base64/hex）加密；用示例 5 的请求 AES 解密 + 响应 RSA/SM2 解密节点即可 | 混合信封外层 `format=hybrid-envelope-v1`，解出响应明文含 `echo` 回显请求；mixed 响应头 `X-Lab-Request-Algorithm=aes-128-cbc` 且 `X-Lab-Response-Scheme` 与所选方案一致；检查台 `validation.ok=true` 且记录请求明文；非法密文/缺头/超长均结构化 4xx |
| **S6 字段定位** | 分别用 `jsonPointer`(`auth.grant`)、`formField`(`grant`)、`header`(`X-Grant`)、`urlQuery`(`token`) 定位；另建图尝试写 `Host` | 四类载体解出 `grant-ok-2026`；写 `Host` 被拒且整图原样放行 |
| **S7 变量与模板** | 五端点分别用 `extract` 的 json/form/query/body/header 来源；`fragmented` 用 `extract`×2 + `template({{p1}}{{p2}})` | 解出 `*-source-ok` 与 `fragmented-key-ok`；未定义变量 fail-open |
| **S8 Go 脚本** | `sign` 用 `goScript` 计算反转 SHA-256 写 `X-Custom-Sign`；`obfuscate` 做 XOR+hex；`setvar` 解析 token 并 `setVars` | 三端点通过；脚本报错/超时 fail-open，服务端字节未被半改 |
| **S9 失败对照** | 对 `/fail/*` 套用 S1 响应解密图；对 `/plain/json` 测试总开关关闭、图禁用、方向不匹配 | 失败端点原样显示并放行；明文对照组始终 200 不误伤 |
| **S10 重放与重定向** | 重放编辑器填明文 + 请求 `preSend` `encrypt`；请求 `/redirect?to=/api/lab/whoami&hops=2`；图中加 `debug(listenLive=true)` | 重放密文到达且展示明文；重定向链产生 4 条记录；实时调试事件到达 |

各端点完整参数请见实验台对应卡片或仓库 `doc/ai/scenarios-and-keys.md`。

## 3. 检查台字段判读

| 字段 | 含义 | 核验要点 |
|---|---|---|
| `body_bytes` / `body_sha256` | 靶场收到的**线上真实请求体**字节数与 SHA-256 | 未改包放行时，必须与叮咚发出的密文字节 SHA-256 完全一致 |
| `validation.decrypted_text` | 靶场业务处理器解出的**请求明文** | 拦截改包重加密后，此处应显示修改后的新明文 |
| `validation.ok` / `code` | 服务端业务校验结论 | 失败对照组（S9）预期为 `false`，且响应为结构化 4xx JSON |
| `status` / `response_bytes` / `response_body_sha256` | 靶场最终写出的 HTTP 状态码、响应字节数与 SHA-256 | 响应先完整入库再写出，302 重定向链每一跳均单独记录 |
