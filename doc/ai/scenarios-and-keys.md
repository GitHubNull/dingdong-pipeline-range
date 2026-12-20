# 场景（S1–S14）与公开测试密钥参考

## 1. 规范公开测试密钥（`crypto/keys.go`）

> 以下全部为公开常量，仅限本机测试。运行时亦可通过 `GET /api/lab/meta` 或 `info` 工具完整获取（含 RSA PEM/DER 与 SM2 hex/base64）。

| 用途 | 常量名 | 值 |
|---|---|---|
| AES-128 / SM4 Key (UTF-8) | `Key128ASCII` | `0123456789abcdef`（16 B） |
| AES-128 / SM4 Key (Hex) | `Key128Hex` | `30313233343536373839616263646566` |
| AES-192 Key (UTF-8) | `Key192ASCII` | `0123456789abcdef01234567`（24 B） |
| AES-256 Key (UTF-8) | `Key256ASCII` | `0123456789abcdef0123456789abcdef`（32 B） |
| CBC IV (UTF-8) | `IVASCII` | `1234567890abcdef`（16 B） |
| CBC IV (Hex) | `IV16Hex` | `31323334353637383930616263646566` |
| AES-GCM Nonce | `GCMNonce` | `nonce1234567`（12 B；密文 = `ciphertext ‖ 16B tag`） |
| 错误 Key / IV 示例 | `WrongKeyHex` / `WrongIVHex` | `6666…6666`（32 个 6）/ `0000…0000`（32 个 0） |
| S4 派生种子 | `DerivedSeed` | `pipeline-lab-seed-2026`（SHA-256 hex 派生 AES-256 key） |
| S8 签名盐 / XOR Key | `SignSalt` / `XORKey` | `pipeline-lab-salt\|` / `lab-xor-key-2026` |
| SM2 公钥 / 私钥 (Hex) | `SM2PubHex` / `SM2PrivHex` | 65 B `04‖X‖Y` 未压缩公钥（130 hex）/ 32 B 私钥（64 hex） |

## 2. 场景总览

| 场景 | 名称 | 覆盖能力 | `sample` 变体参数 |
|---|---|---|---|
| S1 | 响应头密钥 · AES-CBC 双轨核心闭环 | `aes-128-cbc`、base64、`extract(header)`、`{{var}}`、双轨一致 | `variant=plain` 发明文对照(400)；默认合法密文(200) |
| S2 | 对称算法矩阵 | AES-128/192/256-CBC、AES-128/256-GCM、SM4-ECB/CBC | `algorithm=<7 种>`、`encoding=base64\|hex`、`message` |
| S3 | 非对称信封（RSA / SM2） | RSA PKCS#1 / OAEP-SHA1 / OAEP-SHA256、SM2 `c1c3c2`/`c1c2c3` | `algorithm=rsa-pkcs1\|rsa-oaep-sha1\|rsa-oaep-sha256\|sm2`、`order`、`encoding` |
| S4 | 摘要、二进制体与派生密钥 | MD5/SHA1/SHA256/SM3 × hex/base64、二进制 hash、`saveAs` 派生 key | `variant=digest\|binary\|derived` |
| S5 | 编解码矩阵与钩子链顺序 | 11 种 codec、三层封装 `postReceive→preDisplay` 拓扑顺序 | `codec=<11 种>` 或 `variant=layered`、`message` |
| S6 | 字段定位与多载体载荷 | `jsonPointer` / `formField` / `header` / `urlQuery`、Host 写保护 | `variant=json\|form\|header\|query` |
| S7 | 变量提取五来源与模板组合 | `extract` header/json/form/query/body、正则捕获组、`template` | `variant=json\|form\|query\|body\|fragmented` |
| S8 | Go 脚本节点 | `goScript` 改 body / headers、`setVars` 联动、失败 fail-open | `variant=sign\|obfuscate\|setvar` |
| S9 | 失败路径与对照组 | 坏 base64 / 错 key / 缺 key / 错 IV、明文对照 | `variant=plain\|bad-cipher\|wrong-key\|no-key\|wrong-iv` |
| S10 | 重放通道、重定向与 URL/头改写 | 重放 `preSend`、`postReceive→preDisplay`、302 链、`whoami` | `variant=whoami\|redirect` |
| S11 | 分支路由与报文改写 | switch/change/range/textTemplate/httpResponse/timeRange 服务端取证 | `variant=route\|template` |
| S12 | 序列与解析 | split→join 往返、json/xml/yaml/csv 校验、html 提取素材 | `variant=split-join\|json\|xml\|yaml\|csv\|html` |
| S13 | 函数、网络与本地 IO | function dd-fn: 标记、httpRequest 回调、exec 回写、fileRead 素材 | 默认 fn 样例 |
| S14 | 混合信封与同端点对称→非对称 | AES 正文 + RSA-OAEP-SHA256 包裹 AES 密钥、兼容 9B 信封展示解密；同端点请求 AES / 响应 RSA 或 SM2（base64/hex、SM2 两种顺序） | `variant=hybrid\|mixed`（mixed 可配 `algorithm`/`encoding`/`order`） |

