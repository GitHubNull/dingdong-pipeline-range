# 维护、扩展与排障指南（AI 向）

## 1. 常见扩展操作

### 新增业务场景或端点
1. 在 `src/backend/scenarios/` 新建或编辑 `sX.go`，实现 `func(in *Input) (*Output, *laberr.Error)`。
2. 在 `router.go` 的 `Match` 中注册方法与路径模式，并在 `registry.go` 的 `catalog` 添加 `ScenarioMeta`
   （端点、参数、叮咚配置步骤、预期现象）。
3. 在 `samples.go` 的 `BuildSample` 中增加样例分支，确保 `expected.wire_body_sha256` 与实际发出字节一致。
4. 在 `test/scenarios_test.go` 增加成功与失败分支测试，并校验存储记录中的 `ResponseBytes` / `ResponseBodySHA256`。
5. 前端实验台会自动从 `/api/lab/meta` 渲染新场景卡片；若场景需要专用选择器，在 `ScenarioCard.vue` 中按 `scenario.id` 增加配置（注意单文件 ≤500 行）。

### 新增对称算法或编解码器
- 对称算法：在 `crypto/symmetric.go` 实现并加入 `SymmetricAlgorithms`，补充错误密钥/IV/nonce/篡改测试。
- 编解码器：在 `codecs/codecs.go` 的 `Encode` / `Decode` 中实现。**流式压缩 writer 必须先 `w.Close()` 再读取 `buf.Bytes()`**，
  否则尾部数据未 flush 会导致 `unexpected EOF` 或空输出。

### 新增 MCP / CLI 工具（需用户确认契约变更）
1. 在 `tools/registry.go` 的 `toolNames`、`Definitions()` 与 `dispatch` 中注册，并编写 JSON Schema 与参数边界校验。
2. 在 `cli/cli.go` 增加同名子命令（保持 1:1，默认经 `POST /cli/v1/invoke` 调用），更新 `test/mcp_cli_test.go`
   的名称列表与一致性断言；控制面相关改动同步 `test/cli_control_test.go` / `test/cli_client_test.go`。
3. 同步更新 `AccessView.vue`、`doc/ai/api-and-mcp-contract.md`、`doc/usage/automation.md` 与 `README.md`。

## 2. 测试规约

- **Go 测试位置**：全部放在 `/test/`（`module dingdong-pipeline-range/test`，`replace dingdong-pipeline-range/backend => ../src/backend`）。
  后端包保持可导出，唯一例外是 `src/backend/internal/buildinfo`（发布构建 ldflags 注入 profile，外部测试不导入）。
- **运行命令**：
  ```bash
  ./scripts/test.sh                                  # 完整门禁（含 -race、vitest、vue-tsc、vite build）
  (cd test && go test -race -run TestScenarioS1ToS3 -v ./...)
  (cd src/frontend && pnpm exec vitest run --config vite.config.ts)
  ```
- **前端 Vitest 配置要点**：
  - `vite.config.ts` 必须保留 `server.fs.allow: ['../..']`，否则 Vite 拒绝加载 `../../test/frontend/*.spec.ts`。
  - `@vue/test-utils` 通过 `resolve.alias` 指向 `vue-test-utils.esm-bundler.mjs`，`tsconfig.json` 通过 `paths` 映射类型。
  - `<Teleport to="body">` 渲染的弹窗须用 `document.body.querySelector(...)` 触发事件，不能用 `wrapper.find(...)`。

## 2.5 发版流水线（GitHub Actions）

- **工作流**：`.github/workflows/release.yml`；Release Notes 脚本：`.github/scripts/gen-release-notes.sh`；教程生成器：`scripts/docs/build_guide.mjs`；镜像定义：根目录 `Dockerfile` 与 `deploy/docker-compose.yml`。
- **构建 profile 注入**：`scripts/build.sh`、`scripts/build.ps1`、`Dockerfile` 与 `.github/workflows/release.yml` 的 `go build` 均通过
  `-ldflags "-s -w -X dingdong-pipeline-range/backend/internal/buildinfo.Mode=prod"` 注入 `prod`；`go run` / `scripts/dev.sh` 保持 `dev`。
  prod 构建默认关闭 `/mcp` 与 `/cli/v1/*`，因此 Release 解包冒烟与 Docker 冒烟必须显式带 `--cli on`（Docker 走宿主机映射时还需
  `--cli-remote` + `DINGDONG_CLI_TOKEN`，≥16 位）。
- **改版本发版三步**：同步 `src/backend/crypto/keys.go` 的 `Version`、`src/frontend/package.json` 与 `scripts/docs/package.json` 的 `version`（前两者必须等于 Tag 去掉 `v`/预发布/`+build` 后的基础版本，否则 `validate` job 拒绝）→ 更新 `CHANGELOG.md` 与 `doc/usage/*.md` 并推送主分支 → 打附注 Tag `git tag -a vX.Y.Z` 并推送。
- **本地预检**：
  - 工作流：用 PyYAML 提取所有 `run:` 块执行 `bash -n`，并检查 `.github/scripts/*.sh`；远端可用 `gh workflow run release.yml --ref main -f tag=<已有tag> -f dry_run=true` 完整预演。
  - 三格式教程：`(cd scripts/docs && npm ci && node build_guide.mjs --version X.Y.Z --out ../../tmp/guide)`，再用无头 Chrome `--print-to-pdf` 输出 A4 PDF，并用 `pdffonts` / `pdftotext` 确认 CJK 字体已嵌入。新增生僻字导致子集缺字时运行 `node scripts/docs/update-font.mjs`。
  - 一体化镜像：`docker build -t dingdong-pipeline-range:local .`，运行时须 `-p 127.0.0.1:18090:18090`（容器内 `0.0.0.0` 仅供映射，宿主机严禁绑定非回环地址）。
