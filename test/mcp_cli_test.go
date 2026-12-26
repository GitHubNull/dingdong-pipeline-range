package test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"dingdong-pipeline-range/backend/cli"
	"dingdong-pipeline-range/backend/scenarios"
	"dingdong-pipeline-range/backend/store"
	"dingdong-pipeline-range/backend/tools"
)

func mcpCall(t *testing.T, url, method string, params any) map[string]any {
	t.Helper()
	payload := map[string]any{"jsonrpc": "2.0", "id": 1, "method": method}
	if params != nil {
		payload["params"] = params
	}
	b, _ := json.Marshal(payload)
	resp, err := http.Post(url+"/mcp", "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("mcp %s decode: %v", method, err)
	}
	return out
}

func TestMCPHandshakeAndTools(t *testing.T) {
	_, ts := newTestServer(t)
	initResp := mcpCall(t, ts.URL, "initialize", map[string]any{
		"protocolVersion": "2025-06-18", "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "test", "version": "1"},
	})
	result := initResp["result"].(map[string]any)
	if result["protocolVersion"] != "2025-06-18" {
		t.Fatalf("initialize failed: %v", initResp)
	}
	notif, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "method": "notifications/initialized"})
	nResp, err := http.Post(ts.URL+"/mcp", "application/json", bytes.NewReader(notif))
	if err != nil || nResp.StatusCode != http.StatusAccepted {
		t.Fatalf("notification should 202: %v", err)
	}
	nResp.Body.Close()

	list := mcpCall(t, ts.URL, "tools/list", map[string]any{})
	toolList := list["result"].(map[string]any)["tools"].([]any)
	if len(toolList) != 7 {
		t.Fatalf("expected 7 tools, got %d", len(toolList))
	}
	wantNames := []string{"info", "sample", "send", "records", "record", "records_reset", "logs"}
	gotNames := map[string]map[string]any{}
	for _, item := range toolList {
		m := item.(map[string]any)
		gotNames[m["name"].(string)] = m["inputSchema"].(map[string]any)
	}
	for _, n := range wantNames {
		if _, ok := gotNames[n]; !ok {
			t.Fatalf("missing tool %s", n)
		}
	}

	// MCP full S1 flow
	call := func(name string, args map[string]any) map[string]any {
		r := mcpCall(t, ts.URL, "tools/call", map[string]any{"name": name, "arguments": args})
		res := r["result"].(map[string]any)
		if res["isError"] == true {
			t.Fatalf("tool %s error: %v", name, res)
		}
		return res["structuredContent"].(map[string]any)
	}
	call("records_reset", map[string]any{})
	sample := call("sample", map[string]any{"scenario": "s1"})
	reqDesc := sample["request"].(map[string]any)
	sendRes := call("send", map[string]any{
		"method": reqDesc["method"], "path": reqDesc["path"], "headers": reqDesc["headers"], "body": reqDesc["body"],
	})
	if sendRes["status"].(float64) != 200 || sendRes["record_id"] == "" {
		t.Fatalf("send failed: %v", sendRes)
	}
	recs := call("records", map[string]any{"scenario": "s1"})
	if recs["count"].(float64) != 1 {
		t.Fatalf("expected 1 record, got %v", recs)
	}
	rec0 := recs["records"].([]any)[0].(map[string]any)
	if rec0["validation"].(map[string]any)["ok"] != true || rec0["body_sha256"] != sendRes["headers"].(map[string]any)["X-Lab-Request-Sha256"] {
		t.Fatalf("dual-track sha mismatch: %v vs %v", rec0["body_sha256"], sendRes["headers"])
	}

	// Tool error returns isError=true without dropping connection
	errResp := mcpCall(t, ts.URL, "tools/call", map[string]any{"name": "send", "arguments": map[string]any{"method": "GET", "path": "http://evil.example/"}})
	errResult := errResp["result"].(map[string]any)
	if errResult["isError"] != true {
		t.Fatalf("expected isError=true for SSRF attempt: %v", errResp)
	}
	// Unknown record ID
	errResp = mcpCall(t, ts.URL, "tools/call", map[string]any{"name": "record", "arguments": map[string]any{"id": "rec-999999"}})
	if errResp["result"].(map[string]any)["isError"] != true {
		t.Fatalf("unknown record should be isError=true")
	}
	// Unknown JSON-RPC method
	unk := mcpCall(t, ts.URL, "no/such", nil)
	if unk["error"].(map[string]any)["code"].(float64) != -32601 {
		t.Fatalf("expected -32601: %v", unk)
	}
}

