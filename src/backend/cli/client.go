package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

type cliError struct {
	code    string
	message string
	exit    int
}

func (e *cliError) Error() string { return e.code + ": " + e.message }

type controlError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type controlEnvelope struct {
	OK     bool            `json:"ok"`
	Result json.RawMessage `json:"result"`
	Error  *controlError   `json:"error"`
}

func resolveClientToken(flagToken, flagTokenFile string) (string, string, error) {
	if v := strings.TrimSpace(flagToken); v != "" {
		return v, "flag:--token", nil
	}
	if p := strings.TrimSpace(flagTokenFile); p != "" {
		v, err := readClientTokenFile(p)
		if err != nil {
			return "", "", err
		}
		return v, "flag:--token-file", nil
	}
	if v := strings.TrimSpace(os.Getenv("DINGDONG_CLI_TOKEN")); v != "" {
		return v, "env:DINGDONG_CLI_TOKEN", nil
	}
	if p := strings.TrimSpace(os.Getenv("DINGDONG_CLI_TOKEN_FILE")); p != "" {
		v, err := readClientTokenFile(p)
		if err != nil {
			return "", "", err
		}
		return v, "env:DINGDONG_CLI_TOKEN_FILE", nil
	}
	return "", "none", nil
}

func readClientTokenFile(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("读取 token 文件 %s 失败: %w", path, err)
	}
	return strings.TrimSpace(string(raw)), nil
}

func effectiveTimeout(opts Options, args map[string]any) time.Duration {
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeoutMs * time.Millisecond
	}
	if !opts.TimeoutSet && args != nil {
		if wm, ok := intFromAny(args["wait_ms"]); ok && wm > 0 {
			waitTimeout := time.Duration(wm)*time.Millisecond + 10*time.Second
			if waitTimeout > timeout {
				timeout = waitTimeout
			}
		}
		if tm, ok := intFromAny(args["timeout_ms"]); ok && tm > 0 {
			toolTimeout := time.Duration(tm)*time.Millisecond + 10*time.Second
			if toolTimeout > timeout {
				timeout = toolTimeout
			}
		}
	}
	return timeout
}

func intFromAny(v any) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, true
	case float64:
		return int(n), true
	case json.Number:
		i, err := n.Int64()
		if err == nil {
			return int(i), true
		}
	}
	return 0, false
}

func newHTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout, Transport: &http.Transport{Proxy: nil}}
}

func doRequest(opts Options, method, path string, payload []byte, timeout time.Duration) (int, []byte, *cliError) {
	var body io.Reader
	if payload != nil {
		body = bytes.NewReader(payload)
	}
	req, err := http.NewRequest(method, opts.Endpoint+path, body)
	if err != nil {
		return 0, nil, &cliError{code: "invalid_endpoint", message: fmt.Sprintf("无效的靶场地址 %s: %v", opts.Endpoint, err), exit: 2}
	}
	req.Header.Set("Accept", "application/json")
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if opts.Token != "" {
		req.Header.Set("Authorization", "Bearer "+opts.Token)
	}
	resp, err := newHTTPClient(timeout).Do(req)
	if err != nil {
		code := "connection_failed"
		if isTimeoutError(err) {
			code = "timeout"
		}
		return 0, nil, &cliError{code: code, message: fmt.Sprintf("无法连接靶场 %s（请先启动 serve）: %v", opts.Endpoint, err), exit: 4}
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		code := "connection_failed"
		if isTimeoutError(err) {
			code = "timeout"
		}
		return 0, nil, &cliError{code: code, message: "读取靶场响应失败: " + err.Error(), exit: 4}
	}
	return resp.StatusCode, raw, nil
}

func isTimeoutError(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var ne net.Error
	return errors.As(err, &ne) && ne.Timeout()
}

func parseControlError(body []byte) (code, message string, ok bool) {
	var env struct {
		Error *controlError `json:"error"`
	}
	if json.Unmarshal(body, &env) == nil && env.Error != nil {
		return env.Error.Code, env.Error.Message, true
	}
	return "", "", false
}

