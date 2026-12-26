package cli

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

func writeJSONResult(w io.Writer, pretty bool, v any) {
	enc := json.NewEncoder(w)
	if pretty {
		enc.SetIndent("", "  ")
	}
	_ = enc.Encode(v)
}

func runStatus(args []string, stdout, stderr io.Writer) int {
	g := newGlobalFlags("status")
	if err := g.fs.Parse(args); err != nil {
		writeCLIError(stderr, *g.pretty, cliError{code: "invalid_flags", message: err.Error(), exit: 2})
		return 2
	}
	opts, cerr := g.finish()
	if cerr != nil {
		writeCLIError(stderr, opts.Pretty, *cerr)
		return cerr.exit
	}
	res, _, cerr := fetchStatus(opts)
	if cerr != nil {
		writeCLIError(stderr, opts.Pretty, *cerr)
		return cerr.exit
	}
	writeJSONResult(stdout, opts.Pretty, res)
	return 0
}

func runInvoke(args []string, stdout, stderr io.Writer) int {
	g := newGlobalFlags("invoke")
	argsJSON := "{}"
	g.fs.StringVar(&argsJSON, "args", "{}", "命令参数 JSON：'<json>' | @file | -（从 stdin 读取）")
	parseArgs := args
	var command string
	if len(parseArgs) > 0 && !strings.HasPrefix(parseArgs[0], "-") {
		command = parseArgs[0]
		parseArgs = parseArgs[1:]
	}
	if err := g.fs.Parse(parseArgs); err != nil {
		writeCLIError(stderr, *g.pretty, cliError{code: "invalid_flags", message: err.Error(), exit: 2})
		return 2
	}
	if command == "" && g.fs.NArg() > 0 {
		command = g.fs.Arg(0)
	}
	opts, cerr := g.finish()
	if cerr != nil {
		writeCLIError(stderr, opts.Pretty, *cerr)
		return cerr.exit
	}
	command = strings.TrimSpace(command)
	if command == "" {
		writeCLIError(stderr, opts.Pretty, cliError{
			code: "invalid_flags", message: "缺少命令名，用法：invoke <command> [--args '<json>' | --args @file | --args -]", exit: 2,
		})
		return 2
	}
	toolArgs, cerr := loadInvokeArgs(argsJSON)
	if cerr != nil {
		writeCLIError(stderr, opts.Pretty, *cerr)
		return cerr.exit
	}
	res, cerr := invokeCommand(opts, command, toolArgs)
	if cerr != nil {
		writeCLIError(stderr, opts.Pretty, *cerr)
		return cerr.exit
	}
	writeJSONResult(stdout, opts.Pretty, res)
	return 0
}

func loadInvokeArgs(spec string) (map[string]any, *cliError) {
	spec = strings.TrimSpace(spec)
	var raw []byte
	switch {
	case spec == "":
		return map[string]any{}, nil
	case spec == "-":
		b, err := io.ReadAll(os.Stdin)
		if err != nil {
			return nil, &cliError{code: "invalid_args", message: "读取 stdin 参数失败: " + err.Error(), exit: 2}
		}
		raw = b
	case strings.HasPrefix(spec, "@"):
		path := strings.TrimSpace(strings.TrimPrefix(spec, "@"))
		if path == "" {
			return nil, &cliError{code: "invalid_args", message: "--args @file 缺少文件路径", exit: 2}
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, &cliError{code: "invalid_args", message: fmt.Sprintf("读取参数文件 %s 失败: %v", path, err), exit: 2}
		}
		raw = b
	default:
		raw = []byte(spec)
	}
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return map[string]any{}, nil
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, &cliError{code: "invalid_args", message: "参数须为 JSON 对象: " + err.Error(), exit: 2}
	}
	if out == nil {
		out = map[string]any{}
	}
	return out, nil
}

func runToken(args []string, stdout, stderr io.Writer) int {
	g := newGlobalFlags("token")
	if err := g.fs.Parse(args); err != nil {
		writeCLIError(stderr, *g.pretty, cliError{code: "invalid_flags", message: err.Error(), exit: 2})
		return 2
	}
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		writeCLIError(stderr, *g.pretty, cliError{code: "random_failed", message: "生成随机 token 失败: " + err.Error(), exit: 1})
		return 1
	}
	token := base64.RawURLEncoding.EncodeToString(buf)
	writeJSONResult(stdout, *g.pretty, map[string]any{"ok": true, "token": token})
	return 0
}

func runDoctor(args []string, stdout, stderr io.Writer) int {
	g := newGlobalFlags("doctor")
	if err := g.fs.Parse(args); err != nil {
		writeCLIError(stderr, *g.pretty, cliError{code: "invalid_flags", message: err.Error(), exit: 2})
		return 2
	}
	opts, cerr := g.finish()
	if cerr != nil {
		writeCLIError(stderr, opts.Pretty, *cerr)
		return cerr.exit
	}
	diag := map[string]any{
		"ok":              false,
		"endpoint":        opts.Endpoint,
		"endpointSource":  opts.EndpointSource,
		"tokenSource":     opts.TokenSource,
		"tokenConfigured": opts.Token != "",
		"name":            "",
		"version":         "",
		"profile":         "",
		"cliEnabled":      false,
		"commands":        []string{},
	}
	healthStatus, healthErr := checkHealth(opts)
	if healthErr != nil {
		diag["connectivity"] = map[string]any{"ok": false, "status": 0, "error": healthErr.message}
		diag["auth"] = map[string]any{"ok": false, "status": 0, "error": "连通性检查失败，未执行鉴权检查", "code": ""}
		writeJSONResult(stdout, opts.Pretty, diag)
		writeCLIError(stderr, opts.Pretty, *healthErr)
		return healthErr.exit
	}
	conn := map[string]any{"ok": healthStatus == http.StatusOK, "status": healthStatus, "error": ""}
	diag["connectivity"] = conn
	if healthStatus != http.StatusOK {
		msg := fmt.Sprintf("/api/lab/health 返回 HTTP %d", healthStatus)
		conn["error"] = msg
		diag["auth"] = map[string]any{"ok": false, "status": 0, "error": "连通性异常，未执行鉴权检查", "code": ""}
		writeJSONResult(stdout, opts.Pretty, diag)
		writeCLIError(stderr, opts.Pretty, cliError{code: "connection_failed", message: msg, exit: 1})
		return 1
	}
	result, statusCode, statusErr := fetchStatus(opts)
	auth := map[string]any{"ok": statusErr == nil, "status": statusCode, "error": "", "code": ""}
	exitCode := 0
	if statusErr != nil {
		auth["error"] = statusErr.message
		auth["code"] = statusErr.code
		exitCode = statusErr.exit
	} else {
		applyStatusResult(diag, result)
		diag["ok"] = true
	}
	diag["auth"] = auth
	writeJSONResult(stdout, opts.Pretty, diag)
	if statusErr != nil {
		writeCLIError(stderr, opts.Pretty, *statusErr)
	}
	return exitCode
}

func applyStatusResult(diag, result map[string]any) {
	for _, key := range []string{"name", "version", "profile", "cliEnabled", "commands"} {
		if v, ok := result[key]; ok {
			diag[key] = v
		}
	}
}