func TestLongPollingAndSendSecurity(t *testing.T) {
	srv, _ := newTestServer(t)
	svc := srv.Tools
	// Timeout path
	start := time.Now()
	res, lerr := svc.Call(t.Context(), "records", map[string]any{"scenario": "s1", "wait_ms": 150})
	if lerr != nil || res["timed_out"] != true || time.Since(start) < 140*time.Millisecond {
		t.Fatalf("expected timed_out=true after >=150ms: %v %v", res, lerr)
	}
	// Immediate wakeup path
	go func() {
		time.Sleep(80 * time.Millisecond)
		sample, _ := scenarios.BuildSample("s1", scenarios.SampleOptions{})
		_, _ = svc.Call(t.Context(), "send", map[string]any{"method": "POST", "path": sample.Request.Path, "headers": sample.Request.Headers, "body": sample.Request.Body})
	}()
	start = time.Now()
	res, lerr = svc.Call(t.Context(), "records", map[string]any{"scenario": "s1", "wait_ms": 3000})
	if lerr != nil || res["timed_out"] != false || res["count"].(int) == 0 || time.Since(start) > 1500*time.Millisecond {
		t.Fatalf("expected immediate wakeup: %v %v", res, lerr)
	}
	// Existing match must return immediately even when wait_ms > 0
	start = time.Now()
	res, lerr = svc.Call(t.Context(), "records", map[string]any{"scenario": "s1", "wait_ms": 3000})
	if lerr != nil || res["timed_out"] != false || res["count"].(int) != 1 || time.Since(start) > 300*time.Millisecond {
		t.Fatalf("expected existing record without waiting: %v %v", res, lerr)
	}
	// Logs long-poll timeout
	res, _ = svc.Call(t.Context(), "logs", map[string]any{"level": "error", "wait_ms": 120})
	if res["timed_out"] != true {
		t.Fatalf("logs wait_ms should time out: %v", res)
	}
	// Send security boundaries
	for _, args := range []map[string]any{
		{"method": "GET", "path": "/"},
		{"method": "GET", "path": "/api/lab/../../etc/passwd"},
		{"method": "GET", "path": "http://127.0.0.1:18090/api/lab/whoami"},
		{"method": "GET", "path": "/api/lab/whoami", "proxy_url": "http://192.168.31.1:8080"},
		{"method": "POST", "path": "/api/lab/plain/json", "body": strings.Repeat("a", tools.MaxBodyBytes+1)},
	} {
		if _, lerr := svc.Call(t.Context(), "send", args); lerr == nil {
			t.Fatalf("expected rejection for %v", args)
		}
	}
	// Redirect to /api/lab/whoami succeeds and records hops
	res, lerr = svc.Call(t.Context(), "send", map[string]any{
		"method": "GET", "path": "/api/lab/redirect?to=/api/lab/whoami&hops=1", "follow_redirects": true,
	})
	if lerr != nil {
		t.Fatalf("redirect follow error: %v", lerr)
	}
	b, _ := json.Marshal(res)
	if res["status"] != 200 || !strings.Contains(string(b), `"hops":[{`) {
		t.Fatalf("redirect follow failed: %s", b)
	}
}

