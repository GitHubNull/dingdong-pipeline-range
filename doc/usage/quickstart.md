# 快速开始

## 1. 这是什么

叮咚流水线靶场（Dingdong Pipeline Range）是一个**仅在本机运行**的 HTTP 应用层报文安全靶场，
专门用来端到端验证叮咚（Dingdong）代理「流水线」的每一项能力：

- **展示副本解密可改**：历史记录与拦截编辑器中看到明文 JSON。
- **线上副本密文直通**：未改包放行时，靶场收到的字节与客户端发出的密文逐字节一致（SHA-256 相同）。
- **拦截改包自动重加密**：修改明文放行后，由 `preSend` 重新加密发回靶场，靶场能解出修改后的新明文。
- **失败原子放行（Fail-Open）**：流水线节点出错时整图放弃，原始报文不受半改影响。

覆盖 **S1–S14 共 14 组场景、45 个业务端点**：11 种编解码、7 种对称算法、RSA 三种填充 + 国密 SM2 两种顺序、
4 种摘要、5 类字段定位、5 种变量提取来源 + 模板组合、Go 自定义脚本、失败对照组、重放与重定向链、
分支/改写/解析/函数/网络/本地 IO 扩展节点，以及混合信封与同端点对称→非对称异构双向加解密。

> **安全提示**：所有内置密钥均为公开常量，默认仅监听 `127.0.0.1`；记录保存在内存中，重启即清空，不落盘、不联网。
> 请勿将服务暴露到公网，详见附录《法律免责声明》。

## 2. 启动方式

### 2.1 单二进制（推荐）

从 [GitHub Releases](https://github.com/GitHubNull/dingdong-pipeline-range/releases/latest) 下载对应平台的压缩包并解压，无需安装 Go 或 Node.js：

```bash
# Linux
tar -xzf dingdong-pipeline-range-v0.2.0-linux-amd64.tar.gz
cd dingdong-pipeline-range-v0.2.0-linux-amd64
./dingdong-pipeline-range

# Windows PowerShell
Expand-Archive dingdong-pipeline-range-v0.2.0-windows-amd64.zip -DestinationPath .
cd dingdong-pipeline-range-v0.2.0-windows-amd64
.\dingdong-pipeline-range.exe
```

### 2.2 Docker 一体化镜像

无需安装任何运行时，拉取 GHCR 镜像即可运行（务必只映射到宿主机回环地址）：

```bash
docker run -d --name dingdong-pipeline-range \
  -p 127.0.0.1:18090:18090 \
  ghcr.io/githubnull/dingdong-pipeline-range:latest
```

> **行为变更**：Docker/Release 构建为 `prod` profile，`/mcp` 与 CLI 控制面 `/cli/v1/*` 默认关闭；如需在本机/远程使用 CLI 或 MCP，
> 需显式加 `--cli on --cli-remote` 并配置长度 ≥16 的 `DINGDONG_CLI_TOKEN`（详见 [自动化接入与 Docker 部署](automation.md)）。
> Web 控制台、REST `/api/lab/*` 与业务端点不受影响。

### 2.3 从源码构建

依赖：Go `1.26+`、Node.js `24+`、pnpm `10+`。

```bash
./scripts/build.sh
./tmp/build/dingdong-pipeline-range
```

常用启动参数：

```bash
./dingdong-pipeline-range serve --host 127.0.0.1 --port 18090 --record-capacity 200 --log-capacity 2000
```

启动后打开浏览器访问 **<http://127.0.0.1:18090/>**。

## 3. Web 控制台导览

1. **实验台（Lab）**
   - 左侧为 S1–S14 场景导航（支持按名称/能力标签搜索），右侧为场景卡片。
   - 每张卡片包含：业务端点、公开测试参数（逐项一键复制、「完整密钥材料」弹窗可下载 JSON）、
     变体选择（如算法、编码、子端点）、**发送样例请求 / 预览样例 / 检查台记录**，以及「叮咚侧建议配置」和「你会看到什么」。
2. **检查台（Inspector）**
   - 每 2.5 秒自动刷新（可用开关关闭），支持关键字搜索（记录 ID / 路径 / 摘要 / 明文）、场景过滤、校验结论过滤与一键重置。
   - 表格同时展示请求体与响应体的 **SHA-256 摘要、字节数、校验结论与解出明文摘要**。
   - 点击任意一行打开 **960px 双栏详情弹窗**：查看全量请求头/响应头、UTF-8 与 HEX 报文预览、复制明文/摘要、导出完整 JSON。
3. **MCP / CLI 接入（Access）**
   - 提供 MCP 端点地址与 `mcp.json` 一键复制、控制面开关/远程 token 要求说明、7 工具与 `status`/`doctor`/`invoke`/`token`
     CLI 速查、REST 路由表与运行时 `/api/lab/meta` 原始 JSON 下载。

顶栏右侧的 **中 / EN** 可随时切换界面语言。

## 4. 安全边界

- **监听地址**：二进制默认 `127.0.0.1:18090`；Docker 容器内监听 `0.0.0.0:18090` 以支持端口映射，宿主机侧必须发布为 `127.0.0.1:18090:18090`。
- **控制面开关与鉴权**：`/mcp` 与 `/cli/v1/*` 在 dev 构建默认开启、prod 构建默认关闭；可用 `--cli on` 或 `DINGDONG_CLI=1`
  开启；回环免 token，非回环必须 `--cli-remote` 且 token 去空白后长度 ≥16（`--cli-token` / `DINGDONG_CLI_TOKEN` /
  配置文件 `remoteToken`）；任何带 `Origin` 头的控制面请求返回 403。`/api/lab/*` 与 S1–S14 业务端点不受影响。
- **请求与目标限制**：业务请求体上限 1 MiB；`send` 工具仅允许 `/api/lab/*` 相对路径与回环代理，重定向 ≤6 跳且逐跳校验。
- **内存存储**：默认保留最近 200 条检查台记录与 2000 条运行日志，进程退出即清空，不写数据库、不上报遥测。
- **公开密钥**：所有 AES/SM4/RSA/SM2 密钥与签名盐均为公开测试常量，严禁用于真实生产数据。
