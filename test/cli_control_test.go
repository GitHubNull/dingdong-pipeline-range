package test

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dingdong-pipeline-range/backend/cliconfig"
	"dingdong-pipeline-range/backend/crypto"
	"dingdong-pipeline-range/backend/server"
)

func controlConfig(enabled bool, remote bool, token string) cliconfig.Config {
	return cliconfig.Config{
		Version:       1,
		Enabled:       cliconfig.BoolPtr(enabled),
		RemoteEnabled: remote,
		RemoteToken:   token,
	}
}

func newControlServer(t *testing.T, cli cliconfig.Config) *server.Server {
	t.Helper()
	return server.New(server.Config{Host: "127.0.0.1", Port: 18090, RecordCapacity: 200, LogCapacity: 1500, CLI: cli})
}

func controlReq(t *testing.T, srv *server.Server, method, target, remoteAddr string, headers map[string]string, body string) (int, http.Header, map[string]any) {
	t.Helper()
	var reader *strings.Reader
	if body != "" {
		reader = strings.NewReader(body)
	} else {
		reader = strings.NewReader("")
	}
	req := httptest.NewRequest(method, target, reader)
	req.RemoteAddr = remoteAddr
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	var out map[string]any
	if rec.Body.Len() > 0 && strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") {
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
	}
	return rec.Code, rec.Header(), out
}

func errorCodeOf(body map[string]any) string {
	if e, ok := body["error"].(map[string]any); ok {
		if c, ok := e["code"].(string); ok {
			return c
		}
	}
	return ""
}

