package test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"dingdong-pipeline-range/backend/cli"
)

func runCLIAt(t *testing.T, endpoint string, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	full := append([]string{}, args...)
	if endpoint != "" {
		full = append(full, "--endpoint", endpoint)
	}
	code := cli.Run(full, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func decodeJSONMap(t *testing.T, raw string) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatalf("invalid JSON %q: %v", raw, err)
	}
	return out
}

func clearCLIEnv(t *testing.T) {
	t.Helper()
	t.Setenv("DINGDONG_CLI_ENDPOINT", "")
	t.Setenv("DINGDONG_LAB_ENDPOINT", "")
	t.Setenv("DINGDONG_CLI_TOKEN", "")
	t.Setenv("DINGDONG_CLI_TOKEN_FILE", "")
}

func TestCLIControlSubcommands(t *testing.T) {
	clearCLIEnv(t)
	_, ts := newTestServer(t)

	code, stdout, stderr := runCLIAt(t, ts.URL, "status")
	if code != 0 || stderr != "" {
		t.Fatalf("status failed: code=%d stderr=%s", code, stderr)
	}
	st := decodeJSONMap(t, stdout)
	if st["name"] != "dingdong-pipeline-range" || st["profile"] != "dev" || st["cliEnabled"] != true || st["version"] == "" {
		t.Fatalf("status payload mismatch: %v", st)
	}
	if commands, ok := st["commands"].([]any); !ok || len(commands) != 7 {
		t.Fatalf("status commands mismatch: %v", st)
	}

	code, prettyOut, stderr := runCLIAt(t, ts.URL, "status", "--pretty")
	if code != 0 || stderr != "" || !strings.Contains(prettyOut, "\n  \"") {
		t.Fatalf("status --pretty failed: code=%d out=%q err=%q", code, prettyOut, stderr)
	}
	decodeJSONMap(t, prettyOut)

	code, stdout, stderr = runCLIAt(t, ts.URL, "invoke", "sample", "--args", `{"scenario":"s1"}`)
	if code != 0 || stderr != "" || decodeJSONMap(t, stdout)["scenario"] != "s1" {
		t.Fatalf("invoke literal failed: code=%d out=%s err=%s", code, stdout, stderr)
	}

	argsFile := filepath.Join(t.TempDir(), "args.json")
	if err := os.WriteFile(argsFile, []byte(`{"scenario":"s1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr = runCLIAt(t, ts.URL, "invoke", "info", "--args", "@"+argsFile)
	if code != 0 || stderr != "" {
		t.Fatalf("invoke @file failed: code=%d out=%s err=%s", code, stdout, stderr)
	}
	info := decodeJSONMap(t, stdout)
	if list, ok := info["scenarios"].([]any); !ok || len(list) != 1 {
		t.Fatalf("invoke @file result mismatch: %v", info)
	}

	tmp, err := os.CreateTemp(t.TempDir(), "stdin-*.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tmp.WriteString(`{"scenario":"s2"}`); err != nil {
		t.Fatal(err)
	}
	if _, err := tmp.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	oldStdin := os.Stdin
	os.Stdin = tmp
	code, stdout, stderr = runCLIAt(t, ts.URL, "invoke", "sample", "--args", "-")
	os.Stdin = oldStdin
	_ = tmp.Close()
	if code != 0 || stderr != "" || decodeJSONMap(t, stdout)["scenario"] != "s2" {
		t.Fatalf("invoke stdin failed: code=%d out=%s err=%s", code, stdout, stderr)
	}

	code, stdout, stderr = runCLIAt(t, ts.URL, "no_such_cmd")
	if code != 2 || stdout != "" {
		t.Fatalf("unknown local cmd: code=%d out=%q err=%q", code, stdout, stderr)
	}
	if e := decodeJSONMap(t, stderr); e["ok"] != false || e["error"].(map[string]any)["code"] != "unknown_command" {
		t.Fatalf("unknown local cmd stderr mismatch: %s", stderr)
	}

	code, stdout, stderr = runCLIAt(t, ts.URL, "invoke", "nope")
	if code != 2 || stdout != "" {
		t.Fatalf("unknown server command: code=%d out=%q err=%q", code, stdout, stderr)
	}
	if e := decodeJSONMap(t, stderr); e["error"].(map[string]any)["code"] != "unknown_command" {
		t.Fatalf("unknown server command stderr mismatch: %s", stderr)
	}

	for _, tc := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"invoke", "info", "--args", "not-json"}, 2, "invalid_args"},
		{[]string{"invoke"}, 2, "invalid_flags"},
		{[]string{"invoke", "sample", "--args", "{}"}, 2, "bad_request"},
		{[]string{"sample", "--scenario", "s99"}, 2, "bad_request"},
		{[]string{"record", "rec-999999"}, 1, "command_failed"},
	} {
		code, stdout, stderr = runCLIAt(t, ts.URL, tc.args...)
		if code != tc.code || stdout != "" {
			t.Fatalf("%v: code=%d want %d out=%q err=%q", tc.args, code, tc.code, stdout, stderr)
		}
		payload := decodeJSONMap(t, stderr)
		if payload["ok"] != false || payload["error"].(map[string]any)["code"] != tc.want {
			t.Fatalf("%v: stderr mismatch: %s", tc.args, stderr)
		}
	}

	code, stdout, stderr = runCLIAt(t, ts.URL, "token")
	if code != 0 || stderr != "" {
		t.Fatalf("token failed: code=%d err=%s", code, stderr)
	}
	tokOut := decodeJSONMap(t, stdout)
	tok, _ := tokOut["token"].(string)
	if tokOut["ok"] != true || len(tok) != 43 || strings.Contains(tok, "=") {
		t.Fatalf("token shape mismatch: %v", tokOut)
	}
	if raw, err := base64.RawURLEncoding.DecodeString(tok); err != nil || len(raw) != 32 {
		t.Fatalf("token decode failed: %q %v", tok, err)
	}
	code, stdout2, _ := runCLIAt(t, ts.URL, "token")
	if code != 0 || stdout2 == stdout {
		t.Fatal("token output should be random")
	}

	code, stdout, stderr = runCLIAt(t, ts.URL, "doctor")
	if code != 0 || stderr != "" {
		t.Fatalf("doctor failed: code=%d out=%s err=%s", code, stdout, stderr)
	}
	diag := decodeJSONMap(t, stdout)
	if diag["endpoint"] != ts.URL || diag["endpointSource"] != "flag:--endpoint" || diag["tokenSource"] != "none" {
		t.Fatalf("doctor source mismatch: %v", diag)
	}
	if diag["connectivity"].(map[string]any)["ok"] != true || diag["auth"].(map[string]any)["ok"] != true {
		t.Fatalf("doctor checks mismatch: %v", diag)
	}
	if diag["version"] == "" || diag["profile"] != "dev" || diag["cliEnabled"] != true {
		t.Fatalf("doctor status fields mismatch: %v", diag)
	}
}

func TestCLIDoctorSourcesAndEndpointEnv(t *testing.T) {
	clearCLIEnv(t)
	_, ts := newTestServer(t)

	t.Setenv("DINGDONG_CLI_ENDPOINT", ts.URL)
	t.Setenv("DINGDONG_LAB_ENDPOINT", "http://127.0.0.1:1")
	code, stdout, stderr := runCLIAt(t, "", "doctor")
	if code != 0 || stderr != "" {
		t.Fatalf("doctor env endpoint failed: code=%d out=%s err=%s", code, stdout, stderr)
	}
	diag := decodeJSONMap(t, stdout)
	if diag["endpoint"] != ts.URL || diag["endpointSource"] != "env:DINGDONG_CLI_ENDPOINT" {
		t.Fatalf("DINGDONG_CLI_ENDPOINT mismatch: %v", diag)
	}

	t.Setenv("DINGDONG_CLI_ENDPOINT", "")
	t.Setenv("DINGDONG_LAB_ENDPOINT", ts.URL)
	code, stdout, stderr = runCLIAt(t, "", "doctor")
	if code != 0 || stderr != "" {
		t.Fatalf("doctor fallback endpoint failed: code=%d out=%s err=%s", code, stdout, stderr)
	}
	diag = decodeJSONMap(t, stdout)
	if diag["endpoint"] != ts.URL || diag["endpointSource"] != "env:DINGDONG_LAB_ENDPOINT" {
		t.Fatalf("DINGDONG_LAB_ENDPOINT mismatch: %v", diag)
	}

	const envToken = "env-token-0123456789"
	t.Setenv("DINGDONG_CLI_TOKEN", envToken)
	code, stdout, stderr = runCLIAt(t, ts.URL, "doctor")
	if code != 0 || stderr != "" {
		t.Fatalf("doctor env token failed: code=%d out=%s err=%s", code, stdout, stderr)
	}
	diag = decodeJSONMap(t, stdout)
	if diag["tokenSource"] != "env:DINGDONG_CLI_TOKEN" || diag["tokenConfigured"] != true {
		t.Fatalf("doctor env token source mismatch: %v", diag)
	}
	if strings.Contains(stdout, envToken) || strings.Contains(stderr, envToken) {
		t.Fatal("doctor output leaked token")
	}

	tokenFile := filepath.Join(t.TempDir(), "token.txt")
	if err := os.WriteFile(tokenFile, []byte("  file-token-0123456789\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr = runCLIAt(t, ts.URL, "doctor", "--token-file", tokenFile)
	if code != 0 || stderr != "" {
		t.Fatalf("doctor token file failed: code=%d out=%s err=%s", code, stdout, stderr)
	}
	diag = decodeJSONMap(t, stdout)
	if diag["tokenSource"] != "flag:--token-file" {
		t.Fatalf("token-file source mismatch: %v", diag)
	}
	if strings.Contains(stdout, "file-token-0123456789") {
		t.Fatal("doctor token-file output leaked token")
	}

	const flagToken = "flag-token-0123456789"
	code, stdout, stderr = runCLIAt(t, ts.URL, "doctor", "--token", flagToken)
	if code != 0 || stderr != "" {
		t.Fatalf("doctor flag token failed: code=%d out=%s err=%s", code, stdout, stderr)
	}
	diag = decodeJSONMap(t, stdout)
	if diag["tokenSource"] != "flag:--token" || diag["tokenConfigured"] != true {
		t.Fatalf("flag token source mismatch: %v", diag)
	}
	if strings.Contains(stdout, flagToken) || strings.Contains(stderr, flagToken) {
		t.Fatal("doctor flag token output leaked token")
	}
}

func TestCLIAuthFailuresAndNetworkExitCodes(t *testing.T) {
	clearCLIEnv(t)
	const goodToken = "good-token-0123456789"
	var mu sync.Mutex
	var uris []string
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		uris = append(uris, r.URL.String())
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/lab/health":
			_, _ = w.Write([]byte(`{"ok":true}`))
		case "/cli/v1/status", "/cli/v1/invoke":
			auth := r.Header.Get("Authorization")
			if auth == "" {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"ok":false,"error":{"code":"unauthorized","message":"missing token"}}`))
				return
			}
			if auth != "Bearer "+goodToken {
				w.WriteHeader(http.StatusForbidden)
				_, _ = w.Write([]byte(`{"ok":false,"error":{"code":"forbidden","message":"bad token"}}`))
				return
			}
			if r.URL.Path == "/cli/v1/status" {
				_, _ = w.Write([]byte(`{"ok":true,"result":{"name":"fake","version":"9.9.9","profile":"dev","cliEnabled":true,"commands":["info"]}}`))
				return
			}
			_, _ = w.Write([]byte(`{"ok":true,"result":{"echo":true}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer fake.Close()

	code, stdout, stderr := runCLIAt(t, fake.URL, "status")
	if code != 3 || stdout != "" || decodeJSONMap(t, stderr)["error"].(map[string]any)["code"] != "unauthorized" {
		t.Fatalf("missing token should exit 3: code=%d out=%q err=%q", code, stdout, stderr)
	}
	code, stdout, stderr = runCLIAt(t, fake.URL, "status", "--token", "wrong-token-0123456789")
	if code != 3 || stdout != "" || decodeJSONMap(t, stderr)["error"].(map[string]any)["code"] != "forbidden" {
		t.Fatalf("wrong token should exit 3: code=%d out=%q err=%q", code, stdout, stderr)
	}
	code, stdout, stderr = runCLIAt(t, fake.URL, "status", "--token", goodToken)
	if code != 0 || stderr != "" || decodeJSONMap(t, stdout)["name"] != "fake" {
		t.Fatalf("good token failed: code=%d out=%q err=%q", code, stdout, stderr)
	}
	code, stdout, stderr = runCLIAt(t, fake.URL, "invoke", "info", "--token", goodToken)
	if code != 0 || stderr != "" || decodeJSONMap(t, stdout)["echo"] != true {
		t.Fatalf("good token invoke failed: code=%d out=%q err=%q", code, stdout, stderr)
	}

	tokenFile := filepath.Join(t.TempDir(), "token.txt")
	if err := os.WriteFile(tokenFile, []byte(goodToken+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, _, stderr = runCLIAt(t, fake.URL, "status", "--token-file", tokenFile)
	if code != 0 || stderr != "" {
		t.Fatalf("token-file auth failed: code=%d err=%q", code, stderr)
	}
	t.Setenv("DINGDONG_CLI_TOKEN", goodToken)
	code, _, stderr = runCLIAt(t, fake.URL, "status")
	if code != 0 || stderr != "" {
		t.Fatalf("env token auth failed: code=%d err=%q", code, stderr)
	}

	mu.Lock()
	allURIs := strings.Join(uris, " ")
	mu.Unlock()
	if strings.Contains(allURIs, goodToken) || strings.Contains(allURIs, "wrong-token") {
		t.Fatalf("token leaked into request URL: %s", allURIs)
	}
	if strings.Contains(stdout, goodToken) || strings.Contains(stderr, goodToken) || strings.Contains(stderr, "wrong-token") {
		t.Fatal("token leaked into CLI output")
	}

	// Auth failure during doctor.
	blocked := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/lab/health" {
			_, _ = w.Write([]byte(`{"ok":true}`))
			return
		}
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"ok":false,"error":{"code":"forbidden","message":"blocked"}}`))
	}))
	defer blocked.Close()
	code, stdout, stderr = runCLIAt(t, blocked.URL, "doctor", "--token", "some-token-0123456789")
	if code != 3 {
		t.Fatalf("doctor auth failure should exit 3: code=%d out=%s err=%s", code, stdout, stderr)
	}
	diag := decodeJSONMap(t, stdout)
	if diag["connectivity"].(map[string]any)["ok"] != true || diag["auth"].(map[string]any)["ok"] != false {
		t.Fatalf("doctor auth diag mismatch: %v", diag)
	}
	if decodeJSONMap(t, stderr)["error"].(map[string]any)["code"] != "forbidden" {
		t.Fatalf("doctor stderr mismatch: %s", stderr)
	}

	// cli_disabled 403 also maps to exit 3.
	disabled := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"ok":false,"error":{"code":"cli_disabled","message":"off"}}`))
	}))
	defer disabled.Close()
	code, _, stderr = runCLIAt(t, disabled.URL, "status")
	if code != 3 || decodeJSONMap(t, stderr)["error"].(map[string]any)["code"] != "cli_disabled" {
		t.Fatalf("cli_disabled should exit 3: code=%d err=%q", code, stderr)
	}

	// Timeout and connection failure.
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"result":{}}`))
	}))
	defer slow.Close()
	code, _, stderr = runCLIAt(t, slow.URL, "status", "--timeout-ms", "50")
	if code != 4 || decodeJSONMap(t, stderr)["error"].(map[string]any)["code"] != "timeout" {
		t.Fatalf("timeout should exit 4: code=%d err=%q", code, stderr)
	}
	code, stdout, stderr = runCLIAt(t, slow.URL, "doctor", "--timeout-ms", "50")
	if code != 4 {
		t.Fatalf("doctor timeout should exit 4: code=%d out=%s err=%s", code, stdout, stderr)
	}
	if decodeJSONMap(t, stdout)["connectivity"].(map[string]any)["ok"] != false {
		t.Fatalf("doctor timeout diag mismatch: %s", stdout)
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	closedAddr := ln.Addr().String()
	_ = ln.Close()
	code, _, stderr = runCLIAt(t, "http://"+closedAddr, "status", "--timeout-ms", "500")
	if code != 4 || decodeJSONMap(t, stderr)["error"].(map[string]any)["code"] != "connection_failed" {
		t.Fatalf("connection refused should exit 4: code=%d err=%q", code, stderr)
	}
	code, stdout, stderr = runCLIAt(t, "http://"+closedAddr, "doctor", "--timeout-ms", "500")
	if code != 4 || decodeJSONMap(t, stderr)["error"].(map[string]any)["code"] != "connection_failed" {
		t.Fatalf("doctor connection refused should exit 4: code=%d out=%s err=%s", code, stdout, stderr)
	}
}
