# 自动化接入与 Docker 部署

## 1. CLI 无浏览器端到端验证

> **控制面开关说明（行为变更）**：`dev` 构建（`go run`、`./scripts/dev.sh` 或未注入 profile 的 `go build`）默认开启
> `/cli/v1/*` 与 `/mcp`；`prod` 构建（`./scripts/build.sh`、Release 发布包、Docker 镜像）默认关闭，需显式加
> `--cli on` 或设置 `DINGDONG_CLI=1` 开启。业务端点、`/api/lab/*` 既有管理 REST 与 Web 控制台不受开关影响。

确保靶场已启动（prod 构建请以 `--cli on` 启动），另开终端执行：

```bash
BIN=./dingdong-pipeline-range

$BIN status --pretty          # 查看控制面状态、profile（dev|prod）与可用命令
$BIN doctor --pretty          # 输出 JSON 自检：endpoint/token 来源、连通性、鉴权、version 等
$BIN records_reset
$BIN sample --scenario s1 > /tmp/s1-sample.json
# 提取样例密文并发送（也可加 --proxy http://127.0.0.1:8080 经叮咚代理）
BODY=$(python3 -c 'import json;print(json.load(open("/tmp/s1-sample.json"))["request"]["body"])')
$BIN send --method POST --path /api/lab/secret/settlement --header 'Content-Type: text/plain' --body "$BODY"
$BIN records --scenario s1 --wait-ms 5000 --pretty
$BIN record rec-000001 --pretty
$BIN logs --scenario s1 --level info --pretty

# 通用 escape hatch 与远程 token
$BIN invoke sample --args '{"scenario":"s1"}'
$BIN invoke info --args @/tmp/args.json
$BIN invoke logs --args - < /tmp/args.json
$BIN token                  # 离线生成 32 字节随机 token（base64url 无填充）
```

### 1.1 全局参数、环境变量与输出约定

| 参数 | 环境变量 | 说明 |
|---|---|---|
| `--endpoint, -e <url>` | `DINGDONG_CLI_ENDPOINT`（兼容回退 `DINGDONG_LAB_ENDPOINT`） | 服务地址，默认 `http://127.0.0.1:18090` |
| `--token <token>` | `DINGDONG_CLI_TOKEN` | 远程访问 token（回环免 token） |
| `--token-file <path>` | `DINGDONG_CLI_TOKEN_FILE` | 从文件读取 token（自动去首尾空白） |
| `--timeout-ms <ms>` | — | HTTP 请求超时，默认 `15000` |
| `--pretty` | — | 7 个工具子命令输出人类摘要；`status`/`doctor`/`invoke`/`token` 输出缩进 JSON |

- **传输**：7 个工具子命令通过 `POST /cli/v1/invoke`（`{"command":"<工具名>","args":{...}}`）调用，与 `/mcp` 的
  `tools/call` 参数/结果语义一致；新增 `status`、`doctor`、`invoke <command> [--args '<json>'|@file|-]`、`token`。
- **输出**：成功为 stdout 单个 JSON；失败为 stderr `{"ok":false,"error":{"code":"...","message":"..."}}`。
- **退出码**：`0` 成功；`1` 服务端/命令执行失败；`2` 参数错误或未知命令；`3` 鉴权或远程拒绝（401/403 等）；
  `4` 连接失败或超时。token 不会写入日志、URL 或输出。

### 1.2 远程访问 token 与服务端配置

服务端配置优先级：**启动参数 > 环境变量 > 配置文件 > 构建默认**。

- 启动参数：`--cli auto|on|off`、`--cli-remote`、`--cli-token <token>`、`--cli-token-file <path>`、`--cli-config <path>`。
- 环境变量：`DINGDONG_CLI`（`1/0/true/false/on/off`）、`DINGDONG_CLI_REMOTE`（`1/0`）、`DINGDONG_CLI_TOKEN`、`DINGDONG_CLI_CONFIG`。
- 配置文件路径：`--cli-config` / `DINGDONG_CLI_CONFIG` / 默认 `<UserConfigDir>/dingdong/pipeline-range/cli.yaml`
  （缺失则用默认值，不自动创建；建议权限 `0600`）：
  ```yaml
  version: 1
  enabled: true          # 缺省按构建环境：dev=true，prod=false
  remoteEnabled: false
  remoteToken: ""
  ```
- **校验**：有效 `remoteEnabled=true` 且 token 去空白后长度 <16 时，启动失败并向 stderr 打印错误、退出码 2；
  显式传 `--cli-remote` 但无有效 token 同样退出码 2；`remoteEnabled=false` 时忽略 token。

访问策略（`/cli/v1/*` 与 `/mcp` 共用）：

