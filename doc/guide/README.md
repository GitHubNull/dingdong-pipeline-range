# 用户与开发者文档索引（doc/guide）

本目录面向人类用户与二次开发者。AI 编程代理请阅读 [`../ai/`](../ai/README.md)。

| 文档 | 适合读者 | 内容 |
|---|---|---|
| [../usage/quickstart.md](../usage/quickstart.md) | 测试人员、安全研究者、叮咚用户 | 快速开始、启动方式（二进制 / Docker / 源码）、Web 控制台导览与安全边界 |
| [../usage/scenarios.md](../usage/scenarios.md) | 流水线配置与验证人员 | S1 核心闭环手把手配置、S2–S10 速查配方、检查台字段判读 |
| [../usage/automation.md](../usage/automation.md) | 自动化测试与 AI 接入人员 | CLI 验证、MCP 接入、Docker 一体化部署、Release 产物与校验、FAQ |
| [developer-guide.md](developer-guide.md) | 二次开发者、维护者 | 开发环境、目录约定、日常开发、测试门禁、单二进制与 Docker 打包、自动发版流水线 |

> 每次发布 GitHub Release 时，流水线会把 `doc/usage/*.md` 与 `DISCLAIMER.md` 自动合成为
> **Markdown、自包含 HTML、A4 PDF** 三种格式的使用教程并上传至 Release 资产。

## 一分钟上手

```bash
# 1. 构建单二进制（需要 Go 1.26+ 与 Node 24 + pnpm）
./scripts/build.sh

# 2. 启动（默认仅监听 127.0.0.1:18090）
./tmp/build/dingdong-pipeline-range

# 3. 浏览器打开 http://127.0.0.1:18090/ ，点击 S1 卡片「发送样例请求」
```

随后打开顶栏「检查台」，点击 `rec-000001` 即可看到靶场收到的线上密文字节、SHA-256 摘要与服务端解出的明文 JSON。
配置叮咚代理流水线时，请按 [场景配置与验证配方 §1](../usage/scenarios.md#1-s1-核心闭环手把手配置) 操作。
