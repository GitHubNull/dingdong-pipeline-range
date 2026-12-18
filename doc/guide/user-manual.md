# 叮咚流水线靶场 · 使用手册

## 1. 这是什么

叮咚流水线靶场（Dingdong Pipeline Range）是一个**仅在本机运行**的 HTTP 应用层报文安全靶场，
专门用来端到端验证叮咚（Dingdong）代理「流水线」的每一项能力：

- **展示副本解密可改**：历史记录与拦截编辑器中看到明文 JSON。
- **线上副本密文直通**：未改包放行时，靶场收到的字节与客户端发出的密文逐字节一致（SHA-256 相同）。
- **拦截改包自动重加密**：修改明文放行后，由 `preSend` 重新加密发回靶场，靶场能解出修改后的新明文。
- **失败原子放行（Fail-Open）**：流水线节点出错时整图放弃，原始报文不受半改影响。

覆盖 **S1–S10 共 10 组场景、27 个业务端点**：11 种编解码、7 种对称算法、RSA 三种填充 + 国密 SM2 两种顺序、
4 种摘要、5 类字段定位、5 种变量提取来源 + 模板组合、Go 自定义脚本、失败对照组、重放与重定向链。

> **安全提示**：所有内置密钥均为公开常量，仅监听 `127.0.0.1`；记录保存在内存中，重启即清空，不落盘、不联网。
> 请勿将服务暴露到公网，详见根目录 [DISCLAIMER.md](../../DISCLAIMER.md)。

## 2. 启动与界面导览

### 2.1 启动方式

**方式 A：下载/使用已构建的单二进制（零依赖）**

```bash
# Linux / macOS
./dingdong-pipeline-range

# Windows PowerShell
.\dingdong-pipeline-range.exe
```

**方式 B：从源码构建**

```bash
./scripts/build.sh
./tmp/build/dingdong-pipeline-range
```

常用启动参数：

```bash
./dingdong-pipeline-range serve --host 127.0.0.1 --port 18090 --record-capacity 200 --log-capacity 2000
```

启动后打开浏览器访问 **<http://127.0.0.1:18090/>**。

### 2.2 三大页面

1. **实验台（Lab）**
   - 左侧为 S1–S10 场景导航（支持按名称/能力标签搜索），右侧为场景卡片。
   - 每张卡片包含：业务端点、公开测试参数（逐项一键复制、「完整密钥材料」弹窗可下载 JSON）、
     变体选择（如算法、编码、子端点）、**发送样例请求 / 预览样例 / 检查台记录**，以及「叮咚侧建议配置」和「你会看到什么」。
2. **检查台（Inspector）**
   - 每 2.5 秒自动刷新（可用开关关闭），支持关键字搜索（记录 ID / 路径 / 摘要 / 明文）、场景过滤、校验结论过滤与一键重置。
   - 表格同时展示请求体与响应体的 **SHA-256 摘要、字节数、校验结论与解出明文摘要**。
   - 点击任意一行打开 **960px 双栏详情弹窗**：查看全量请求头/响应头、UTF-8 与 HEX 报文预览、复制明文/摘要、导出完整 JSON。
3. **MCP / CLI 接入（Access）**
   - 提供 MCP 端点地址与 `mcp.json` 一键复制、7 个 CLI 子命令速查、REST 路由表与运行时 `/api/lab/meta` 原始 JSON 下载。

顶栏右侧的 **中 / EN** 可随时切换界面语言。

## 3. S1 核心闭环手把手配置

目标：让叮咚代理把 `POST http://127.0.0.1:18090/api/lab/secret/settlement` 的请求与响应密文，在历史中显示为明文，并支持拦截改包。

### 3.1 准备公开参数（S1 卡片可一键复制）

| 参数 | 值 |
|---|---|
| 算法 | `aes-128-cbc` |
| Key（hex） | `30313233343536373839616263646566` |
| IV（hex） | `31323334353637383930616263646566` |
| Key / IV 编码 | `hex` |
| 输入编码 / 输出编码 | `base64` / `raw` |

### 3.2 在叮咚中创建流水线图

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

### 3.3 验证三种状态

1. **未配流水线直连**：在 S1 卡片选择「合法密文请求」点击「发送样例请求」，再切换「明文对照 (400)」发送一次。
   - 前者 200，后者 400 `decrypt_failed` —— 证明靶场确实强制校验密文。
2. **开启代理、未改包放行**：通过叮咚发送合法密文请求。
   - 叮咚历史中请求与响应均显示明文 JSON。
   - 靶场检查台 `rec-xxx` 的请求 `body_sha256` 与叮咚发出的密文体 SHA-256 **完全一致**。
3. **拦截改包放行**：在叮咚拦截队列中把 `"amount":128` 改为 `"amount":256` 后放行。
   - 靶场检查台详情的 `validation.decrypted_text` 显示 `"amount":256`。
   - 客户端收到的响应解密后包含 `"settled_amount":256`。

## 4. S2–S10 速查配方

