# 更新日志（Changelog）

本项目遵循 [语义化版本](https://semver.org/lang/zh-CN/) 与 [Conventional Commits](https://www.conventionalcommits.org/zh-hans/)。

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

[0.1.0]: https://github.com/GitHubNull/dingdong-pipeline-range/releases/tag/v0.1.0