func TestCLIConfigPrecedenceAndValidation(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "cli.yaml")
	if err := os.WriteFile(cfgPath, []byte("version: 1\nenabled: false\nremoteEnabled: false\nremoteToken: \"short\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DINGDONG_CLI_CONFIG", cfgPath)
	t.Setenv("DINGDONG_CLI", "")
	t.Setenv("DINGDONG_CLI_REMOTE", "")
	t.Setenv("DINGDONG_CLI_TOKEN", "")
	t.Setenv("DINGDONG_CLI_TOKEN_FILE", "")

	cfg, err := cliconfig.Resolve(cliconfig.Options{})
	if err != nil {
		t.Fatalf("resolve file default: %v", err)
	}
	if cfg.IsEnabled() || cfg.RemoteEnabled {
		t.Fatalf("file config not applied: %+v", cfg)
	}

	t.Setenv("DINGDONG_CLI", "1")
	if cfg, err = cliconfig.Resolve(cliconfig.Options{}); err != nil || !cfg.IsEnabled() {
		t.Fatalf("env should override file: %+v %v", cfg, err)
	}
	if cfg, err = cliconfig.Resolve(cliconfig.Options{CLI: "off", CLISet: true}); err != nil || cfg.IsEnabled() {
		t.Fatalf("flag off should override env: %+v %v", cfg, err)
	}
	if cfg, err = cliconfig.Resolve(cliconfig.Options{CLI: "auto", CLISet: true}); err != nil || !cfg.IsEnabled() {
		t.Fatalf("flag auto should fall back to env: %+v %v", cfg, err)
	}

	otherPath := filepath.Join(dir, "other.yaml")
	if err := os.WriteFile(otherPath, []byte("version: 1\nenabled: true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DINGDONG_CLI", "0")
	if cfg, err = cliconfig.Resolve(cliconfig.Options{}); err != nil || cfg.IsEnabled() {
		t.Fatalf("env 0 should override file: %+v %v", cfg, err)
	}
	t.Setenv("DINGDONG_CLI", "")
	if cfg, err = cliconfig.Resolve(cliconfig.Options{ConfigPath: otherPath, ConfigPathSet: true}); err != nil || !cfg.IsEnabled() {
		t.Fatalf("flag config path should override env path: %+v %v", cfg, err)
	}

	// Default path under os.UserConfigDir() when env path is unset.
	xdg := filepath.Join(dir, "xdg")
	defDir := filepath.Join(xdg, "dingdong", "pipeline-range")
	if err := os.MkdirAll(defDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(defDir, "cli.yaml"), []byte("version: 1\nenabled: false\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DINGDONG_CLI_CONFIG", "")
	t.Setenv("DINGDONG_CLI", "")
	t.Setenv("XDG_CONFIG_HOME", xdg)
	if cfg, err = cliconfig.Resolve(cliconfig.Options{}); err != nil || cfg.IsEnabled() {
		t.Fatalf("default path config not applied: %+v %v", cfg, err)
	}

	// Missing file falls back to build default (dev => enabled).
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "empty-xdg"))
	if cfg, err = cliconfig.Resolve(cliconfig.Options{}); err != nil || !cfg.IsEnabled() {
		t.Fatalf("missing default file should use dev default: %+v %v", cfg, err)
	}

	// Remote validation and token precedence.
	t.Setenv("DINGDONG_CLI_CONFIG", "")
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "empty-xdg"))
	t.Setenv("DINGDONG_CLI_REMOTE", "1")
	if _, err = cliconfig.Resolve(cliconfig.Options{}); err == nil {
		t.Fatal("remote enabled without token must fail")
	}
	t.Setenv("DINGDONG_CLI_TOKEN", "  short  ")
	if _, err = cliconfig.Resolve(cliconfig.Options{}); err == nil {
		t.Fatal("remote enabled with short token must fail")
	}
	t.Setenv("DINGDONG_CLI_TOKEN", "  0123456789abcdef  ")
	if cfg, err = cliconfig.Resolve(cliconfig.Options{}); err != nil || !cfg.RemoteEnabled || cfg.EffectiveToken() != "0123456789abcdef" {
		t.Fatalf("valid env token rejected: %+v %v", cfg, err)
	}
	if cfg, err = cliconfig.Resolve(cliconfig.Options{Remote: false, RemoteSet: true}); err != nil || cfg.RemoteEnabled {
		t.Fatalf("--cli-remote=false should override env: %+v %v", cfg, err)
	}
	t.Setenv("DINGDONG_CLI_REMOTE", "0")
	if _, err = cliconfig.Resolve(cliconfig.Options{Remote: true, RemoteSet: true}); err != nil {
		t.Fatal("explicit remote with valid env token should pass")
	}
	t.Setenv("DINGDONG_CLI_TOKEN", "")
	if _, err = cliconfig.Resolve(cliconfig.Options{Remote: true, RemoteSet: true}); err == nil {
		t.Fatal("explicit --cli-remote without token must fail")
	}
	tokenFile := filepath.Join(dir, "token.txt")
	if err := os.WriteFile(tokenFile, []byte("file-token-0123456789\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if cfg, err = cliconfig.Resolve(cliconfig.Options{Remote: true, RemoteSet: true, TokenFile: tokenFile, TokenFileSet: true}); err != nil || cfg.EffectiveToken() != "file-token-0123456789" {
		t.Fatalf("token-file failed: %+v %v", cfg, err)
	}
	if cfg, err = cliconfig.Resolve(cliconfig.Options{Remote: true, RemoteSet: true, Token: "flag-token-0123456789", TokenSet: true, TokenFile: tokenFile, TokenFileSet: true}); err != nil || cfg.EffectiveToken() != "flag-token-0123456789" {
		t.Fatalf("flag token should beat token-file: %+v %v", cfg, err)
	}
	t.Setenv("DINGDONG_CLI", "maybe")
	if _, err = cliconfig.Resolve(cliconfig.Options{}); err == nil {
		t.Fatal("invalid DINGDONG_CLI must fail")
	}
	if _, err = cliconfig.Resolve(cliconfig.Options{CLI: "maybe", CLISet: true}); err == nil {
		t.Fatal("invalid --cli must fail")
	}
}

