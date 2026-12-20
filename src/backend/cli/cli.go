package cli

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const DefaultEndpoint = "http://127.0.0.1:18090"

type kvFlags map[string]string

func (k kvFlags) String() string { return fmt.Sprint(map[string]string(k)) }
func (k kvFlags) Set(v string) error {
	sep := "="
	if strings.Contains(v, ":") && !strings.Contains(v, "=") {
		sep = ":"
	}
	idx := strings.Index(v, sep)
	if idx <= 0 {
		return fmt.Errorf("须为 key=value 或 key: value 形式: %q", v)
	}
	k[strings.TrimSpace(v[:idx])] = strings.TrimSpace(v[idx+len(sep):])
	return nil
}

type Options struct {
	Endpoint string
	Pretty   bool
}

func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stderr)
		return 2
	}
	cmd := args[0]
	if cmd == "help" || cmd == "--help" || cmd == "-h" {
		printUsage(stdout)
		return 0
	}
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	endpoint := fs.String("endpoint", envOr("DINGDONG_LAB_ENDPOINT", DefaultEndpoint), "运行中的靶场地址")
	pretty := fs.Bool("pretty", false, "输出人类可读摘要（默认输出机器可读 JSON）")
	fs.StringVar(endpoint, "e", *endpoint, "同 --endpoint")

	var build func() map[string]any
	query := kvFlags{}
	headers := kvFlags{}

	switch cmd {
	case "info":
		scenario := fs.String("scenario", "", "场景 ID 过滤")
		build = func() map[string]any { return compactMap(map[string]any{"scenario": *scenario}) }
	case "sample":
		scenario := fs.String("scenario", "", "场景 ID（s1–s14，必填）")
		alg := fs.String("algorithm", "", "算法/方案")
		enc := fs.String("encoding", "", "base64|hex")
		order := fs.String("order", "", "c1c3c2|c1c2c3")
		variant := fs.String("variant", "", "子端点/模式")
		codec := fs.String("codec", "", "S5 编解码器")
		msg := fs.String("message", "", "自定义消息")
		build = func() map[string]any {
			return compactMap(map[string]any{"scenario": *scenario, "algorithm": *alg, "encoding": *enc, "order": *order, "variant": *variant, "codec": *codec, "message": *msg})
		}
	case "send":
		method := fs.String("method", "GET", "HTTP 方法")
		pathArg := fs.String("path", "", "靶场 /api/lab/* 路径（必填）")
		body := fs.String("body", "", "请求体文本")
		bodyB64 := fs.String("body-base64", "", "base64 编码的二进制请求体")
		proxy := fs.String("proxy", "", "本机回环代理地址，如 http://127.0.0.1:8080")
		follow := fs.Bool("follow-redirects", false, "跟随重定向（最多 6 跳）")
		timeout := fs.Int("timeout-ms", 10000, "超时毫秒数（≤30000）")
		fs.Var(query, "query", "查询参数 key=value（可重复）")
		fs.Var(headers, "header", "请求头 Key:Value（可重复）")
		build = func() map[string]any {
			m := map[string]any{
				"method": *method, "path": *pathArg, "query": map[string]string(query), "headers": map[string]string(headers),
				"proxy_url": *proxy, "follow_redirects": *follow, "timeout_ms": *timeout, "body": *body, "body_encoding": "text",
			}
			if *bodyB64 != "" {
				m["body"] = *bodyB64
				m["body_encoding"] = "base64"
			}
			return m
		}
	case "records":
		scenario := fs.String("scenario", "", "场景过滤")
		limit := fs.Int("limit", 20, "返回条数（≤200）")
		sinceID := fs.String("since-id", "", "仅返回该记录之后的新记录")
		valOK := fs.String("validation-ok", "", "true|false 按校验结论过滤")
		waitMs := fs.Int("wait-ms", 0, "长轮询毫秒数（0–30000）")
		build = func() map[string]any {
			m := map[string]any{"scenario": *scenario, "limit": *limit, "since_id": *sinceID, "wait_ms": *waitMs}
			if *valOK != "" {
				m["validation_ok"] = strings.EqualFold(*valOK, "true")
			}
			return m
		}
	case "record":
		id := fs.String("id", "", "记录 ID")
		build = func() map[string]any {
			if *id == "" && fs.NArg() > 0 {
				return map[string]any{"id": fs.Arg(0)}
			}
			return map[string]any{"id": *id}
		}
	case "records_reset":
		build = func() map[string]any { return map[string]any{} }
	case "logs":
		level := fs.String("level", "", "debug|info|warn|error")
		scenario := fs.String("scenario", "", "场景过滤")
		recordID := fs.String("record-id", "", "记录 ID 过滤")
		limit := fs.Int("limit", 50, "返回条数（≤500）")
		sinceSeq := fs.Int("since-seq", 0, "起始 seq")
		waitMs := fs.Int("wait-ms", 0, "长轮询毫秒数（0–30000）")
		build = func() map[string]any {
			return compactMap(map[string]any{"level": *level, "scenario": *scenario, "record_id": *recordID, "limit": *limit, "since_seq": *sinceSeq, "wait_ms": *waitMs})
		}
	default:
		writeCLIError(stdout, stderr, *pretty, "unknown_command", fmt.Sprintf("未知子命令 %q", cmd))
		return 2
	}

	parseArgs := args[1:]
	var positional []string
	if cmd == "record" && len(parseArgs) > 0 && !strings.HasPrefix(parseArgs[0], "-") {
		positional = append(positional, parseArgs[0])
		parseArgs = parseArgs[1:]
	}
	if err := fs.Parse(parseArgs); err != nil {
		writeCLIError(stdout, stderr, *pretty, "invalid_flags", err.Error())
		return 2
	}
	toolArgs := build()
	if cmd == "record" && len(positional) > 0 {
		if _, ok := toolArgs["id"].(string); !ok || toolArgs["id"] == "" {
			toolArgs["id"] = positional[0]
		}
	}

	opts := Options{Endpoint: strings.TrimRight(*endpoint, "/"), Pretty: *pretty}
	res, err := callTool(opts, cmd, toolArgs)
	if err != nil {
		writeCLIError(stdout, stderr, opts.Pretty, err.code, err.message)
		return 1
	}
	if opts.Pretty {
		printPretty(stdout, cmd, res)
	} else {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(res)
	}
	return 0
}