| 场景 | 叮咚配置要点 | 通过标准 |
|---|---|---|
| **S2 对称矩阵** | 对 7 种算法分别配置展示 `decrypt` + `preSend` `encrypt`；GCM 用 12B nonce `nonce1234567`；SM4-ECB 无需 IV | 各算法均回显修改后的 `echo`；错 IV 触发 fail-open 且线上字节不变 |
| **S3 RSA / SM2** | 用 `/api/lab/meta` 中 RSA 公钥加密请求、私钥解响应；SM2 分别测 `c1c3c2` / `c1c2c3` 与 hex / base64 密钥 | 各变体 200；超长明文 400 `plaintext_too_long`；空明文整图 fail-open |
| **S4 摘要与派生** | `digest/display` 用 `hash`（不填 `saveAs`）自哈希；`derived` 用 `hash(header X-Key-Seed, sha256, hex, saveAs=k)` → `decrypt(aes-256-cbc, key={{k}})` | 展示体变为摘要或派生明文，线上响应字节保持原文 |
| **S5 编解码与顺序** | `/codec/{codec}` 配 `decode`/`encode`；`/layered` 配 `postReceive(decode base64url) → preDisplay(decrypt) → decode(base64)` | 11 种 codec 全通过；三层封装仅在正确钩子与拓扑顺序下解开 |
| **S6 字段定位** | 分别用 `jsonPointer`(`auth.grant`)、`formField`(`grant`)、`header`(`X-Grant`)、`urlQuery`(`token`) 定位；另建图尝试写 `Host` | 四类载体解出 `grant-ok-2026`；写 `Host` 被拒且整图原样放行 |
| **S7 变量与模板** | 五端点分别用 `extract` 的 json/form/query/body/header 来源；`fragmented` 用 `extract`×2 + `template({{p1}}{{p2}})` | 解出 `*-source-ok` 与 `fragmented-key-ok`；未定义变量 fail-open |
| **S8 Go 脚本** | `sign` 用 `goScript` 计算反转 SHA-256 写 `X-Custom-Sign`；`obfuscate` 做 XOR+hex；`setvar` 解析 token 并 `setVars` | 三端点通过；脚本报错/超时 fail-open，服务端字节未被半改 |
| **S9 失败对照** | 对 `/fail/*` 套用 S1 响应解密图；对 `/plain/json` 测试总开关关闭、图禁用、方向不匹配 | 失败端点原样显示并放行；明文对照组始终 200 不误伤 |
| **S10 重放与重定向** | 重放编辑器填明文 + 请求 `preSend` `encrypt`；请求 `/redirect?to=/api/lab/whoami&hops=2`；图中加 `debug(listenLive=true)` | 重放密文到达且展示明文；重定向链产生 4 条记录；实时调试事件到达 |

各端点完整参数请见 [AI 场景与密钥参考](../ai/scenarios-and-keys.md) 或实验台对应卡片。

## 5. CLI 与 AI 代理（MCP）使用

### 5.1 CLI 无浏览器端到端验证

确保靶场已启动，另开终端执行：

```bash
BIN=./tmp/build/dingdong-pipeline-range

$BIN records_reset
$BIN sample --scenario s1 > /tmp/s1-sample.json
# 提取样例密文并发送（也可加 --proxy http://127.0.0.1:8080 经叮咚代理）
BODY=$(python3 -c 'import json;print(json.load(open("/tmp/s1-sample.json"))["request"]["body"])')
$BIN send --method POST --path /api/lab/secret/settlement --header 'Content-Type: text/plain' --body "$BODY"
$BIN records --scenario s1 --wait-ms 5000 --pretty
$BIN record rec-000001 --pretty
$BIN logs --scenario s1 --level info --pretty
```

所有子命令默认输出机器可读 JSON，失败时退出码非零。完整参数见接入页或 [API/MCP 契约](../ai/api-and-mcp-contract.md)。

### 5.2 接入支持 MCP 的 AI 客户端

在客户端的 `mcp.json` 中加入：

```json
{
  "mcpServers": {
    "dingdong-pipeline-range": {
      "url": "http://127.0.0.1:18090/mcp"
    }
  }
}
```

之后可直接对 AI 说：「用叮咚流水线靶场跑一遍 S1 核心闭环：先重置记录，取样例经 `127.0.0.1:8080` 代理发送，
长轮询读取检查台记录，核对线上 SHA-256 与服务端解出的明文，最后查看 warn 日志。」

## 6. 常见问题（FAQ）

- **端口被占用怎么办？** 使用 `--port 18091` 启动，并在 CLI 加 `--endpoint http://127.0.0.1:18091`（或设置 `DINGDONG_LAB_ENDPOINT`）。
- **为什么检查台是空的？** 检查台只记录 `/api/lab/*` 业务请求；管理接口（如查看记录本身）不会计入业务记录。
- **导出的 JSON 会保存在哪里？** 仅当您点击「导出 JSON」或手动重定向 CLI 输出时才会写入您指定的位置；服务本身永不落盘。