1. 控制面关闭 → `403 cli_disabled`；业务端点与 `/api/lab/*` 管理 REST 不受影响。
2. 任意非空 `Origin` 头 → `403 origin_forbidden`（防浏览器 CSRF，不下发通配 CORS）。
3. `r.RemoteAddr` 为回环（`127.0.0.1`、`::1` 等）→ 放行免 token；不信任 `X-Forwarded-For`。
4. 非回环：缺 `Authorization` 头 → `401 unauthorized`；token 错误或未开启远程 → `403 forbidden`；
   正确 `Authorization: Bearer <token>` 常量时间比较放行。
5. 每次控制面调用记录 `command`、`source`（`local` 或远端 IP）、`ok`、`errorCode`、`durationMs` 审计日志，不记录 args/body/token。

远程访问示例：

```bash
TOKEN=$(./dingdong-pipeline-range token | python3 -c 'import json,sys;print(json.load(sys.stdin)["token"])')
./dingdong-pipeline-range serve --host 0.0.0.0 --port 18090 --cli on --cli-remote --cli-token "$TOKEN"
./dingdong-pipeline-range status --endpoint http://<服务器IP>:18090 --token "$TOKEN"
```

完整参数见 Web 控制台「MCP / CLI 接入」页或仓库 `doc/ai/api-and-mcp-contract.md`。

## 2. MCP 接入 AI 客户端

先确保控制面已开启（dev 默认开启；prod 构建需 `--cli on` 或 `DINGDONG_CLI=1`）。在支持 MCP 的 AI 客户端 `mcp.json` 中加入：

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

> 远程 MCP 与 CLI 使用同一套策略：`/mcp` 在控制面关闭时返回 403（`cli_disabled`），携带 `Origin` 的浏览器请求返回
> `403 origin_forbidden`；非回环必须开启 `--cli-remote` 并提供有效 token，客户端请求头附加 `Authorization: Bearer <token>`。
> 原有 JSON-RPC 协议（`initialize` / `tools/list` / `tools/call` 等）保持不变。

## 3. Docker 一体化镜像部署

### 3.1 镜像说明

- **镜像地址**：`ghcr.io/githubnull/dingdong-pipeline-range`
- **支持架构**：`linux/amd64`、`linux/arm64`（Apple Silicon / ARM 服务器原生运行）
- **镜像内容**：前端构建产物已通过 `go:embed` 内嵌进单个静态 Go 二进制，运行于非 root 用户（`10001:10001`）的精简 Alpine 基底，内置 `HEALTHCHECK`。
- **Tag 规则**：
  - 正式版（如 `v0.2.0`）：同时发布 `0.2.0`、`0.2`、`0`、`latest` 与完整 `v0.2.0`。
  - 预发布版（如 `v0.3.0-beta.1`）：仅发布完整 `v0.3.0-beta.1`，不移动 `latest`。

> **⚠️ 重要行为变更：容器/生产构建默认关闭 CLI 控制面与 `/mcp`**
>
> Docker 镜像与 Release 二进制以 `prod` profile 构建，`/cli/v1/*` 与 `/mcp` 默认返回 `403 cli_disabled`
> （Web 控制台、`/api/lab/*` 管理 REST、S1–S14 业务端点仍然正常）。容器内进程监听 `0.0.0.0:18090`，
> 宿主机经 `-p 127.0.0.1:18090:18090` 访问时对端通常不是回环地址，因此**必须显式开启控制面、开启远程访问并提供长度 ≥16 的 token**：
>
> ```bash
> TOKEN=$(./dingdong-pipeline-range token | python3 -c 'import json,sys;print(json.load(sys.stdin)["token"])')
> docker run -d --name dingdong-pipeline-range \
>   -e DINGDONG_CLI_TOKEN="$TOKEN" \
>   -p 127.0.0.1:18090:18090 \
>   ghcr.io/githubnull/dingdong-pipeline-range:latest \
>   serve --host 0.0.0.0 --port 18090 --cli on --cli-remote
> # 宿主机 CLI 使用同一 token；未传 token 的非回环请求会得到 401/403
> ./dingdong-pipeline-range status --endpoint http://127.0.0.1:18090 --token "$TOKEN"
> ```
>
> 只使用 Web 控制台 / REST / 业务端点时无需开启控制面，保持默认安全配置即可。

### 3.2 docker run

```bash
docker pull ghcr.io/githubnull/dingdong-pipeline-range:latest

docker run -d --name dingdong-pipeline-range \
  --restart unless-stopped \
  --read-only --tmpfs /tmp \
  --cap-drop ALL --security-opt no-new-privileges:true \
  -p 127.0.0.1:18090:18090 \
  ghcr.io/githubnull/dingdong-pipeline-range:latest

curl -fsS http://127.0.0.1:18090/api/lab/health
```

