# 用户与开发者文档索引（doc/guide）

本目录面向人类用户与二次开发者。AI 编程代理请阅读 [`../ai/`](../ai/README.md)。

| 文档 | 适合读者 | 内容 |
|---|---|---|
| [user-manual.md](user-manual.md) | 测试人员、安全研究者、叮咚用户 | 安装启动、Web 控制台导览、S1 核心闭环手把手配置、S2–S10 配方、CLI 与 AI 接入 |
| [developer-guide.md](developer-guide.md) | 二次开发者、维护者 | 开发环境、目录约定、日常开发、测试门禁、单二进制打包、Windows 构建与发布清单 |

## 一分钟上手

```bash
# 1. 构建单二进制（需要 Go 1.26+ 与 Node 24 + pnpm）
./scripts/build.sh

# 2. 启动（默认仅监听 127.0.0.1:18090）
./tmp/build/dingdong-pipeline-range

# 3. 浏览器打开 http://127.0.0.1:18090/ ，点击 S1 卡片「发送样例请求」
```

随后打开顶栏「检查台」，点击 `rec-000001` 即可看到靶场收到的线上密文字节、SHA-256 摘要与服务端解出的明文 JSON。
配置叮咚代理流水线时，请按 [user-manual.md §3](user-manual.md#3-s1-核心闭环手把手配置) 操作。