type cliError struct {
	code    string
	message string
}

func callTool(opts Options, name string, args map[string]any) (map[string]any, *cliError) {
	payload := map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "tools/call",
		"params": map[string]any{"name": name, "arguments": args},
	}
	raw, _ := json.Marshal(payload)
	timeout := 15 * time.Second
	if wm, ok := args["wait_ms"].(int); ok && wm > 0 {
		timeout = time.Duration(wm)*time.Millisecond + 10*time.Second
	}
	client := &http.Client{Timeout: timeout, Transport: &http.Transport{Proxy: nil}}
	resp, err := client.Post(opts.Endpoint+"/mcp", "application/json", bytes.NewReader(raw))
	if err != nil {
		return nil, &cliError{"connection_failed", fmt.Sprintf("无法连接靶场 %s（请先启动 serve）: %v", opts.Endpoint, err)}
	}
	defer resp.Body.Close()
	var rpcResp struct {
		Result struct {
			IsError           bool           `json:"isError"`
			StructuredContent map[string]any `json:"structuredContent"`
		} `json:"result"`
		Error *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rpcResp); err != nil {
		return nil, &cliError{"invalid_response", "靶场返回了非 JSON-RPC 响应"}
	}
	if rpcResp.Error != nil {
		return nil, &cliError{fmt.Sprintf("rpc_%d", rpcResp.Error.Code), rpcResp.Error.Message}
	}
	if rpcResp.Result.IsError {
		code, msg := "tool_error", "工具调用失败"
		if em, ok := rpcResp.Result.StructuredContent["error"].(map[string]any); ok {
			if c, ok := em["code"].(string); ok {
				code = c
			}
			if m, ok := em["message"].(string); ok {
				msg = m
			}
		}
		return nil, &cliError{code, msg}
	}
	if rpcResp.Result.StructuredContent == nil {
		return map[string]any{}, nil
	}
	return rpcResp.Result.StructuredContent, nil
}

func writeCLIError(stdout, stderr io.Writer, pretty bool, code, msg string) {
	if pretty {
		fmt.Fprintf(stderr, "错误 [%s]: %s\n", code, msg)
		return
	}
	_ = json.NewEncoder(stdout).Encode(map[string]any{"error": map[string]any{"code": code, "message": msg}})
}

func compactMap(in map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range in {
		if s, ok := v.(string); ok && s == "" {
			continue
		}
		out[k] = v
	}
	return out
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func printUsage(w io.Writer) {
	fmt.Fprint(w, `叮咚流水线靶场 CLI / 服务入口

用法:
  dingdong-pipeline-range [serve] [--host 127.0.0.1] [--port 18090]   启动靶场服务（默认命令）
  dingdong-pipeline-range <tool> [flags]                              调用调试工具（默认输出 JSON）

全局工具参数:
  --endpoint, -e <url>   运行中的靶场地址（默认 http://127.0.0.1:18090，环境变量 DINGDONG_LAB_ENDPOINT）
  --pretty               输出人类可读摘要

7 个调试子命令（与 MCP 工具一一对应）:
  info           [--scenario s1]
  sample         --scenario s1 [--algorithm aes-128-cbc] [--encoding base64|hex] [--order c1c3c2|c1c2c3] [--variant v] [--codec c]
  send           --method POST --path /api/lab/... [--query k=v] [--header 'K:V'] [--body text | --body-base64 b64] [--proxy http://127.0.0.1:8080] [--follow-redirects] [--timeout-ms 10000]
  records        [--scenario s1] [--limit 20] [--since-id rec-000001] [--validation-ok true|false] [--wait-ms 5000]
  record         <id> | --id rec-000001
  records_reset
  logs           [--level warn] [--scenario s1] [--record-id id] [--limit 50] [--since-seq 0] [--wait-ms 5000]
`)
}
