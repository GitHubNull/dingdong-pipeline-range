package cli

import (
	"fmt"
	"io"
)

func printUsage(w io.Writer) {
	fmt.Fprint(w, `叮咚流水线靶场 CLI / 服务入口

用法:
  dingdong-pipeline-range [serve] [--host 127.0.0.1] [--port 18090]   启动靶场服务（默认命令）
  dingdong-pipeline-range <command> [flags]                            调用工具或控制面（默认输出 JSON）

全局参数:
  --endpoint, -e <url>   运行中的靶场地址（默认 http://127.0.0.1:18090）
                         环境变量: DINGDONG_CLI_ENDPOINT（兼容回退 DINGDONG_LAB_ENDPOINT）
  --pretty               工具子命令输出摘要；其余子命令输出缩进 JSON
  --token <token>        远程访问 token（也可用 DINGDONG_CLI_TOKEN / DINGDONG_CLI_TOKEN_FILE）
  --token-file <path>    从文件读取远程访问 token
  --timeout-ms <ms>      HTTP 请求超时毫秒数（默认 15000）

服务端控制面参数（serve）:
  --cli auto|on|off      CLI 控制面与 /mcp 开关（dev 默认 on，prod 默认 off；也可用 DINGDONG_CLI）
  --cli-config <path>    YAML 配置路径（默认 <UserConfigDir>/dingdong/pipeline-range/cli.yaml）
  --cli-remote           开启非回环远程访问（须同时提供长度 ≥16 的 token）
  --cli-token <token>    远程访问 token（也可用 DINGDONG_CLI_TOKEN）
  --cli-token-file <p>   从文件读取远程访问 token

7 个调试子命令（与 MCP 工具一一对应，经 /cli/v1/invoke 调用）:
  info           [--scenario s1]
  sample         --scenario s1 [--algorithm aes-128-cbc] [--encoding base64|hex] [--order c1c3c2|c1c2c3] [--variant v] [--codec c]
  send           --method POST --path /api/lab/... [--query k=v] [--header 'K:V'] [--body text | --body-base64 b64] [--proxy http://127.0.0.1:8080] [--follow-redirects] [--timeout-ms 10000]
  records        [--scenario s1] [--limit 20] [--since-id rec-000001] [--validation-ok true|false] [--wait-ms 5000]
  record         <id> | --id rec-000001
  records_reset
  logs           [--level warn] [--scenario s1] [--record-id id] [--limit 50] [--since-seq 0] [--wait-ms 5000]

控制面辅助子命令:
  status                                        读取 /cli/v1/status（版本、profile、cliEnabled、commands）
  invoke <command> [--args '<json>'|@file|-]    通用调用入口（7 个工具命令）
  doctor                                        输出 JSON 自检（endpoint 来源、token 来源、连通性、鉴权、version 等）
  token                                         离线生成 32 字节随机 token（base64url 无填充）

退出码: 0 成功 | 1 服务端/命令错误 | 2 参数或未知命令 | 3 鉴权或远程拒绝 | 4 连接/超时
`)
}