## 3. 各场景端点契约

### S1 `POST /api/lab/secret/settlement`
- **请求**：`Content-Type: text/plain`，体为 `base64(AES-128-CBC-PKCS7(JSON))`；
  JSON 须含非空 `order`、正整数 `amount`、字符串 `note`（示例 `{"order":"DD-1001","amount":128,"note":"测试结算"}`）。
- **响应**：200，头 `X-Enc-Key: <Key128Hex>`、`X-Enc-Iv: <IV16Hex>`；
  体为 `base64(AES-128-CBC-PKCS7({"ok":true,"order":…,"settled_amount":…,"note":…,"server_time":…}))`。

### S2 `POST /api/lab/cipher/{algorithm}?enc=base64|hex`
- `algorithm ∈ aes-128-cbc | aes-192-cbc | aes-256-cbc | aes-128-gcm | aes-256-gcm | sm4-ecb | sm4-cbc`。
- 解密任意 UTF-8 文本并回显加密 `{"ok":true,"echo":<明文>,"algorithm":<alg>,"server":"ok"}`；响应头带 `X-Lab-Algorithm`、`X-Lab-Encoding`。

### S3 `POST /api/lab/envelope/{scheme}?enc=base64|hex&order=c1c3c2|c1c2c3`
- `scheme ∈ rsa-pkcs1 | rsa-oaep-sha1 | rsa-oaep-sha256 | sm2`。
- 明文 JSON 示例 `{"nonce":"nonce-20261218","voucher":"V-8801"}`（`nonce` ≥8 字符）。
- 明文上限：PKCS#1 245 B、OAEP-SHA1 214 B、OAEP-SHA256 190 B、SM2 1024 B；SM2 拒绝空明文与畸形密文。

### S4 摘要与派生
- `GET /api/lab/digest/display`：返回 `digest-me-ok`，响应头携带 `X-Expected-{Md5|Sha1|Sha256|Sm3}-{Hex|B64}` 共 8 个对照摘要。
- `GET /api/lab/binary?bytes=512`：返回 `i mod 256` 字节流（1–1,048,576 B），头 `X-Lab-Body-Sha256`。
- `GET /api/lab/derived`：头 `X-Key-Seed: pipeline-lab-seed-2026`，体为 AES-256-CBC（key = `SHA-256(seed)` hex）加密的 JSON。

### S5 编解码与顺序
- `POST /api/lab/codec/{codec}?pad=0|1`：`codec ∈ base64 | base64url | hex | url | html | unicode | gzip | zlib | deflate | brotli | zstd`；
  解码 `dd-codec:<codec>:<message>` 并回显编码结果。
- `POST /api/lab/layered`：三层封装 `base64url(AES-128-CBC(base64(JSON)))`，须按 `postReceive(decode base64url) → preDisplay(decrypt) → decode(base64)` 解开。

### S6 字段定位
- `POST /api/lab/locate/json`（`auth.grant`）、`/form`（`grant`）、`/header?enc=plain|cipher`（`X-Grant`）、`/query?enc=plain|cipher&page=1`（`token`）。

