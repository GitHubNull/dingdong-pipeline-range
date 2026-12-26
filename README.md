<p align="center">
  <img src="doc/assets/banner.png" alt="叮咚流水线靶场 · 看清每一次加解密，证明每一个线上字节" width="1280" />
</p>

# 叮咚流水线靶场（Dingdong Pipeline Range）

> 面向 [叮咚（Dingdong）](https://github.com/GitHubNull/rustDingdong) HTTP 代理「流水线」功能的确定性报文安全靶场。
> **展示副本解密可改，线上副本密文直通** —— 让人类测试者与 AI 编程代理都能独立完成端到端加解密、编解码、改包重放与失败放行验证。

<p>
  <a href="https://github.com/GitHubNull/dingdong-pipeline-range/actions/workflows/release.yml"><img src="https://github.com/GitHubNull/dingdong-pipeline-range/actions/workflows/release.yml/badge.svg" alt="Release" /></a>
  <a href="https://github.com/GitHubNull/dingdong-pipeline-range/releases/latest"><img src="https://img.shields.io/github/v/release/GitHubNull/dingdong-pipeline-range" alt="Latest Release" /></a>
  <img src="https://img.shields.io/badge/License-AGPL--3.0-blue.svg" alt="License: AGPL-3.0" />
  <img src="https://img.shields.io/badge/Go-1.26-00ADD8.svg" alt="Go 1.26" />
  <img src="https://img.shields.io/badge/Vue-3.5-42b883.svg" alt="Vue 3" />
  <img src="https://img.shields.io/badge/Deploy-Single%20Binary-success.svg" alt="Single Binary" />
  <img src="https://img.shields.io/badge/Network-Loopback%20Only%20%7C%20Offline-orange.svg" alt="Loopback Only" />
</p>

## ✨ 核心特性

- **🎯 S1–S14 全特性覆盖（45 个业务端点）**
  - **11 种编解码**：base64、base64url（带/不带填充）、hex、url、html、unicode（含非 BMP 代理对）、gzip、zlib、deflate、brotli、zstd。
  - **7 种对称算法**：AES-128/192/256-CBC（PKCS7）、AES-128/256-GCM（12B nonce + 16B tag）、SM4-ECB/CBC。
  - **非对称与国密**：RSA-2048（PKCS#1 v1.5、OAEP-SHA1、OAEP-SHA256，支持 PEM / DER-hex / DER-base64）+ SM2（`c1c3c2` / `c1c2c3`）。
  - **4 种摘要**：MD5、SHA-1、SHA-256、SM3（hex / base64 输出、自哈希写回、`saveAs` 派生密钥）。
  - **流水线语义**：5 类字段定位（`jsonPointer` / `formField` / `header` / `urlQuery` / `body`）、5 种 `extract` 来源 + 正则捕获组 + `template` 模板、`goScript` 自定义算法、`postReceive → preDisplay` 钩子拓扑顺序、图级原子 fail-open、重放 `preSend` 与多跳 302 重定向。
  - **混合信封与同端点双向不同流派**：AES-128-CBC 请求体 + RSA-OAEP-SHA256 包裹 AES 密钥（响应信封兼容展示解密）；同一端点请求 AES 对称密文、响应 RSA / SM2 非对称密文，全部非法输入结构化 4xx。
- **🖥️ 美观易用的 Web 控制台**：实验台（参数一键复制、样例发送/预览、SHA-256 一致性比对、叮咚配置步骤）+ 实时检查台（2.5s 自动刷新、过滤搜索、双栏报文详情、UTF-8/HEX 切换、JSON 导出）+ MCP/CLI 接入向导；默认中文，可切换 English。
- **🤖 AI 代理原生可驱动**：受控的 Streamable HTTP MCP（`/mcp`）与 CLI 控制面（`/cli/v1/status`、`/cli/v1/invoke`）提供 **7 个 1:1 工具**（`info`、`sample`、`send`、`records`、`record`、`records_reset`、`logs`），与 REST API、Web UI 共享同一核心逻辑与存储。开发构建默认开启，生产构建默认关闭；回环访问免 token，非回环必须显式开启 `--cli-remote` 并配置长度 ≥16 的 token（常量时间校验），任何带 `Origin` 的控制面请求返回 403，控制面每次调用写审计日志。
- **🔒 安全边界清晰**：默认仅监听 `127.0.0.1:18090`；请求体上限 1 MiB；`send` 仅允许 `/api/lab/*` 与回环代理，重定向逐跳校验（≤6 跳）；内存环形记录（200 条记录 / 2000 条日志），重启清空不落盘。
- **📦 单二进制离线部署**：Go `embed.FS` 内嵌 Vue 前端，零外部 CDN / 字体 / 网络请求，编译产物约 9 MB，下载即跑。
- **🐳 一体化 Docker 镜像**：多阶段构建推送 GHCR（`linux/amd64` + `linux/arm64`），非 root 用户 + 只读文件系统友好，内置健康检查。
- **📚 三格式使用教程**：每次 Release 以 `doc/usage/` 为单源自动生成 **Markdown + 自包含 HTML + A4 PDF**，随版本归档下载。

## 🚀 快速开始

### 使用单二进制（推荐）

从 [GitHub Releases](https://github.com/GitHubNull/dingdong-pipeline-range/releases/latest) 下载对应平台的压缩包并解压（或自行构建），无需安装任何运行时：

```bash
# Linux
tar -xzf dingdong-pipeline-range-v0.4.0-linux-amd64.tar.gz
cd dingdong-pipeline-range-v0.4.0-linux-amd64
sha256sum -c ../SHA256SUMS.txt  # 可选：在下载目录校验完整性
./dingdong-pipeline-range

# Windows PowerShell
Expand-Archive dingdong-pipeline-range-v0.4.0-windows-amd64.zip -DestinationPath .
cd dingdong-pipeline-range-v0.4.0-windows-amd64
.\dingdong-pipeline-range.exe
```

### 使用 Docker 一体化镜像

```bash
docker run -d --name dingdong-pipeline-range \
  --restart unless-stopped \
  --read-only --tmpfs /tmp --cap-drop ALL --security-opt no-new-privileges:true \
  -p 127.0.0.1:18090:18090 \
  ghcr.io/githubnull/dingdong-pipeline-range:latest
```

> 宿主机端口务必仅映射到 `127.0.0.1`，避免将靶场暴露到局域网或公网。也可下载 Release 附带的 `docker-compose.yml` 执行 `docker compose up -d`。
>
> **⚠️ 行为变更（生产/Docker 控制面默认关闭）**：Release 二进制与 Docker 镜像以 `prod` profile 构建，`/mcp` 与 `/cli/v1/*` 默认返回 `403 cli_disabled`；Web 控制台、`/api/lab/*` 管理 REST 与 S1–S14 业务端点不受影响。
> 需要在容器/生产构建中使用 CLI/MCP 时，必须显式开启控制面并配置远程 token（容器内监听 `0.0.0.0`，宿主机经端口映射访问通常视为非回环）：
>
> ```bash
> TOKEN=<长度≥16的随机 token，可用 `dingdong-pipeline-range token` 生成>
> docker run -d --name dingdong-pipeline-range \
>   -e DINGDONG_CLI_TOKEN="$TOKEN" \
>   -p 127.0.0.1:18090:18090 \
>   ghcr.io/githubnull/dingdong-pipeline-range:latest \
>   serve --host 0.0.0.0 --port 18090 --cli on --cli-remote
> ```
>
> 宿主机使用 CLI 时追加 `--token "$TOKEN"` 或设置 `DINGDONG_CLI_TOKEN`；回环直连（如本机 `127.0.0.1:18090` 未经过 Docker 映射）免 token。

启动后访问 **<http://127.0.0.1:18090/>**。

### 从源码构建

依赖：Go `1.26+`、Node.js `24+`、pnpm。

```bash
git clone <repository-url>
cd dingdong-pipeline-range

# 一条命令完成前端构建、资源内嵌同步与 Linux/Windows 双平台编译
./scripts/build.sh

# 启动服务
./tmp/build/dingdong-pipeline-range
```

常用启动参数：

```bash
./tmp/build/dingdong-pipeline-range serve --host 127.0.0.1 --port 18090 --record-capacity 200 --log-capacity 2000
```

## 📸 界面预览

| 实验台（场景卡片 · 参数复制 · 样例发送与字节比对） | 报文详情（双栏请求/响应 · 解出明文 · SHA-256） |
|---|---|
| ![实验台](doc/assets/screenshot-lab.png) | ![报文详情](doc/assets/screenshot-detail.png) |

| 实时检查台（搜索过滤 · 自动刷新 · 校验结论） | MCP / CLI 接入（配置复制 · 命令速查 · Meta 下载） |
|---|---|
| ![实时检查台](doc/assets/screenshot-inspector.png) | ![MCP / CLI 接入](doc/assets/screenshot-access.png) |

## 🧪 场景矩阵（S1–S14）

| 场景 | 名称 | 核心验证能力 | 代表端点 |
|---|---|---|---|
| **S1** | 响应头密钥 · AES-CBC 双轨核心闭环 | `extract(header)` 下发 key/iv、`{{var}}`、展示解密 + `preSend` 重加密、双轨字节一致 | `POST /api/lab/secret/settlement` |
| **S2** | 对称算法矩阵 | AES-CBC/GCM 与 SM4-ECB/CBC × base64/hex | `POST /api/lab/cipher/{algorithm}` |
| **S3** | 非对称信封（RSA / SM2） | RSA 3 种填充、SM2 2 种密文顺序、PEM/DER 密钥、空明文拒绝 | `POST /api/lab/envelope/{scheme}` |
| **S4** | 摘要、二进制体与派生密钥 | 4 算法 × 2 编码对照头、二进制自哈希、`hash saveAs` 派生 AES-256 key | `/api/lab/digest/display`、`/binary`、`/derived` |
| **S5** | 编解码矩阵与钩子链顺序 | 11 种 codec、三层封装 `postReceive → preDisplay` 顺序与多图原子性 | `/api/lab/codec/{codec}`、`/api/lab/layered` |
| **S6** | 字段定位与多载体载荷 | `jsonPointer` / `formField` / `header` / `urlQuery` 读写、Host 写保护 | `/api/lab/locate/{json,form,header,query}` |
| **S7** | 变量提取五来源与模板组合 | `extract` 五来源、正则第 1 捕获组、`template` 拼接碎片密钥 | `/api/lab/vars/{json,form,query,body,fragmented}` |
| **S8** | Go 脚本节点 | `goScript` 自定义签名、XOR 混淆、`setVars` 下游联动、脚本失败 fail-open | `/api/lab/custom/{sign,obfuscate,setvar}` |
| **S9** | 失败路径与对照组 | 坏 base64 / 错 key / 缺 key / 错 IV、开关/禁用/方向不匹配不误伤 | `/api/lab/fail/*`、`/api/lab/plain/json` |
| **S10** | 重放、重定向与 URL/头改写 | 重放 `preSend`、302 重定向链逐跳记录、`whoami` 全量头观测 | `/api/lab/whoami`、`/api/lab/redirect` |
| **S11** | 分支路由与报文改写 | switch 端口路由、change 改写、range 0..10→0..100、textTemplate、httpResponse、timeRange | `/api/lab/flow/{route,rewrite,template,range,response,time-gate}` |
| **S12** | 序列与解析 | split→join 折叠往返、json/xml/yaml/csv 校验、html 选择器提取素材 | `/api/lab/seq/split-join`、`/api/lab/parse/{json,xml,yaml,csv,html}` |
| **S13** | 函数、网络与本地 IO | function dd-fn: 标记、httpRequest 回调 2xx/非 2xx、exec 输出回写、fileRead 素材 | `/api/lab/fn/echo`、`/api/lab/net/callback`、`/api/lab/exec/echo`、`/api/lab/file/roundtrip` |
| **S14** | 混合信封与同端点对称→非对称 | AES 正文 + RSA-OAEP 包裹 AES 密钥（信封兼容 9B 展示解密）；同端点请求 AES / 响应 RSA 或 SM2 可选顺序与编码 | `POST /api/lab/hybrid/envelope`、`POST /api/lab/mixed/sym-asym` |

> 每张场景卡片在 Web 实验台中均附带**公开参数、样例明文、叮咚侧配置步骤与通过标准**。详见 [场景配置与验证配方](doc/usage/scenarios.md)。

## 🤖 MCP 与 CLI 接入

### 控制面开关与远程访问（行为变更）

- **构建默认**：`dev` 构建（`go run`、`./scripts/dev.sh`、`go build` 未注入 profile）默认开启；`prod` 构建（`./scripts/build.sh`、Docker 镜像、Release 发布包）默认关闭。
- **开启方式**（优先级：启动参数 > 环境变量 > 配置文件 > 构建默认）：
  - 启动参数：`--cli auto|on|off`、`--cli-remote`、`--cli-token <token>`、`--cli-token-file <path>`、`--cli-config <path>`。
  - 环境变量：`DINGDONG_CLI=1|0|true|false|on|off`、`DINGDONG_CLI_REMOTE=1|0`、`DINGDONG_CLI_TOKEN`、`DINGDONG_CLI_CONFIG`。
  - 配置文件：默认 `<UserConfigDir>/dingdong/pipeline-range/cli.yaml`（可缺省，建议权限 `0600`）：
    ```yaml
    version: 1
    enabled: true
    remoteEnabled: false
    remoteToken: ""
    ```
- **远程 token 要求**：`remoteEnabled: true` 且 token 去空白后长度 ≥16，否则启动失败（stderr 错误、退出码 2）；`remoteEnabled: false` 时忽略 token。`--cli-remote` 显式开启但无有效 token 同样退出码 2。
- **访问策略**（作用于 `/cli/v1/*` 与 `/mcp`）：
  1. 控制面关闭 → `403 {"ok":false,"error":{"code":"cli_disabled",...}}`；
  2. 带非空 `Origin` 头 → `403 origin_forbidden`（不下发通配 CORS；业务与管理 REST 不受影响）；
  3. `r.RemoteAddr` 为回环（`127.0.0.1` / `::1` 等）→ 放行免 token；
  4. 非回环 → 缺 `Authorization` 头返回 `401 unauthorized`；token 错误或未开启远程返回 `403 forbidden`；正确头 `Authorization: Bearer <token>` 常量时间比较放行；
  5. 每次控制面调用写审计日志（`command`、`source`、`ok`、`errorCode`、`durationMs`，不记录 args/body/token）。

### MCP 配置（Streamable HTTP）

确保靶场已启动且控制面已开启（dev 默认开启；prod 需 `--cli on` 或 `DINGDONG_CLI=1`），在 AI 客户端的 `mcp.json` 中添加：

```json
{
  "mcpServers": {
    "dingdong-pipeline-range": {
      "url": "http://127.0.0.1:18090/mcp"
    }
  }
}
```

非回环接入需在客户端附加 `Authorization: Bearer <token>`，服务端以 `--cli on --cli-remote --cli-token <token>`（或环境变量 `DINGDONG_CLI_TOKEN`）启动。

### CLI 快速验证（7 工具与 MCP 1:1 + 控制面辅助子命令）

```bash
BIN=./tmp/build/dingdong-pipeline-range

$BIN status --pretty              # 查看控制面状态、profile 与可用命令
$BIN doctor --pretty              # 自检 endpoint/token 来源、连通性与鉴权
$BIN info --scenario s1 --pretty
$BIN records_reset
$BIN sample --scenario s1 > /tmp/s1.json
BODY=$(python3 -c 'import json;print(json.load(open("/tmp/s1.json"))["request"]["body"])')

# 直连靶场；如需经叮咚代理验证流水线，追加 --proxy http://127.0.0.1:8080
$BIN send --method POST --path /api/lab/secret/settlement --header 'Content-Type: text/plain' --body "$BODY"
$BIN records --scenario s1 --wait-ms 5000 --pretty
$BIN record rec-000001 --pretty
$BIN logs --scenario s1 --level warn --pretty

$BIN token                                       # 离线生成 32 字节随机远程 token
$BIN invoke sample --args '{"scenario":"s1"}'    # 通用 escape hatch（--args @file 或 - 读 stdin）
$BIN invoke info --args @/tmp/args.json --token "$TOKEN"
```

CLI 全局参数：`--endpoint/-e`（环境变量 `DINGDONG_CLI_ENDPOINT`，兼容 `DINGDONG_LAB_ENDPOINT`）、`--pretty`、`--token`、`--token-file`、`--timeout-ms`（默认 15000）。token 也可用 `DINGDONG_CLI_TOKEN` / `DINGDONG_CLI_TOKEN_FILE`，不会写入日志、URL 或输出。

- **输出约定**：成功输出单个 JSON 到 stdout（`--pretty` 缩进/摘要）；失败输出 `{"ok":false,"error":{"code":"...","message":"..."}}` 到 stderr。
- **退出码**：`0` 成功；`1` 服务端或命令失败；`2` 参数错误或未知命令；`3` 鉴权/远程拒绝（含 401/403）；`4` 连接失败或超时。
- **传输**：7 个工具子命令均调用 `POST /cli/v1/invoke`（命令名同工具名），语义与 `/mcp` 的 `tools/call` 一致。

## 📁 目录结构

```text
├── src/
│   ├── backend/          # Go 后端（crypto / codecs / scenarios / store / tools / mcp / control / cliconfig / server / cli / internal/buildinfo / web）
│   └── frontend/         # Vue 3 + Vite 6 + TypeScript 前端
├── test/                 # 全部测试：Go（*_test.go，含 -race）与前端 Vitest（frontend/*.spec.ts）
├── scripts/              # build.sh / build.ps1 / dev.sh / test.sh 与 docs/（三格式教程生成器）
├── deploy/               # docker-compose.yml（回环映射 + 只读加固）
├── Dockerfile            # 一体化多阶段镜像（非 root Alpine）
├── .github/              # Actions 发版流水线（release.yml）与 Release Notes 脚本
├── doc/
│   ├── ai/               # 专为 AI 代理编写的架构、契约、场景密钥与排障文档
│   ├── guide/            # 面向人类的二次开发与维护手册
│   ├── usage/            # 使用教程单源（发布时合成 MD / HTML / PDF）
│   ├── prd/              # 产品需求文档
│   └── assets/           # 宣传横幅、Logo 与实测截图
├── tmp/                  # 临时文件、日志与构建产物（已 gitignore）
├── AGENTS.md             # AI 编程代理工作约束与门禁
├── CHANGELOG.md          # 版本更新日志
├── LICENSE               # GNU AGPL-3.0
├── DISCLAIMER.md         # 法律免责声明（中文）
└── DISCLAIMER.en.md      # Legal Disclaimer (English)
```

## 🛠️ 开发与测试

```bash
./scripts/dev.sh     # 后端 18090 + 前端 Vite 热更新 15190（自动代理 /api 与 /mcp）
./scripts/test.sh    # go vet + go test -race + 前端 vitest + vue-tsc + vite build
./scripts/build.sh   # 产出内嵌前端的 Linux / Windows 单二进制到 tmp/build/
```

Windows 本机打包可执行 `.\scripts\build.ps1`。详细开发约定见 [开发维护手册](doc/guide/developer-guide.md) 与 [AGENTS.md](AGENTS.md)。

### 自动发版（GitHub Actions）

推送符合语义化版本的 Tag（须与 `src/backend/crypto/keys.go` 的 `Version` 及 `src/frontend/package.json` 的 `version` 基础版本一致）即可自动执行测试门禁、交叉编译、解包冒烟并发布 Release：

```bash
git tag -a v0.4.0 -m "v0.4.0"
git push origin v0.4.0
```

也可在 GitHub Actions 页面手动运行 **Release** 工作流，输入已有 Tag 并勾选 `dry_run` 仅验证构建与冒烟、不创建 Release。Release 资产包含 Linux/Windows 压缩包、Markdown/HTML/PDF 三格式使用教程、`docker-compose.yml`、镜像 digest 与 `SHA256SUMS.txt`；压缩包内单二进制同时提供 CLI 客户端与 `/cli/v1` 控制面（Release 为 `prod` 构建，控制面默认关闭，需 `--cli on` 或 `DINGDONG_CLI=1` 开启；发布流水线含生产包默认关闭与 CLI 端到端冒烟）。

## 📚 文档导航

- **人类用户**：[快速开始](doc/usage/quickstart.md) · [S1 手把手配置与 S2–S14 配方](doc/usage/scenarios.md) · [CLI / MCP / Docker 部署](doc/usage/automation.md) · [二次开发与维护手册](doc/guide/developer-guide.md)
- **AI 代理**：[文档索引](doc/ai/README.md) · [架构设计](doc/ai/architecture.md) · [API / MCP / CLI 契约](doc/ai/api-and-mcp-contract.md) · [场景与密钥参考](doc/ai/scenarios-and-keys.md) · [维护与排障](doc/ai/maintenance-and-debugging.md)
- **需求原文**：[流水线靶场 PRD v1.1](doc/prd/2026-12-18-流水线靶场PRD.md)
- **版本历史**：[CHANGELOG.md](CHANGELOG.md)

## ⚖️ 开源协议与免责声明

- 本项目以 **[GNU Affero General Public License v3.0 (AGPL-3.0)](LICENSE)** 开源，与主项目叮咚保持一致。
- **仅限本机授权测试**：所有测试密钥均为公开常量，严禁用于真实生产数据或公网暴露；严禁用于任何未经授权的安全测试或违法用途。
- 使用即视为同意 [法律免责声明（中文）](DISCLAIMER.md) / [Legal Disclaimer (English)](DISCLAIMER.en.md)。