> **端口安全红线**：容器内进程监听 `0.0.0.0:18090` 是为了让 Docker 端口映射可达；
> 宿主机 `-p` 左侧必须写 `127.0.0.1:`，切勿写成 `-p 18090:18090` 或 `-p 0.0.0.0:18090:18090`，否则会把测试靶场暴露到局域网或公网。

### 3.3 Docker Compose

Release 资产中附带与版本对应的 `docker-compose.yml`（默认配置仅暴露 Web/REST/业务端点，控制面默认关闭），也可自行创建：

```yaml
services:
  range:
    image: ghcr.io/githubnull/dingdong-pipeline-range:0.3.0
    ports:
      - "127.0.0.1:18090:18090"
    restart: unless-stopped
    read_only: true
    tmpfs:
      - /tmp
    cap_drop:
      - ALL
    security_opt:
      - no-new-privileges:true
    # 如需从宿主机 CLI / 远程 MCP 调用，取消以下注释并提供 ≥16 位随机 token：
    # command: ["serve", "--host", "0.0.0.0", "--port", "18090", "--cli", "on", "--cli-remote"]
    # environment:
    #   DINGDONG_CLI_TOKEN: "<长度≥16的随机 token>"
```

启动与停止：

```bash
docker compose up -d
docker compose ps
docker compose down
```

### 3.4 从源码本地构建镜像

```bash
docker build -t dingdong-pipeline-range:local .
docker run --rm -p 127.0.0.1:18090:18090 dingdong-pipeline-range:local
```

## 4. Release 发布产物与完整性校验

每个正式 Release 均包含以下资产：

| 资产 | 说明 |
|---|---|
| `dingdong-pipeline-range-<tag>-linux-amd64.tar.gz` | Linux x86_64 单二进制 + 文档 + 许可证 |
| `dingdong-pipeline-range-<tag>-windows-amd64.zip` | Windows x86_64 单二进制 + 文档 + 许可证 |
| `dingdong-pipeline-range-guide-<version>.md` | 合并版使用教程（Markdown） |
| `dingdong-pipeline-range-guide-<version>.html` | 自包含离线使用教程（内嵌样式与图标，无外部 CDN） |
| `dingdong-pipeline-range-guide-<version>.pdf` | A4 排版使用教程（适合打印与离线分发） |
| `docker-compose.yml` | 已锁定当前版本 Tag 的 Compose 模板 |
| `dingdong-pipeline-range-<tag>-image-digest.txt` | GHCR 多架构镜像索引 digest |
| `SHA256SUMS.txt` | 上述全部文件的 SHA-256 校验清单 |

下载后可在同一目录执行校验：

```bash
sha256sum -c SHA256SUMS.txt
```

## 5. 常见问题（FAQ）

- **端口被占用怎么办？** 二进制使用 `--port 18091` 启动，并在 CLI 加 `--endpoint http://127.0.0.1:18091`；Docker 改为 `-p 127.0.0.1:18091:18090`。
- **为什么检查台是空的？** 检查台只记录 `/api/lab/*` 业务请求；管理接口（如查看记录本身）不会计入业务记录。
- **`/mcp` 或 `/cli/v1/*` 返回 403 `cli_disabled`？** 生产构建/镜像默认关闭控制面：使用 `--cli on` 或 `DINGDONG_CLI=1`（或在配置文件写 `enabled: true`）开启。
- **返回 401 `unauthorized` / 403 `forbidden`？** 非回环访问需要服务端 `--cli-remote`（或 `DINGDONG_CLI_REMOTE=1` / 配置 `remoteEnabled: true`）以及长度 ≥16 的 token，客户端用 `--token` / `DINGDONG_CLI_TOKEN` / `--token-file` 传入；缺 Authorization 头为 401，token 错误或远程未开启为 403。
- **返回 403 `origin_forbidden`？** 控制面拒绝任何带非空 `Origin` 头的请求；请用 CLI、curl 或非浏览器 HTTP 客户端调用 `/mcp` 与 `/cli/v1/*`（Web 控制台使用 `/api/lab/*`，不受影响）。
- **启动报 token 长度不足并退出 2？** 远程访问已开启但 token 去空白后不足 16 位；用 `token` 子命令生成 32 字节随机 token，或先关闭 `remoteEnabled`。
- **导出的 JSON 会保存在哪里？** 仅当您点击「导出 JSON」或手动重定向 CLI 输出时才会写入您指定的位置；服务本身永不落盘。
- **拉取 GHCR 镜像需要登录吗？** 公开仓库的 GHCR 镜像支持匿名 `docker pull`；若企业网络限制访问 `ghcr.io`，可在有网环境拉取后 `docker save` 离线导入。
- **Windows 上如何验证？** 下载 `windows-amd64.zip` 解压运行 `.exe`，或使用 Docker Desktop / WSL2 拉取同一镜像。
