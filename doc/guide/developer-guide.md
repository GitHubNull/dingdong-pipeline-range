# 二次开发与维护手册

## 1. 技术栈与环境要求

| 组件 | 版本 / 说明 |
|---|---|
| Go | `1.26+`（后端 module 位于 `src/backend/`，测试 module 位于 `test/`） |
| Node.js | `24+`，包管理器 `pnpm` |
| 前端 | Vue `3.5` + Vite `6` + TypeScript `5.7` + Vitest `3`（jsdom） |
| 后端依赖 | `tjfoc/gmsm`（SM2/SM3/SM4）、`klauspost/compress`（zstd/deflate）、`andybalholm/brotli` |
| 分发形态 | Go `embed.FS` 内嵌 Vue 构建产物，产出 Linux / Windows 单文件二进制 |

## 2. 目录结构约定（不可随意变更）

```text
dingdong-pipeline-range/
├── src/
│   ├── backend/            # Go 源码（可导入普通包；仅 internal/buildinfo 例外）
│   │   ├── crypto/         # 对称/非对称/国密/摘要与公开常量
│   │   ├── codecs/         # 11 种编解码
│   │   ├── scenarios/      # S1–S14 业务、路由、元数据与样例
│   │   ├── store/          # 记录与日志内存环形缓冲 + 长轮询通知
│   │   ├── tools/          # 7 个工具（MCP/CLI/REST 共用核心）
│   │   ├── mcp/            # MCP Streamable HTTP 处理器
│   │   ├── control/        # 控制面访问策略（开关/Origin/回环/Bearer）+ /cli/v1/* + 审计
│   │   ├── cliconfig/      # CLI 配置 YAML/环境/参数优先级与校验
│   │   ├── internal/buildinfo/ # 构建 profile（dev 默认；发布注入 -X ...Mode=prod）
│   │   ├── server/         # HTTP 服务、捕获、诊断头、恢复中间件
│   │   ├── cli/            # 7 工具子命令 + status/doctor/invoke/token 客户端
│   │   └── web/            # embed.go + dist/（构建时由前端 dist 同步）
│   └── frontend/           # Vue 3 + Vite 工程
├── test/                   # 全部测试：Go（*_test.go）与前端（frontend/*.spec.ts）
├── scripts/                # build.sh / build.ps1 / dev.sh / test.sh 与 docs/（三格式教程生成器）
├── deploy/                 # docker-compose.yml（回环映射 + 只读文件系统加固）
├── Dockerfile              # 多阶段一体化镜像（前端构建 → Go 交叉编译 → 非 root Alpine）
├── .dockerignore           # 排除 tmp/、.git/、node_modules/ 与本地构建产物
├── doc/                    # ai/（AI 文档）、guide/（开发文档）、usage/（使用教程单源）、prd/、assets/
└── tmp/                    # 所有临时文件、日志与编译输出（已 gitignore）
```

**硬约束**：单个源文件不超过 **500 行**；修改代码前先阅读根目录 [AGENTS.md](../../AGENTS.md)。

## 3. 日常开发

### 3.1 一键开发模式

```bash
./scripts/dev.sh
```

- 启动后端 `127.0.0.1:18090`（日志写入 `tmp/logs/backend-dev.log`），退出时自动清理后端进程。
- 启动 Vite 开发服务器 `http://127.0.0.1:15190/`，自动将 `/api` 与 `/mcp` 代理到 `18090`，前端改动热更新。

### 3.2 测试门禁

```bash
./scripts/test.sh
```

依次执行：

1. `cd test && go vet ./...`
2. `cd test && go test -race -count=1 -v ./...`（完整日志落盘 `tmp/logs/go-test.log`）
3. `pnpm --dir src/frontend test`（Vitest：`api.spec.ts`、`components.spec.ts`、`views.spec.ts`）
4. `pnpm --dir src/frontend build`（`vue-tsc --noEmit` 严格类型检查 + `vite build`）

> 注意：`vite.config.ts` 中的 `server.fs.allow: ['../..']` 与 `@vue/test-utils` 别名是跨目录加载 `test/frontend/` 的必要条件，请勿删除。

## 4. 构建单二进制

### Linux（同时交叉编译 Windows 包）

```bash
./scripts/build.sh
```

流程：`vue-tsc + vite build` → 清空并同步 `src/frontend/dist/` 到 `src/backend/web/dist/` →
`CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X dingdong-pipeline-range/backend/internal/buildinfo.Mode=prod"` 生成：

- `tmp/build/dingdong-pipeline-range`（Linux amd64，约 8.9 MB）
- `tmp/build/dingdong-pipeline-range.exe`（Windows amd64，约 9.1 MB）

### Windows 本机打包

在 Windows PowerShell 中执行：

```powershell
.\scripts\build.ps1
# 产物：tmp\build\dingdong-pipeline-range.exe
```

## 4.5 GitHub Actions 自动发版

仓库内置 `.github/workflows/release.yml`（配合 `.github/scripts/gen-release-notes.sh`）：

1. **触发方式**：
   - 推送语义化版本 Tag：`'v[0-9]+.[0-9]+.[0-9]+*'`（如 `v0.1.0`、`v0.2.0-beta.1`）。
   - 手动 `workflow_dispatch`：输入已存在的 `tag`，可选 `dry_run=true`（跑完门禁、构建与冒烟但不建 Release）。