func TestCLIAndMCPContractParity(t *testing.T) {
	srv, ts := newTestServer(t)
	srv.Tools.BaseURL = ts.URL
	runCLI := func(args ...string) (int, map[string]any) {
		var out, errBuf bytes.Buffer
		code := cli.Run(append(args, "--endpoint", ts.URL), &out, &errBuf)
		var m map[string]any
		if out.Len() > 0 {
			_ = json.Unmarshal(out.Bytes(), &m)
		} else if errBuf.Len() > 0 {
			_ = json.Unmarshal(errBuf.Bytes(), &m)
		}
		return code, m
	}
	code, _ := runCLI("records_reset")
	if code != 0 {
		t.Fatal("records_reset failed")
	}
	code, sample := runCLI("sample", "--scenario", "s1")
	if code != 0 {
		t.Fatalf("sample failed: %v", sample)
	}
	body := sample["request"].(map[string]any)["body"].(string)
	code, sendRes := runCLI("send", "--method", "POST", "--path", "/api/lab/secret/settlement", "--header", "Content-Type: text/plain", "--body", body)
	if code != 0 || sendRes["status"].(float64) != 200 {
		t.Fatalf("send failed: %v", sendRes)
	}
	code, recs := runCLI("records", "--scenario", "s1")
	if code != 0 || recs["count"].(float64) != 1 {
		t.Fatalf("records failed: %v", recs)
	}
	code, recsWait := runCLI("records", "--scenario", "s1", "--wait-ms", "5000")
	if code != 0 || recsWait["count"].(float64) != 1 || recsWait["timed_out"] != false {
		t.Fatalf("records --wait-ms after send failed: %v", recsWait)
	}
	id := recs["records"].([]any)[0].(map[string]any)["id"].(string)
	code, detail := runCLI("record", id)
	if code != 0 || detail["validation"].(map[string]any)["ok"] != true {
		t.Fatalf("record failed: %v", detail)
	}
	code, logs := runCLI("logs", "--scenario", "s1")
	if code != 0 || logs["count"].(float64) == 0 {
		t.Fatalf("logs failed: %v", logs)
	}
	code, info := runCLI("info")
	if code != 0 || info["name"] != "dingdong-pipeline-range" {
		t.Fatalf("info failed: %v", info)
	}
	// Failure exit code & structured error
	code, errOut := runCLI("record", "rec-does-not-exist")
	if code == 0 || errOut["error"] == nil {
		t.Fatalf("expected non-zero exit and structured error, got %d %v", code, errOut)
	}
	// CLI 7 subcommands match MCP tool names 1:1
	svcDefs := srv.Tools.Definitions()
	mcpNames := map[string]bool{}
	for _, d := range svcDefs {
		mcpNames[d.Name] = true
	}
	for _, name := range tools.Names() {
		if !mcpNames[name] {
			t.Fatalf("CLI subcommand %s missing in MCP", name)
		}
	}
	if len(mcpNames) != 7 || len(tools.Names()) != 7 {
		t.Fatalf("tool count mismatch")
	}
}

func TestConcurrentStores(t *testing.T) {
	rs := store.NewRecordStore(200)
	ls := store.NewLogStore(1000)
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				rs.Add(store.Record{Scenario: fmt.Sprintf("s%d", id%3+1), Method: "POST", Path: "/api/lab/x"})
				ls.Add("info", "test", "s1", "", "msg", nil)
			}
		}(g)
	}
	wg.Wait()
	if rs.CurrentSeq() != 800 || len(rs.List(store.RecordFilter{Limit: 500})) != 200 {
		t.Fatalf("record ring buffer mismatch: seq=%d len=%d", rs.CurrentSeq(), len(rs.List(store.RecordFilter{Limit: 500})))
	}
	logs, seq := ls.Query(store.LogFilter{Limit: 500})
	if seq != 800 || len(logs) != 500 || logs[0].Seq >= logs[len(logs)-1].Seq {
		t.Fatalf("log ring buffer mismatch")
	}
}
