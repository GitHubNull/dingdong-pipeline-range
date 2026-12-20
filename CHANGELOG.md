# 更新日志（Changelog）

本项目遵循 [语义化版本](https://semver.org/lang/zh-CN/) 与 [Conventional Commits](https://www.conventionalcommits.org/zh-hans/)。

## [0.3.0] - 2026-12-20

### ✨ 新功能

- **S11–S14 场景扩展（45 个业务端点）**：配套叮咚流水线 24 个扩展节点与混合信封/异构双向加解密场景。
  - **S11 分支路由与报文改写**：`/api/lab/flow/route`（服务端视角分支取证）、`/flow/rewrite`（头/正文/查询全量回显）、`/flow/template`（`dd-template:` 前缀校验）、`/flow/range`（0..100 数值校验）、`/flow/response`（`X-Rewrite-Me` 标记响应）、`/flow/time-gate`（服务器时间要素）。
  - **S12 序列与解析**：`/api/lab/seq/split-join`（JSON 数组往返 count + items_sha256）、`/parse/{json,xml,yaml,csv}`（token/user/YAML/CSV 结构校验）、`/parse/html`（确定性 `li.item` / `a#link` 素材页）。
  - **S13 函数、网络与本地 IO**：`/api/lab/fn/echo`（`dd-fn:` 前缀校验）、`/net/callback?code=`（按 code 返回状态与 `cb-<code>` token）、`/exec/echo`（`X-Exec-Marker` 头 + body_sha256）、`/file/roundtrip`（`dd-file:` 前缀校验）。
  - **S14 混合信封与同端点对称→非对称**：`/api/lab/hybrid/envelope`（`X-Wrapped-Key` RSA-OAEP-SHA256 包裹 16B AES 密钥，正文 AES-128-CBC；响应为 `hybrid-envelope-v1` 外层 JSON，`headers.x-wrapped-key` + `body_text` 可直接用 9B 展示解密链解开）与 `/api/lab/mixed/sym-asym`（请求固定 AES-128-CBC，响应按 `scheme=rsa-pkcs1|rsa-oaep-sha1|rsa-oaep-sha256|sm2`、`enc=base64|hex`、`order=c1c3c2|c1c2c3` 非同流派加密；非法密文/空体/超长明文均结构化 4xx）。

### 🐛 Bug 修复

- **S12 场景卡片补齐全部端点样例**：新增 JSON / XML / YAML / CSV / HTML 提取变体按钮，可直接发送 `/api/lab/parse/{json,xml,yaml,csv,html}` 样例请求，不再只能发送 `seq/split-join`。
- **左侧场景导航点击不滚动**：修复 `id` 透传覆盖场景卡片锚点 `card-<id>` 导致 `scrollIntoView` 找不到目标的问题；点击左侧导航现自动滚动到对应场景卡片并高亮。

### 📝 文档

- S5 配方与 PRD「同钩子两张图按序执行」改为**钩子启用互斥**口径（同一钩子全局至多一张启用图，多层封装放进一张启用图的节点拓扑）；README 场景矩阵扩为 S1–S14。

## [0.2.1] - 2026-12-19

### 🐛 Bug 修复

- **PDF 中文方框乱码**：CI 运行环境缺少中文字体导致打印出的 PDF 未嵌入 CJK 字形；现将 Noto Sans CJK SC（SIL OFL 1.1）按教程字符子集化为 Regular/Bold WOFF2 并以 base64 内嵌进 HTML（含代码块中文回退），任何机器离线打开 HTML 或打印 PDF 均自带中文字体。

### 👷 CI

- `docs` Job 新增 PDF 中文字体强制门禁：校验 HTML 内嵌 WOFF2、`pdffonts` 存在已嵌入且带 ToUnicode 的 CJK 字体，且首页中文标题可被 `pdftotext` 正确提取。

## [0.2.0] - 2026-12-19

### ✨ 新功能

- **一体化 Docker 镜像**：新增多阶段 `Dockerfile`（非 root `10001:10001` 精简 Alpine、内置健康检查、支持 `linux/amd64` 与 `linux/arm64`），发版自动推送 `ghcr.io/githubnull/dingdong-pipeline-range`（含 `latest`/主次版本 Tag），并附带加固版 `docker-compose.yml` 与镜像 digest 文件。
- **三格式使用教程随版本发布**：以 `doc/usage/*.md` 与 `DISCLAIMER.md` 为单一事实源，自动生成合并版 Markdown、自包含离线 HTML（内嵌样式与图标、零外部资源加载）与 A4 PDF，上传至 GitHub Release。

### 🐛 Bug 修复

- **长轮询跳过已有记录**：修复 `records` 在请求已入库后携带 `wait_ms > 0` 会把水位设为当前最大 `seq` 导致返回空并等待超时的问题；现先查已有匹配记录，未命中才阻塞等待新记录。
- **干净克隆编译失败**：`//go:embed dist` 改为 `//go:embed all:dist`，避免仅有 `.gitkeep` 时 Go 报 `contains no embeddable files`。

### 👷 CI

- 发版流水线新增 `docs`（MD/HTML/A4 PDF 生成与校验）与 `docker`（多架构构建推 GHCR + 只读非 root 容器端到端冒烟）两个 Job。

## [0.1.0] - 2026-12-19

首个公开发布版本。

### ✨ 新功能

- **S1–S10 全场景覆盖（27 个业务端点）**：11 种编解码、7 种对称算法（AES-CBC/GCM、SM4-ECB/CBC）、RSA-2048 三种填充与 SM2 两种密文顺序、4 种摘要与派生密钥、5 类字段定位、5 种变量提取与模板组合、`goScript` 自定义节点、失败对照组、重放与多跳 302 重定向。
- **双轨检查台**：完整捕获线上真实密文字节（SHA-256 与客户端发出字节一致）与服务端解出明文，支持过滤搜索、长轮询与 JSON 导出。
- **Web 控制台**：实验台（参数一键复制、样例发送/预览、叮咚配置步骤）、实时检查台、MCP/CLI 接入向导，默认中文并可切换 English。
- **AI 代理原生接入**：Streamable HTTP MCP（`/mcp`）与 CLI 7 个 1:1 子命令，与 REST API、Web UI 共享同一存储与核心逻辑。
- **单二进制离线分发**：Go `embed.FS` 内嵌 Vue 前端，零外部 CDN 与运行时依赖，支持 Linux / Windows 单文件运行。

### 👷 CI

- 新增 GitHub Actions 发版流水线：SemVer Tag 与双端版本一致性校验 → `go vet` + `go test -race` + Vitest + `vue-tsc` 全量门禁 → Linux/Windows 交叉编译打包 → 解包零配置冒烟 → 自动生成 Release Notes 与 `SHA256SUMS.txt` 并发布 GitHub Release。

[0.3.0]: https://github.com/GitHubNull/dingdong-pipeline-range/releases/tag/v0.3.0
[0.2.1]: https://github.com/GitHubNull/dingdong-pipeline-range/releases/tag/v0.2.1
[0.2.0]: https://github.com/GitHubNull/dingdong-pipeline-range/releases/tag/v0.2.0
[0.1.0]: https://github.com/GitHubNull/dingdong-pipeline-range/releases/tag/v0.1.0