- **权限边界**：顶层 `permissions: contents: read`；仅 `docker` job 额外声明 `packages: write`，`release` job 声明 `contents: write`，均使用内置 `GITHUB_TOKEN`，仓库无需配置任何 PAT 或第三方 Secret。

## 3. 历史缺陷与防复发检查单

| 现象 | 根因 | 防护规则 |
|---|---|---|
| 检查台记录响应恒为 `0 B`、302 变 200 | `buildRecord` 在 `cw.Write(out.Body)` 之前执行 | 必须先写满内存 `captureWriter` → `buildRecord` → `Records.Add` → `flushTo` |
| 检查台空白且日志刷 `invalid_params` | REST query 全是字符串，`limit="200"` 被 `intArg` 判为 -1 | `queryArgs` 对 `limit/wait_ms/since_seq/validation_ok` 做类型转换；测试须覆盖 REST query 入口 |
| 纯 hex 的 RSA DER 被当作 base64 解析导致 nil key panic | 长度为 4 倍数的 hex 也是合法 base64 字符集 | `keyCandidates` 按 PEM → hex → base64 顺序尝试 ASN.1 解析，并对 nil key 显式拦截 |
| `gmsm` SM2 空明文死循环 / 短密文 panic | 上游库未做长度检查 | `SM2Encrypt` 拒绝空明文；`SM2Decrypt` 校验 `len≥97 && wire[0]==0x04` 并 `defer recover()` |
| 压缩编解码输出为空或截断 | `return buf.Bytes(), w.Close()` 先取切片后 flush | 先 `if err := w.Close(); err != nil { return nil, err }`，再 `return buf.Bytes(), nil` |
| `logs --wait-ms` 提前返回 `timed_out:false` | 非匹配级别日志唤醒了等待者 | `toolLogs` 在截止时间前循环 `Wait` + 重新 `Query`，直到有匹配日志或超时 |
| 请求已入库后 `records --wait-ms` 仍返回空并等到超时 | `wait_ms > 0` 时先把 `sinceSeq` 设为当前最大 `seq`，跳过了已有匹配记录 | 先查已有匹配记录，命中立即返回；未命中才以查询前水位 `CurrentSeq()` 阻塞等待新记录；测试须同时覆盖「先等后发」与「先发后等」 |
| 重启后浏览器仍连到旧逻辑 | `setsid` fork 导致 pidfile 记录的是包装进程 PID，旧进程占着 18090 | 用 `nohup <abs-bin> > <abs-log> 2>&1 </dev/null &`，并用 `ss -ltnp` 核对监听 PID 与二进制 mtime |
| 干净克隆 `go vet` / `go test` 报 `pattern dist: cannot embed directory dist: contains no embeddable files` | `//go:embed dist` 忽略 `.gitkeep` 等点文件，本地残留的构建产物掩盖了空目录问题 | 使用 `//go:embed all:dist`；CI 先在前端构建前跑 Go 门禁，保留干净克隆编译路径覆盖 |
| 发布的 PDF 中文全是方框，但本机生成正常 | `ubuntu-latest` 无 CJK 字体，Chrome 回退到 Liberation Sans 把汉字烘成 `.notdef`；本机装有 Noto CJK 造成假正常 | 将 Noto Sans CJK SC 子集 WOFF2（Regular/Bold）内嵌进 HTML `@font-face`；构建时校验 `charset.json` 全覆盖；CI 用 `pdffonts` + `pdftotext` 强制拦截无 CJK 字体的 PDF |

## 4. 线上联调排障

1. **叮咚历史显示明文，但检查台 `body_sha256` 与客户端发出密文不一致？**
   - 检查是否在拦截队列中修改过请求体（哪怕只改空白），或请求 `preSend` 图改变了字段顺序/编码。
2. **配置流水线后靶场返回 400 `decrypt_failed`？**
   - 先关闭叮咚总开关直连靶场，用 `sample` + `send` 验证裸链路 200；再逐项核对 `keyEncoding/ivEncoding`
     （S1 为 `hex`）、`inputEncoding=base64`、`outputEncoding=raw` 以及钩子顺序（S5-B）。
3. **MCP 客户端连不上 `/mcp`？**
   - 确认使用 Streamable HTTP（URL 方式）而非 stdio；确认靶场进程正在监听 `18090`（`curl http://127.0.0.1:18090/api/lab/health`）。
   - `403 cli_disabled`：prod/Release/Docker 构建默认关闭控制面，改用 `--cli on` 或 `DINGDONG_CLI=1` 启动。
   - `403 origin_forbidden`：请求携带了 `Origin` 头（浏览器/某些客户端会带）；控制面一律拒绝，改用 CLI/非浏览器客户端。
   - `401 unauthorized` / `403 forbidden`：非回环对端需 `--cli-remote`（或 `DINGDONG_CLI_REMOTE=1`/配置 `remoteEnabled: true`）
     与去空白后长度 ≥16 的 token，并携带 `Authorization: Bearer <token>`；核验 `r.RemoteAddr` 而非 `X-Forwarded-For`。
   - 用 `./dingdong-pipeline-range doctor --pretty` 可查看 endpoint/token 来源、连通性与鉴权结果；审计日志见 stderr `[cli-audit]`。