### S7 变量提取
- `POST /api/lab/vars/json`、`/form`、`GET /vars/query?token=…`、`POST /vars/body`、`GET /vars/fragmented`
  （响应头 `X-Key-Part` + `X-Key-Tag: k=<hex>`，经 `{{p1}}{{p2}}` 拼成 `0123456789abcdef`）。

### S8 Go 脚本
- `POST /api/lab/custom/sign`：校验 `X-Custom-Sign: SIG:<reverse(hex(SHA-256("pipeline-lab-salt|" + raw_body)))>`。
- `POST /api/lab/custom/obfuscate`：`hex(XOR(JSON, "lab-xor-key-2026"))` 双向混淆。
- `POST /api/lab/custom/setvar`：脚本解析 `X-Custom-Token` 并 `setVars{key:…}` 供下游解密，目标明文 `setvar-ok-8`。

### S9 失败与对照（全部恒 200）
- `GET /api/lab/fail/bad-cipher`（体 `@@not-valid-base64@@`）、`/wrong-key`（头下发 `6666…`）、
  `/no-key`（无 `X-Enc-Key`）、`/wrong-iv`（头下发全 0 IV）。
- `POST /api/lab/plain/json`：普通明文回显 `{"ok":true,"received":…,"bytes":n}`。

### S10 重放与观测
- 任意方法 `/api/lab/whoami`：回显 `method/path/query/host/headers(小写)/body_sha256/body_bytes`。
- `GET /api/lab/redirect?to=/api/lab/whoami&hops=2`：`to` 必须以 `/api/lab/` 开头，`hops` 0–6；每跳独立记录。

### S11 分支路由与报文改写
- `POST /api/lab/flow/route`：body `{"kind":"a"|"b"|其他}` → `{ok, port: "0"|"1"|"otherwise"}`（服务端视角分支取证）。
- `POST /api/lab/flow/rewrite`：全量回显收到的 `headers(小写)/query/body_text/host`（change 改写取证）。
- `POST /api/lab/flow/template`：正文须 `dd-template:` 前缀，否则 400 `invalid_payload`。
- `POST /api/lab/flow/range`：正文须 0..100 数字，否则 400 `out_of_range` / `invalid_payload`。
- `GET /api/lab/flow/response`：200 + `X-Rewrite-Me: yes` + `dd-response:<RFC3339>` 标记响应（httpResponse 改写目标）。
- `GET /api/lab/flow/time-gate`：`{ok, now, weekday(1..7), hhmm}`（timeRange 窗口构造辅助）。

### S12 序列与解析
- `POST /api/lab/seq/split-join`：JSON 数组（元素仅字符串/数字/布尔）→ `{ok, count, items_sha256}`；非数组或对象元素 400。
- `POST /api/lab/parse/json`：须含非空 `token` 的对象 → 200 + `X-Expected-Token` 头；缺 token 400。
- `POST /api/lab/parse/xml`：须 `<user><name>…</name><tag>…</tag></user>` → `{ok, user:{name, tag:[…]}}`；结构不符 400。
- `POST /api/lab/parse/yaml`：须含非空 `token:` 键 → `{ok, token}`；缺失 400。
- `POST /api/lab/parse/csv`：须 `name,age` 表头 → `{ok, rows, names}`；表头或列数不符 400。
- `GET /api/lab/parse/html`：确定性页面（`li.item` 三条 + `a#link[href]`）供 html 选择器提取。

### S13 函数、网络与本地 IO
- `POST /api/lab/fn/echo`：正文须 `dd-fn:` 前缀 → `{ok, payload}`；缺前缀 400。
- `GET /api/lab/net/callback?code=100..599`：按 `code` 返回状态码与 `{"token":"cb-<code>","code":<code>}`（httpRequest 2xx/非 2xx 与 saveAs/extractPointer 目标）。
- `POST /api/lab/exec/echo`：须 `X-Exec-Marker: dd-exec` 头 → `{ok, body_sha256, marker}`；缺头 400。
- `POST /api/lab/file/roundtrip`：正文须 `dd-file:` 前缀 → `{ok, content}`；素材内容约定 `dd-file:pipeline-io-ok` 先写入固定临时文件后用 fileRead 读取。