func TestControlPlaneDisabledAndBusinessUnaffected(t *testing.T) {
	srv := newControlServer(t, controlConfig(false, false, ""))
	status, _, body := controlReq(t, srv, "GET", "http://example.com/cli/v1/status", "127.0.0.1:1234", nil, "")
	if status != http.StatusForbidden || errorCodeOf(body) != "cli_disabled" {
		t.Fatalf("disabled status: %d %v", status, body)
	}
	initBody := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}`
	status, _, body = controlReq(t, srv, "POST", "http://example.com/mcp", "127.0.0.1:1234", map[string]string{"Content-Type": "application/json"}, initBody)
	if status != http.StatusForbidden || errorCodeOf(body) != "cli_disabled" {
		t.Fatalf("disabled /mcp: %d %v", status, body)
	}
	for _, c := range []struct{ method, path string }{
		{"GET", "/api/lab/health"},
		{"GET", "/api/lab/meta"},
		{"GET", "/api/lab/tools"},
		{"GET", "/api/lab/sample?scenario=s1"},
		{"GET", "/api/lab/records"},
		{"POST", "/api/lab/plain/json"},
		{"GET", "/api/lab/whoami"},
	} {
		status, _, _ = controlReq(t, srv, c.method, "http://example.com"+c.path, "203.0.113.9:2222", nil, "")
		if status != http.StatusOK {
			t.Fatalf("business %s %s affected by cli setting: %d", c.method, c.path, status)
		}
	}
}

func TestControlPlaneLoopbackAndOrigin(t *testing.T) {
	srv := newControlServer(t, controlConfig(true, true, "0123456789abcdef"))
	for _, addr := range []string{"127.0.0.1:4567", "[::1]:4567", "127.0.0.2:9999"} {
		status, _, body := controlReq(t, srv, "GET", "http://example.com/cli/v1/status", addr, nil, "")
		if status != http.StatusOK {
			t.Fatalf("loopback %s should pass: %d %v", addr, status, body)
		}
		result := body["result"].(map[string]any)
		if result["name"] != crypto.Name || result["version"] != crypto.Version || result["profile"] != "dev" || result["cliEnabled"] != true {
			t.Fatalf("status result mismatch: %v", result)
		}
		cmds := result["commands"].([]any)
		want := []string{"info", "sample", "send", "records", "record", "records_reset", "logs"}
		if len(cmds) != len(want) {
			t.Fatalf("commands mismatch: %v", cmds)
		}
		for i, n := range want {
			if cmds[i] != n {
				t.Fatalf("commands[%d]=%v want %s", i, cmds[i], n)
			}
		}
	}

	headers := map[string]string{"Origin": "http://evil.example"}
	status, hdr, body := controlReq(t, srv, "GET", "http://example.com/cli/v1/status", "127.0.0.1:4567", headers, "")
	if status != http.StatusForbidden || errorCodeOf(body) != "origin_forbidden" {
		t.Fatalf("origin should be forbidden: %d %v", status, body)
	}
	if hdr.Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("must not emit wildcard CORS: %v", hdr)
	}
	status, _, body = controlReq(t, srv, "POST", "http://example.com/mcp", "127.0.0.1:4567", map[string]string{
		"Origin": "http://127.0.0.1:18090", "Content-Type": "application/json",
	}, `{"jsonrpc":"2.0","id":1,"method":"ping"}`)
	if status != http.StatusForbidden || errorCodeOf(body) != "origin_forbidden" {
		t.Fatalf("mcp origin should be forbidden: %d %v", status, body)
	}
}

func TestControlPlaneRemoteAuth(t *testing.T) {
	const token = "0123456789abcdef"
	disabledRemote := newControlServer(t, controlConfig(true, false, ""))
	enabledRemote := newControlServer(t, controlConfig(true, true, token))
	initBody := `{"jsonrpc":"2.0","id":1,"method":"ping"}`

	cases := []struct {
		name   string
		srv    *server.Server
		path   string
		method string
		header string
		body   string
		want   int
		code   string
	}{
		{"no auth status", disabledRemote, "/cli/v1/status", "GET", "", "", 401, "unauthorized"},
		{"wrong token status", disabledRemote, "/cli/v1/status", "GET", "Bearer " + token, "", 403, "forbidden"},
		{"no auth mcp", disabledRemote, "/mcp", "POST", "", initBody, 401, "unauthorized"},
		{"wrong token mcp", disabledRemote, "/mcp", "POST", "Bearer bad-token-0123456789", initBody, 403, "forbidden"},
		{"no auth mcp remote", enabledRemote, "/mcp", "POST", "", initBody, 401, "unauthorized"},
		{"wrong token mcp remote", enabledRemote, "/mcp", "POST", "Bearer bad-token-0123456789", initBody, 403, "forbidden"},
		{"malformed header", enabledRemote, "/cli/v1/status", "GET", "Basic abc", "", 403, "forbidden"},
		{"correct token status", enabledRemote, "/cli/v1/status", "GET", "Bearer " + token, "", 200, ""},
		{"correct token mcp", enabledRemote, "/mcp", "POST", "Bearer " + token, initBody, 200, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			headers := map[string]string{}
			if tc.header != "" {
				headers["Authorization"] = tc.header
			}
			if tc.method == "POST" {
				headers["Content-Type"] = "application/json"
			}
			status, _, body := controlReq(t, tc.srv, tc.method, "http://example.com"+tc.path, "198.51.100.7:5555", headers, tc.body)
			if status != tc.want {
				t.Fatalf("status=%d want %d body=%v", status, tc.want, body)
			}
			if tc.code != "" && errorCodeOf(body) != tc.code {
				t.Fatalf("code=%q want %q body=%v", errorCodeOf(body), tc.code, body)
			}
			if tc.code == "" && body["ok"] == false {
				t.Fatalf("unexpected failure: %v", body)
			}
		})
	}

	// Loopback bypasses token even when remote auth is configured.
	status, _, body := controlReq(t, enabledRemote, "GET", "http://example.com/cli/v1/status", "127.0.0.1:5555", nil, "")
	if status != http.StatusOK {
		t.Fatalf("loopback should bypass token: %d %v", status, body)
	}
	// X-Forwarded-For must not bypass real RemoteAddr.
	status, _, body = controlReq(t, enabledRemote, "GET", "http://example.com/cli/v1/status", "198.51.100.7:5555", map[string]string{
		"X-Forwarded-For": "127.0.0.1",
	}, "")
	if status != http.StatusUnauthorized || errorCodeOf(body) != "unauthorized" {
		t.Fatalf("X-Forwarded-For must be ignored: %d %v", status, body)
	}
	// Origin is checked before auth.
	status, _, body = controlReq(t, enabledRemote, "GET", "http://example.com/cli/v1/status", "198.51.100.7:5555", map[string]string{
		"Origin": "http://evil.example", "Authorization": "Bearer " + token,
	}, "")
	if status != http.StatusForbidden || errorCodeOf(body) != "origin_forbidden" {
		t.Fatalf("origin must win over valid token: %d %v", status, body)
	}
}

func TestControlPlaneInvokeContractAndAudit(t *testing.T) {
	srv := newControlServer(t, controlConfig(true, true, "0123456789abcdef"))
	invoke := func(body string) (int, map[string]any) {
		st, _, out := controlReq(t, srv, "POST", "http://example.com/cli/v1/invoke", "127.0.0.1:4567", map[string]string{"Content-Type": "application/json"}, body)
		return st, out
	}
	if st, out := invoke(`{"command":"info"}`); st != 200 || out["ok"] != true {
		t.Fatalf("invoke info: %d %v", st, out)
	} else if result := out["result"].(map[string]any); result["name"] != crypto.Name {
		t.Fatalf("invoke info result: %v", result)
	}
	if st, out := invoke(`{"command":"sample","args":{"scenario":"s1"}}`); st != 200 || out["result"].(map[string]any)["scenario"] != "s1" {
		t.Fatalf("invoke sample: %d %v", st, out)
	}
	if st, out := invoke(`{"command":"nope"}`); st != 404 || errorCodeOf(out) != "unknown_command" {
		t.Fatalf("unknown command: %d %v", st, out)
	}
	if st, out := invoke(`{"command":"sample"}`); st != 400 || errorCodeOf(out) != "bad_request" {
		t.Fatalf("bad request args: %d %v", st, out)
	}
	if st, out := invoke(`{"command":"record","args":{"id":"rec-999999"}}`); st != 422 || errorCodeOf(out) != "command_failed" {
		t.Fatalf("command failure: %d %v", st, out)
	}
	if st, out := invoke(`{"command":"info","args":[]}`); st != 400 || errorCodeOf(out) != "bad_request" {
		t.Fatalf("args type error: %d %v", st, out)
	}
	if st, out := invoke(`{`); st != 400 || errorCodeOf(out) != "bad_request" {
		t.Fatalf("malformed json: %d %v", st, out)
	}
	if st, _, out := controlReq(t, srv, "POST", "http://example.com/cli/v1/status", "127.0.0.1:1", nil, ""); st != 405 || errorCodeOf(out) != "method_not_allowed" {
		t.Fatalf("status method: %d %v", st, out)
	}

	var buf bytes.Buffer
	origWriter, origFlags := log.Writer(), log.Flags()
	log.SetOutput(&buf)
	log.SetFlags(0)
	defer func() {
		log.SetOutput(origWriter)
		log.SetFlags(origFlags)
	}()
	secret := "do-not-log-this-body-value"
	st, _ := invoke(`{"command":"info","args":{"scenario":"s1","note":"` + secret + `"}}`)
	if st != 200 {
		t.Fatalf("audit invoke failed: %d", st)
	}
	status, _, _ := controlReq(t, srv, "POST", "http://example.com/cli/v1/invoke", "198.51.100.7:5555", map[string]string{
		"Content-Type": "application/json", "Authorization": "Bearer wrong-token-0123456789",
	}, `{"command":"sample","args":{"scenario":"s1","message":"`+secret+`"}}`)
	if status != 403 {
		t.Fatalf("expected forbidden for audit test: %d", status)
	}
	logText := buf.String()
	for _, want := range []string{"command=info", "source=local", "ok=true", "durationMs=", "command=sample", "source=198.51.100.7", "ok=false", "errorCode=forbidden"} {
		if !strings.Contains(logText, want) {
			t.Fatalf("audit log missing %q:\n%s", want, logText)
		}
	}
	if strings.Contains(logText, secret) || strings.Contains(logText, "wrong-token-0123456789") {
		t.Fatalf("audit log leaked body or token:\n%s", logText)
	}
}
