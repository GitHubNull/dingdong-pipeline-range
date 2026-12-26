package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

const DefaultEndpoint = "http://127.0.0.1:18090"
const DefaultTimeoutMs = 15000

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
	Endpoint       string
	EndpointSource string
	Pretty         bool
	Token          string
	TokenSource    string
	Timeout        time.Duration
	TimeoutSet     bool
}

type globalFlags struct {
	fs        *flag.FlagSet
	cmd       string
	endpoint  *string
	pretty    *bool
	token     *string
	tokenFile *string
	timeoutMs *int
}

func newGlobalFlags(cmd string) *globalFlags {
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	defaultEndpoint := envOr("DINGDONG_CLI_ENDPOINT", envOr("DINGDONG_LAB_ENDPOINT", DefaultEndpoint))
	g := &globalFlags{fs: fs, cmd: cmd}
	g.endpoint = fs.String("endpoint", defaultEndpoint, "运行中的靶场地址（环境变量 DINGDONG_CLI_ENDPOINT，兼容 DINGDONG_LAB_ENDPOINT）")
	fs.StringVar(g.endpoint, "e", defaultEndpoint, "同 --endpoint")
	g.pretty = fs.Bool("pretty", false, "人类可读输出（工具子命令输出摘要；其余输出缩进 JSON）")
	g.token = fs.String("token", "", "远程访问 token（也可用 DINGDONG_CLI_TOKEN）")
	g.tokenFile = fs.String("token-file", "", "从文件读取远程访问 token（也可用 DINGDONG_CLI_TOKEN_FILE）")
	defaultTimeout := DefaultTimeoutMs
	g.timeoutMs = &defaultTimeout
	if cmd != "send" {
		g.timeoutMs = fs.Int("timeout-ms", DefaultTimeoutMs, "HTTP 请求超时毫秒数")
	}
	return g
}

func (g *globalFlags) finish() (Options, *cliError) {
	seen := map[string]bool{}
	g.fs.Visit(func(f *flag.Flag) { seen[f.Name] = true })
	opts := Options{
		Endpoint:   strings.TrimRight(strings.TrimSpace(*g.endpoint), "/"),
		Pretty:     *g.pretty,
		Timeout:    time.Duration(*g.timeoutMs) * time.Millisecond,
		TimeoutSet: seen["timeout-ms"] && g.cmd != "send",
	}
	switch {
	case seen["endpoint"] || seen["e"]:
		opts.EndpointSource = "flag:--endpoint"
	case strings.TrimSpace(os.Getenv("DINGDONG_CLI_ENDPOINT")) != "":
		opts.EndpointSource = "env:DINGDONG_CLI_ENDPOINT"
	case strings.TrimSpace(os.Getenv("DINGDONG_LAB_ENDPOINT")) != "":
		opts.EndpointSource = "env:DINGDONG_LAB_ENDPOINT"
	default:
		opts.EndpointSource = "default"
	}
	if opts.Endpoint == "" {
		return opts, &cliError{code: "invalid_flags", message: "--endpoint 不能为空", exit: 2}
	}
	if *g.timeoutMs <= 0 {
		return opts, &cliError{code: "invalid_flags", message: "--timeout-ms 必须为正整数", exit: 2}
	}
	token, source, err := resolveClientToken(*g.token, *g.tokenFile)
	if err != nil {
		return opts, &cliError{code: "token_file_error", message: err.Error(), exit: 2}
	}
	opts.Token = token
	opts.TokenSource = source
	return opts, nil
}

func Run(args []string, stdout, stderr io.Writer) int {
	args = NormalizeArgs(args)
	if len(args) == 0 {
		printUsage(stderr)
		return 2
	}
	cmd := args[0]
	if cmd == "help" || cmd == "--help" || cmd == "-h" {
		printUsage(stdout)
		return 0
	}
	switch cmd {
	case "info", "sample", "send", "records", "record", "records_reset", "logs":
		return runToolCommand(cmd, args[1:], stdout, stderr)
	case "status":
		return runStatus(args[1:], stdout, stderr)
	case "invoke":
		return runInvoke(args[1:], stdout, stderr)
	case "token":
		return runToken(args[1:], stdout, stderr)
	case "doctor":
		return runDoctor(args[1:], stdout, stderr)
	default:
		writeCLIError(stderr, false, cliError{code: "unknown_command", message: fmt.Sprintf("未知子命令 %q", cmd), exit: 2})
		return 2
	}
}

func runToolCommand(cmd string, args []string, stdout, stderr io.Writer) int {
	g := newGlobalFlags(cmd)
	fs := g.fs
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
	}

	parseArgs := args
	var positional []string
	if cmd == "record" && len(parseArgs) > 0 && !strings.HasPrefix(parseArgs[0], "-") {
		positional = append(positional, parseArgs[0])
		parseArgs = parseArgs[1:]
	}
	if err := fs.Parse(parseArgs); err != nil {
		writeCLIError(stderr, *g.pretty, cliError{code: "invalid_flags", message: err.Error(), exit: 2})
		return 2
	}
	opts, cerr := g.finish()
	if cerr != nil {
		writeCLIError(stderr, opts.Pretty, *cerr)
		return cerr.exit
	}
	toolArgs := build()
	if cmd == "record" && len(positional) > 0 {
		if _, ok := toolArgs["id"].(string); !ok || toolArgs["id"] == "" {
			toolArgs["id"] = positional[0]
		}
	}

	res, cerr := invokeCommand(opts, cmd, toolArgs)
	if cerr != nil {
		writeCLIError(stderr, opts.Pretty, *cerr)
		return cerr.exit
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

type cliErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type cliErrorEnvelope struct {
	OK    bool         `json:"ok"`
	Error cliErrorBody `json:"error"`
}

func writeCLIError(stderr io.Writer, pretty bool, err cliError) {
	if err.code == "" {
		err.code = "command_failed"
	}
	enc := json.NewEncoder(stderr)
	if pretty {
		enc.SetIndent("", "  ")
	}
	_ = enc.Encode(cliErrorEnvelope{
		OK:    false,
		Error: cliErrorBody{Code: err.code, Message: err.message},
	})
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