2. **流水线阶段**：
   - `validate`：bash POSIX ERE 严格校验 SemVer（拒绝 `v0.1.0-beta.01` 等前导零预发布段），先剥离 `+build` 再判断是否预发布；同时强制校验 Tag 基础版本与 `src/backend/crypto/keys.go` 的 `Version`、`src/frontend/package.json` 的 `version` 三者一致。
   - `verify`：在干净 `ubuntu-latest` 环境执行 `./scripts/test.sh`（Go `-race` + Vitest + `vue-tsc` + `vite build`）。
   - `build`：交叉编译 `linux-amd64`（`.tar.gz`）与 `windows-amd64`（`.zip`），压缩包内为独立目录（含二进制、README、CHANGELOG、LICENSE、中英文免责声明与 `doc/usage/`）；Linux 包额外执行**解包零配置裸跑冒烟**（启动 18099 → 首页 `<div id="app">` → S1 样例发送 → 校验响应字节 SHA-256 与检查台记录一致）。
   - `docs`：以 `doc/usage/*.md` + `DISCLAIMER.md` 为单源，通过 `scripts/docs/build_guide.mjs` 合成 Markdown 与自包含 HTML（内嵌 Noto Sans CJK SC 子集化 WOFF2 与样式图标，强制校验零外部资源加载），再用无头 Chrome（禁外联参数）打印 A4 PDF，并用 `pdffonts` / `pdftotext` 强制校验 PDF 已嵌入 CJK 字体且中文可提取。若教程新增生僻字触发缺字报错，执行 `node scripts/docs/update-font.mjs` 重新生成 `scripts/docs/fonts/` 子集。
   - `docker`：通过 `docker/build-push-action@v7` 构建 `linux/amd64` + `linux/arm64` 一体化镜像并推送 GHCR（正式版附带 `latest`/主次版本 Tag，预发布仅推完整 Tag）；随后按 digest 拉取镜像，在只读文件系统 + 非 root 容器内完成 S1 端到端冒烟，并产出锁定版本 Tag 的 `docker-compose.yml` 与镜像 digest 文件。
   - `release`：汇总全部产物生成 `SHA256SUMS.txt`，按 Conventional Commits 生成中文分组 Release Notes，通过 `softprops/action-gh-release@v3` 发布（预发布 Tag 自动标记 `prerelease`）。
3. **本地构建文档与镜像**：
   ```bash
   (cd scripts/docs && npm ci && node build_guide.mjs --version 0.3.0 --out ../../tmp/guide)
   docker build -t dingdong-pipeline-range:local .
   ```
4. **发版操作**：
   ```bash
   # 先同步 crypto.Version、src/frontend/package.json 与 CHANGELOG.md，提交并推送 main
   git tag -a vX.Y.Z -m "vX.Y.Z"
   git push origin vX.Y.Z
   ```
   > 修改工作流后可用 `gh workflow run release.yml --ref main -f tag=<已有tag> -f dry_run=true` 在远端干净环境预演。

## 5. 发布前验收清单

1. `./scripts/test.sh` 全绿，确认无 data race、无 TypeScript 报错。
2. `./scripts/build.sh` 成功，检查二进制修改时间为当前时间。
3. 启动新二进制并用 `ss -ltnp | grep 18090`（Windows 用 `netstat -ano | findstr 18090`）确认监听 PID 就是刚启动的进程。
4. 在隔离浏览器中验收黄金路径：
   - 实验台 S1 点击「发送样例请求」→ HTTP 200 且提示「与发出字节一致」。
   - 检查台出现 `rec-000001`（请求 88 B / 响应 152 B），打开详情弹窗能看到明文与 HEX/UTF-8 切换。
   - 「MCP / CLI 接入」页正常展示配置；切换 `EN`/`中` 无异常；浏览器控制台零 error / warn。
5. 运行一次 CLI 冒烟：`records_reset → sample → send → records --scenario s1 --wait-ms 5000 → logs → record → records_reset`（覆盖「先发后等」长轮询）；
   dev 构建默认开启控制面，prod 构建需在服务端加 `--cli on`（远程再配置 token）。
6. 本地运行 `node scripts/docs/build_guide.mjs` 与 `docker build`，确认 HTML 无外部资源加载、PDF 为 A4 且 `pdffonts` 含已嵌入的 `NotoSansCJKsc` 字体（不能只看本机预览，本机装有 CJK 字体可能掩盖 CI 缺字体问题），容器以 `10001:10001` 健康运行。
7. 若变更了接口、场景或目录，同步更新 `README.md`、`AGENTS.md`、`doc/ai/*`、`doc/usage/*` 与 `doc/guide/*`。

## 6. 设计取舍备忘

- **为什么不用 `internal/`？** 用户要求所有测试代码独立放在仓库根目录 `/test/` 下；Go 的 `internal/` 会阻止外部模块导入，
  因此后端采用可导出的普通包结构，并通过 `test/go.mod` 的 `replace` 引用。唯一例外是 `src/backend/internal/buildinfo`：
  仅由后端包读取构建 profile（发布 ldflags 注入 `Mode=prod`），外部测试不导入。
- **为什么 `go:embed` 需要同步 `dist`？** Go 不允许 `embed` 引用包目录之外的文件（`../../frontend/dist`），
  因此构建脚本会将前端产物复制到 `src/backend/web/dist/`；该目录除 `.gitkeep` 外均被 gitignore。
- **为什么 `send` 不提供任意 URL？** 靶场仅用于本机流水线验证。将目标限制为 `/api/lab/*` 且代理限制为回环地址，
  可避免被滥用为 SSRF 跳板，同时完整覆盖「客户端 → 叮咚代理 → 靶场」的测试链路。
