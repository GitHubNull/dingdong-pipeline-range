# AGENTS.md — AI 编程代理工作指南

本文件为在本仓库工作的 AI 编程代理提供强制约束、目录边界、验证门禁与契约索引。
开始任何修改前，请先阅读本文件，并按需查阅 `doc/ai/` 下的专题文档。

## 1. 项目定位与安全红线

- **定位**：叮咚（Dingdong）HTTP 代理「流水线」功能的配套确定性测试靶场（S1–S14）。
- **仅本机使用**：默认监听 `127.0.0.1:18090`，所有密钥均为公开测试常量，禁止引入任何真实凭据。
- **控制面安全**：`/cli/v1/*` 与 `/mcp` 受 CLI 开关与鉴权策略保护（dev 默认开启、prod 默认关闭；`--cli on` 或 `DINGDONG_CLI=1` 开启；回环免 token；非回环须 `--cli-remote` + 去空白后长度 ≥16 的 token（`--cli-token`/`--cli-token-file`/`DINGDONG_CLI_TOKEN`/配置 `remoteToken`）；任何带 `Origin` 请求 403；审计日志不得记录 args/body/token）。业务端点与 `/api/lab/*` 既有管理 REST 不受开关影响。
- **CLI 控制面**：配置优先级 启动参数 > 环境变量 > 配置文件（`--cli-config`/`DINGDONG_CLI_CONFIG`/默认 `<UserConfigDir>/dingdong/pipeline-range/cli.yaml`）> 构建默认；CLI 子命令 `status`/`doctor`/`invoke`/`token`，7 工具经 `/cli/v1/invoke`；Docker/生产 `0.0.0.0` 需显式开启+token（行为变更，见 `doc/usage/automation.md`）。
- **离线自包含**：禁止引入外部 CDN、在线字体、遥测上报或运行时外网请求。
- **单二进制分发**：前端构建产物经 `go:embed` 内嵌进 Go 二进制，用户零依赖裸跑。

## 2. 目录结构（用户指定，未经确认不得变更）

| 目录 | 用途 | 约束 |
|---|---|---|
| `src/backend/` | Go 后端（`dingdong-pipeline-range/backend`） | 可导入普通包，**不使用 `internal/`**（唯一例外：`internal/buildinfo` 供发布构建注入 `Mode=prod`，外部测试不导入） |
| `src/frontend/` | Vue 3 + Vite 6 + TypeScript 前端 | 源码在 `src/frontend/src/` |
| `test/` | 全部测试代码 | Go 测试在 `test/*.go`（独立 module + `replace`）；前端测试在 `test/frontend/*.spec.ts` |
| `scripts/` | 辅助脚本 | `build.sh` / `build.ps1` / `dev.sh` / `test.sh`；`scripts/docs/`（单源教程生成器） |
| `deploy/` + `Dockerfile` | 容器分发 | 多阶段构建非 root 镜像；宿主机端口仅映射 `127.0.0.1` |
| `doc/` | 文档 | `doc/ai/`（AI 向）、`doc/guide/`（开发向）、`doc/usage/`（使用教程单源）、`doc/prd/`（需求）、`doc/assets/`（图片） |
| `tmp/` | 临时文件、构建产物、日志 | 已 gitignore；**所有临时产物与日志只能放这里，且使用绝对路径** |

## 3. 编码硬约束

1. **单文件 ≤ 500 行**（含 `.go` / `.ts` / `.vue` / `.css` / `.sh`），超限必须拆分，不豁免。
2. **契约一致性（最高优先级）**：`info`、`sample`、`send`、`records`、`record`、`records_reset`、`logs`
   共 7 个工具在 **MCP、CLI、REST `/api/lab/*`、Web UI** 四处必须共用 `tools.Service.Call` 与同一存储，
   字段统一 `snake_case`。CLI 7 个工具子命令经 `POST /cli/v1/invoke`（命令名同工具名）调用，Web UI 的样例
   经 `GET /api/lab/sample` 调用（不得从浏览器带 `Origin` 调 `/mcp`）。修改任一端契约时，必须同步其余三端及测试。
