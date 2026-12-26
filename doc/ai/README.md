# AI 代理文档索引（doc/ai）

本目录面向 AI 编程代理与自动化测试代理，提供与源码严格对应的架构、契约、场景参数与排障知识。
人类用户手册与开发教程请见 [`../guide/`](../guide/README.md)。

| 文档 | 内容 | 何时阅读 |
|---|---|---|
| [architecture.md](architecture.md) | 模块分层、请求生命周期、双轨语义、环形存储与长轮询、SPA 内嵌机制 | 修改后端结构、存储或前端数据流前 |
| [api-and-mcp-contract.md](api-and-mcp-contract.md) | REST 接口、MCP Streamable HTTP、7 个工具的入参/返回/错误码、CLI 映射与安全限制 | 调用靶场、编写自动化脚本或修改工具契约时 |
| [scenarios-and-keys.md](scenarios-and-keys.md) | S1–S14 全部端点、公开密钥常量、样例选项与期望断言 | 配置叮咚流水线或编写场景样例时 |
| [maintenance-and-debugging.md](maintenance-and-debugging.md) | 新增场景/算法/工具的步骤、测试规约、已知坑与历史缺陷复盘 | 扩展功能、修复缺陷或排查异常时 |

## 快速事实卡

- **仓库根目录**：`/home/wgh/dev/cross_platform_app/dingdong-pipeline-range`
- **默认地址**：`http://127.0.0.1:18090`（Web `/`、REST `/api/lab/*`、MCP `/mcp`、CLI 控制面 `/cli/v1/*`）
- **单二进制入口**：`tmp/build/dingdong-pipeline-range`（Linux）、`tmp/build/dingdong-pipeline-range.exe`（Windows）
- **核心模块**：`server`（HTTP 边界）→ `control`（控制面访问策略/审计）→ `scenarios`（S1–S14 业务）→ `crypto` / `codecs`（算法原语）→ `store`（内存环形缓冲）
- **AI 入口**：`tools.Service`（7 工具）同时挂载到 `/cli/v1/invoke`、`/mcp`、`cli` 与 `/api/lab/*` 管理接口；
  `/mcp` 与 `/cli/v1/*` 共用 `cliconfig` 开关与鉴权策略（dev 默认开、prod 默认关；回环免 token、非回环需
  `--cli-remote` + ≥16 位 token；带 `Origin` 403）
- **验收基线**：`./scripts/test.sh` 全绿 + 真实浏览器黄金路径零控制台报错