func interpretControlError(status int, body []byte) *cliError {
	code, msg, found := parseControlError(body)
	if !found || code == "" {
		switch status {
		case http.StatusUnauthorized:
			code, msg = "unauthorized", "鉴权失败（401）"
		case http.StatusForbidden:
			code, msg = "forbidden", "访问被拒绝（403）"
		case http.StatusNotFound:
			code, msg = "not_found", "控制面端点不存在（404）"
		case http.StatusBadRequest:
			code, msg = "bad_request", "参数错误（400）"
		case http.StatusUnprocessableEntity:
			code, msg = "command_failed", "命令执行失败（422）"
		default:
			code, msg = fmt.Sprintf("http_%d", status), fmt.Sprintf("靶场返回 HTTP %d", status)
		}
	}
	if msg == "" {
		msg = fmt.Sprintf("靶场返回 HTTP %d", status)
	}
	exit := 1
	switch {
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		exit = 3
	case code == "unknown_command":
		exit = 2
	case code == "bad_request" || code == "invalid_params" || code == "invalid_flags":
		exit = 2
	case status == http.StatusBadRequest:
		exit = 2
	case status == http.StatusUnprocessableEntity:
		exit = 1
	}
	return &cliError{code: code, message: msg, exit: exit}
}

func invokeCommand(opts Options, command string, args map[string]any) (map[string]any, *cliError) {
	if args == nil {
		args = map[string]any{}
	}
	payload, err := json.Marshal(map[string]any{"command": command, "args": args})
	if err != nil {
		return nil, &cliError{code: "invalid_args", message: "参数无法序列化为 JSON: " + err.Error(), exit: 2}
	}
	status, body, cerr := doRequest(opts, http.MethodPost, "/cli/v1/invoke", payload, effectiveTimeout(opts, args))
	if cerr != nil {
		return nil, cerr
	}
	if status != http.StatusOK {
		return nil, interpretControlError(status, body)
	}
	var env controlEnvelope
	if err := json.Unmarshal(body, &env); err != nil {
		return nil, &cliError{code: "invalid_response", message: "靶场返回了非 JSON 响应", exit: 1}
	}
	if !env.OK || env.Error != nil {
		if env.Error != nil {
			return nil, interpretControlError(status, body)
		}
		return nil, &cliError{code: "command_failed", message: "靶场返回了失败响应", exit: 1}
	}
	result := map[string]any{}
	if raw := bytes.TrimSpace(env.Result); len(raw) > 0 && !bytes.Equal(raw, []byte("null")) {
		if err := json.Unmarshal(raw, &result); err != nil {
			return nil, &cliError{code: "invalid_response", message: "靶场返回的 result 不是 JSON 对象", exit: 1}
		}
		if result == nil {
			result = map[string]any{}
		}
	}
	return result, nil
}

func fetchStatus(opts Options) (map[string]any, int, *cliError) {
	status, body, cerr := doRequest(opts, http.MethodGet, "/cli/v1/status", nil, effectiveTimeout(opts, nil))
	if cerr != nil {
		return nil, 0, cerr
	}
	if status != http.StatusOK {
		return nil, status, interpretControlError(status, body)
	}
	var env controlEnvelope
	if err := json.Unmarshal(body, &env); err != nil {
		return nil, status, &cliError{code: "invalid_response", message: "靶场返回了非 JSON 响应", exit: 1}
	}
	if !env.OK || env.Error != nil {
		if env.Error != nil {
			return nil, status, interpretControlError(status, body)
		}
		return nil, status, &cliError{code: "command_failed", message: "靶场返回了失败响应", exit: 1}
	}
	result := map[string]any{}
	if raw := bytes.TrimSpace(env.Result); len(raw) > 0 && !bytes.Equal(raw, []byte("null")) {
		if err := json.Unmarshal(raw, &result); err != nil {
			return nil, status, &cliError{code: "invalid_response", message: "靶场返回的 result 不是 JSON 对象", exit: 1}
		}
		if result == nil {
			result = map[string]any{}
		}
	}
	return result, status, nil
}

func checkHealth(opts Options) (int, *cliError) {
	status, _, cerr := doRequest(opts, http.MethodGet, "/api/lab/health", nil, effectiveTimeout(opts, nil))
	if cerr != nil {
		return 0, cerr
	}
	return status, nil
}
