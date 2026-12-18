# 自动化接入与 Docker 部署

## 1. CLI 无浏览器端到端验证

确保靶场已启动，另开终端执行：

```bash
BIN=./dingdong-pipeline-range

$BIN records_reset
$BIN sample --scenario s1 > /tmp/s1-sample.json
# 提取样例密文并发送（也可加 --proxy http://127.0.0.1:8080 经叮咚代理）
BODY=$(python3 -c 'import json;print(json.load(open("/tmp/s1-sample.json"))["request"]["body"])')
$BIN send --method POST --path /api/lab/secret/settlement --header 'Content-Type: text/plain' --body "$BODY"
$BIN records --scenario s1 --wait-ms 5000 --pretty
$BIN record rec-000001 --pretty
$BIN logs --scenario s1 --level info --pretty
```

所有子命令默认输出机器可读 JSON，失败时退出码非零。完整参数见 Web 控制台「MCP / CLI 接入」页或仓库 `doc/ai/api-and-mcp-contract.md`。

## 2. MCP 接入 AI 客户端

在支持 MCP 的 AI 客户端 `mcp.json` 中加入：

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

## 3. Docker 一体化镜像部署

### 3.1 镜像说明

- **镜像地址**：`ghcr.io/githubnull/dingdong-pipeline-range`
- **支持架构**：`linux/amd64`、`linux/arm64`（Apple Silicon / ARM 服务器原生运行）
- **镜像内容**：前端构建产物已通过 `go:embed` 内嵌进单个静态 Go 二进制，运行于非 root 用户（`10001:10001`）的精简 Alpine 基底，内置 `HEALTHCHECK`。
- **Tag 规则**：
  - 正式版（如 `v0.2.0`）：同时发布 `0.2.0`、`0.2`、`0`、`latest` 与完整 `v0.2.0`。
  - 预发布版（如 `v0.3.0-beta.1`）：仅发布完整 `v0.3.0-beta.1`，不移动 `latest`。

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

Release 资产中附带与版本对应的 `docker-compose.yml`，也可自行创建：

```yaml
services:
  range:
    image: ghcr.io/githubnull/dingdong-pipeline-range:0.2.0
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
- **导出的 JSON 会保存在哪里？** 仅当您点击「导出 JSON」或手动重定向 CLI 输出时才会写入您指定的位置；服务本身永不落盘。
- **拉取 GHCR 镜像需要登录吗？** 公开仓库的 GHCR 镜像支持匿名 `docker pull`；若企业网络限制访问 `ghcr.io`，可在有网环境拉取后 `docker save` 离线导入。
- **Windows 上如何验证？** 下载 `windows-amd64.zip` 解压运行 `.exe`，或使用 Docker Desktop / WSL2 拉取同一镜像。