3. **健壮性**：非法密文、空明文、超长载荷、错误密钥/IV/nonce 必须返回结构化 4xx JSON
   （`{"ok":false,"error":{"code","message",...}}`），**严禁 panic 或 5xx**；第三方 SM2 调用必须经过长度/前缀校验与 `recover` 防护。
4. **双轨语义**：检查台记录的是**线上真实密文字节**（未改包时与客户端发出字节 SHA-256 一致），
   `validation.decrypted_text` 记录服务端解出的明文；二者不可混淆。
5. **响应捕获顺序**：业务响应必须先完整写入内存 `captureWriter`，生成完整 `Record`（含响应状态码、
   字节数、SHA-256、体预览）并原子入库后，再 `flushTo(w)` 写出。严禁先入库后写响应体。
6. **SSRF 边界**：`send` 仅允许相对路径 `/api/lab/*`，`proxy_url` 仅允许回环地址，重定向 ≤6 跳且每跳校验，
   请求体 ≤1 MiB，超时 ≤30s，`wait_ms` ≤30000ms。不得放宽这些限制。
7. **默认不写注释**：仅在存在非显而易见的隐藏约束或变通方案时写一行短注释。
8. **UI 规范**：浅灰底 + 白卡；中文默认 + 英文可切换；Switch 开绿关灰；分段器选中实心绿；
   主操作深色按钮；搜索框带 `×` 清除；长帮助用点击 `ⓘ` 弹窗；空态图标水平垂直双居中；
   禁用按钮不降整体透明度；长哈希/密钥/路径带行内复制按钮且 `min-w-0 + break-all` 防溢出。

## 4. 验证门禁（提交前必跑）

```bash
./scripts/test.sh    # go vet + go test -race + 前端 vitest + vue-tsc + vite build
./scripts/build.sh   # 同步 dist 到 src/backend/web/dist 并产出 Linux/Windows 单二进制到 tmp/build/
```

- 修改后端逻辑：必须在 `test/` 补充或更新 Go 测试（含 REST 查询字符串与 MCP JSON 两条入口）；控制面变更须覆盖
  `test/cli_control_test.go` / `test/cli_client_test.go`（配置优先级、开关/Origin/回环/401/403/200、CLI 退出码）。
- 修改前端交互：必须在 `test/frontend/` 补充 Vitest 用例，并在**隔离浏览器上下文**（不占用用户个人浏览器标签）
  中对 `http://127.0.0.1:18090/` 做真实点击、截图与控制台零报错验收。
- 后台启动验证服务时：用 `nohup <abs-binary> > <abs-log> 2>&1 </dev/null &` 记录真实 PID，
  并用 `ss -ltnp | grep 18090` 核对监听 PID 与二进制 mtime，防止旧进程占用端口造成「假验证」。

## 5. 文档索引

- 产品需求：[doc/prd/2026-12-18-流水线靶场PRD.md](doc/prd/2026-12-18-流水线靶场PRD.md)
- AI 架构说明：[doc/ai/architecture.md](doc/ai/architecture.md)
- API / MCP / CLI 契约：[doc/ai/api-and-mcp-contract.md](doc/ai/api-and-mcp-contract.md)
- 场景与密钥参考：[doc/ai/scenarios-and-keys.md](doc/ai/scenarios-and-keys.md)
- 维护与排障：[doc/ai/maintenance-and-debugging.md](doc/ai/maintenance-and-debugging.md)
- 自动发版流水线：`.github/workflows/release.yml`（推 `v*` SemVer Tag 触发；Tag 基础版本须与 `crypto.Version` 和 `src/frontend/package.json` 一致，详见维护与排障 §2.5）
- 版本更新日志：[CHANGELOG.md](CHANGELOG.md)
- 人类使用教程：[doc/usage/quickstart.md](doc/usage/quickstart.md) · [scenarios.md](doc/usage/scenarios.md) · [automation.md](doc/usage/automation.md)
- 人类开发维护手册：[doc/guide/developer-guide.md](doc/guide/developer-guide.md)