### S14 混合信封与同端点对称→非对称
- `POST /api/lab/hybrid/envelope`：
  - **请求**：头 `X-Wrapped-Key` 为 `base64(RSA-OAEP-SHA256(公钥, 16B AES key))`；正文 `base64(AES-128-CBC-PKCS7(key, IVASCII, JSON))`，JSON 须为非空对象（样例 `{"hello":"hybrid","n":1}`）。
  - **响应**：200，`Content-Type: application/json`，头 `X-Lab-Algorithm: aes-128-cbc`、`X-Lab-Scheme: rsa-oaep-sha256`、`X-Lab-Encoding: base64`、`X-Lab-Envelope-Form: hybrid-envelope-v1`；外层 JSON `{ok:true,format:"hybrid-envelope-v1",algorithm,scheme,headers:{"x-wrapped-key":"<b64 RSA-OAEP 包裹的同一 AES key>"},body_text:"<b64 AES-128-CBC 加密的响应明文>",server:"ok"}`。
  - **展示解密（兼容示例 9B）**：`extract` JSON 指针 `headers.x-wrapped-key` → RSA-OAEP-SHA256 私钥解密得 `k`（UTF-8 16B）→ AES-128-CBC（key `{{k}}`，iv `1234567890abcdef`，输入编码 base64）解密 `body_text`。响应明文为 `{"ok":true,"echo":<请求 JSON>,"algorithm":"aes-128-cbc","scheme":"rsa-oaep-sha256","server":"ok"}`。
  - **错误**：缺头 400 `missing_wrapped_key`、头坏 Base64 400 `invalid_wrapped_key`、RSA 解封失败 400 `unwrap_failed`、密钥非 16B 400 `invalid_key`、正文坏/空/截断 400 `decrypt_failed`、非 UTF-8 JSON/非对象/空对象/数组/null 400 `invalid_payload`。
  - **检查台 validation**：`algorithm="aes-128-cbc+rsa-oaep-sha256"`、`decrypted_text` 为请求明文、`body_sha256` 为响应明文 SHA-256。
- `POST /api/lab/mixed/sym-asym?scheme=&enc=&order=`：
  - 查询默认 `scheme=rsa-pkcs1`、`enc=base64`、`order=c1c3c2`；`scheme ∈ rsa-pkcs1 | rsa-oaep-sha1 | rsa-oaep-sha256 | sm2`，`enc ∈ base64 | hex`（同时作用于请求体与响应体），`order ∈ c1c3c2 | c1c2c3`（仅 SM2 生效）。
  - **请求**：固定 `AES-128-CBC-PKCS7(Key128, IVASCII)` 密文（按 `enc` 编码），明文 JSON 须含 `nonce`（≥8 字符）与非空 `voucher`，样例 `{"nonce":"nonce-20261218","voucher":"V-8801"}`。
  - **响应**：200，`Content-Type: text/plain`，头 `X-Lab-Request-Algorithm: aes-128-cbc`、`X-Lab-Response-Scheme: <scheme>`、`X-Lab-Encoding: <enc>`；体为所选非对称方案加密并按 `enc` 编码的 JSON 明文 `{"ok":true,"nonce":…,"voucher":…,"request_algorithm":"aes-128-cbc","response_scheme":"<scheme>","server":"ok"}`（默认 `rsa-pkcs1` / Base64，兼容示例 5 响应解密节点）。
  - **错误**：未知 scheme 404 `unknown_scheme`、非法 encoding/order 400 `invalid_encoding`/`invalid_order`、解密失败 400 `decrypt_failed`、非法明文 400 `invalid_payload`、响应明文超过所选算法上限（如 OAEP-SHA256 190B）400 `plaintext_too_long`。
  - **检查台 validation**：`algorithm="aes-128-cbc-><scheme>"`、`decrypted_text` 为请求明文、`body_sha256` 为响应明文 SHA-256。
