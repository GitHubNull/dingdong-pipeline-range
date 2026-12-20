package test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"dingdong-pipeline-range/backend/scenarios"
)

func postJSON(t *testing.T, tsURL, path string, body []byte, headers map[string]string) (int, map[string]any, http.Header) {
	t.Helper()
	req, err := http.NewRequest("POST", tsURL+path, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var decoded map[string]any
	_ = json.Unmarshal(raw, &decoded)
	return resp.StatusCode, decoded, resp.Header
}

func TestS11FlowRoutePorts(t *testing.T) {
	_, ts := newTestServer(t)
	status, body, _ := postJSON(t, ts.URL, "/api/lab/flow/route", []byte(`{"kind":"a"}`), nil)
	if status != 200 || body["port"] != "0" {
		t.Fatalf("kind=a 应 port=0，实际 %v %v", status, body)
	}
	status, body, _ = postJSON(t, ts.URL, "/api/lab/flow/route", []byte(`{"kind":"b"}`), nil)
	if status != 200 || body["port"] != "1" {
		t.Fatalf("kind=b 应 port=1，实际 %v %v", status, body)
	}
	status, body, _ = postJSON(t, ts.URL, "/api/lab/flow/route", []byte(`{"kind":"other"}`), nil)
	if status != 200 || body["port"] != "otherwise" {
		t.Fatalf("kind=other 应 otherwise，实际 %v %v", status, body)
	}
	status, _, _ = postJSON(t, ts.URL, "/api/lab/flow/route", []byte("not-json"), nil)
	if status != 400 {
		t.Fatalf("非法 JSON 应 400，实际 %v", status)
	}
}

func TestS11FlowRewriteEcho(t *testing.T) {
	_, ts := newTestServer(t)
	status, body, _ := postJSON(t, ts.URL, "/api/lab/flow/rewrite?v=1", []byte("hello"), map[string]string{"X-Dd-Mark": "yes"})
	if status != 200 {
		t.Fatalf("status=%v", status)
	}
	headers := body["headers"].(map[string]any)
	if headers["x-dd-mark"] != "yes" {
		t.Fatalf("回显头缺失: %v", headers)
	}
	if body["body_text"] != "hello" {
		t.Fatalf("回显正文不符: %v", body["body_text"])
	}
	if body["query"].(map[string]any)["v"] != "1" {
		t.Fatalf("回显查询不符: %v", body["query"])
	}
}

func TestS11TemplateAndRange(t *testing.T) {
	_, ts := newTestServer(t)
	status, body, _ := postJSON(t, ts.URL, "/api/lab/flow/template", []byte("dd-template:flow-ok"), nil)
	if status != 200 || body["value"] != "flow-ok" {
		t.Fatalf("template 期望 200/value=flow-ok，实际 %v %v", status, body)
	}
	status, _, _ = postJSON(t, ts.URL, "/api/lab/flow/template", []byte("{{var}}"), nil)
	if status != 400 {
		t.Fatalf("未渲染字面量应 400，实际 %v", status)
	}
	status, body, _ = postJSON(t, ts.URL, "/api/lab/flow/range", []byte("50"), nil)
	if status != 200 || body["in_range"] != true {
		t.Fatalf("range 50 应在区间内，实际 %v %v", status, body)
	}
	status, _, _ = postJSON(t, ts.URL, "/api/lab/flow/range", []byte("150"), nil)
	if status != 400 {
		t.Fatalf("range 150 应 400，实际 %v", status)
	}
}

func TestS11FlowResponseMarkers(t *testing.T) {
	_, ts := newTestServer(t)
	resp, err := http.Get(ts.URL + "/api/lab/flow/response")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.Header.Get("X-Rewrite-Me") != "yes" {
		t.Fatalf("缺少 X-Rewrite-Me 标记头: %v", resp.Header)
	}
	body, _ := io.ReadAll(resp.Body)
	if !strings.HasPrefix(string(body), "dd-response:") {
		t.Fatalf("响应体缺少 dd-response: 前缀: %q", body)
	}
}

func TestS12SeqSplitJoin(t *testing.T) {
	_, ts := newTestServer(t)
	status, body, _ := postJSON(t, ts.URL, "/api/lab/seq/split-join", []byte(`["alpha","beta"]`), nil)
	if status != 200 || body["count"] != float64(2) {
		t.Fatalf("期望 count=2，实际 %v %v", status, body)
	}
	if body["items_sha256"] == "" {
		t.Fatalf("缺少 items_sha256")
	}
	status, _, _ = postJSON(t, ts.URL, "/api/lab/seq/split-join", []byte(`{"a":1}`), nil)
	if status != 400 {
		t.Fatalf("非数组应 400，实际 %v", status)
	}
	status, _, _ = postJSON(t, ts.URL, "/api/lab/seq/split-join", []byte(`[{"a":1}]`), nil)
	if status != 400 {
		t.Fatalf("对象元素应 400，实际 %v", status)
	}
}

func TestS12ParseEndpoints(t *testing.T) {
	_, ts := newTestServer(t)

	// json：token 对象 + X-Expected-Token。
	status, body, header := postJSON(t, ts.URL, "/api/lab/parse/json", []byte(`{"token":"tok-2026"}`), nil)
	if status != 200 || body["token"] != "tok-2026" || header.Get("X-Expected-Token") != "tok-2026" {
		t.Fatalf("parse/json 不符: %v %v %v", status, body, header)
	}
	status, _, _ = postJSON(t, ts.URL, "/api/lab/parse/json", []byte(`{"token":""}`), nil)
	if status != 400 {
		t.Fatalf("空 token 应 400，实际 %v", status)
	}

	// xml：<user> 结构回显。
	status, body, _ = postJSON(t, ts.URL, "/api/lab/parse/xml", []byte(`<user><name>叮咚</name><tag>a</tag><tag>b</tag></user>`), nil)
	if status != 200 {
		t.Fatalf("parse/xml 应 200，实际 %v", status)
	}
	user := body["user"].(map[string]any)
	if user["name"] != "叮咚" {
		t.Fatalf("xml name 不符: %v", user)
	}

	// yaml：token 键。
	status, body, _ = postJSON(t, ts.URL, "/api/lab/parse/yaml", []byte("token: tok-2026\n"), nil)
	if status != 200 || body["token"] != "tok-2026" {
		t.Fatalf("parse/yaml 不符: %v %v", status, body)
	}

	// csv：name,age 表头。
	status, body, _ = postJSON(t, ts.URL, "/api/lab/parse/csv", []byte("name,age\n叮咚,3\n小明,5\n"), nil)
	if status != 200 || body["rows"] != float64(2) {
		t.Fatalf("parse/csv 不符: %v %v", status, body)
	}

	// html：确定性页面含 li.item 与 a#link。
	resp, err := http.Get(ts.URL + "/api/lab/parse/html")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	page, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(page), `li class="item"`) || !strings.Contains(string(page), `id="link"`) {
		t.Fatalf("html 页面结构不符: %q", page[:min(len(page), 120)])
	}
}

func TestS12SampleVariants(t *testing.T) {
	_, ts := newTestServer(t)
	cases := []struct{ variant, method, path string }{
		{"", "POST", "/api/lab/seq/split-join"},
		{"split-join", "POST", "/api/lab/seq/split-join"},
		{"json", "POST", "/api/lab/parse/json"},
		{"xml", "POST", "/api/lab/parse/xml"},
		{"yaml", "POST", "/api/lab/parse/yaml"},
		{"csv", "POST", "/api/lab/parse/csv"},
		{"html", "GET", "/api/lab/parse/html"},
	}
	for _, tc := range cases {
		sample, lerr := scenarios.BuildSample("s12", scenarios.SampleOptions{Variant: tc.variant})
		if lerr != nil {
			t.Fatalf("s12 variant %q 生成样例失败: %v", tc.variant, lerr)
		}
		if sample.Request.Method != tc.method || sample.Request.Path != tc.path {
			t.Fatalf("s12 variant %q 请求不符: %s %s", tc.variant, sample.Request.Method, sample.Request.Path)
		}
		if sample.Expected["status"] != 200 {
			t.Fatalf("s12 variant %q 期望状态应为 200: %v", tc.variant, sample.Expected)
		}
		st, _, raw := doReq(t, sample.Request.Method, ts.URL+sample.Request.Path, sample.Request.Headers, []byte(sample.Request.Body))
		if st != 200 {
			t.Fatalf("s12 variant %q 样例发送应 200，实际 %d: %s", tc.variant, st, raw)
		}
	}
	if _, lerr := scenarios.BuildSample("s12", scenarios.SampleOptions{Variant: "bogus"}); lerr == nil {
		t.Fatal("未知 s12 variant 应返回错误")
	}
}

func TestS13Endpoints(t *testing.T) {
	_, ts := newTestServer(t)

	// fn/echo：dd-fn: 前缀。
	status, body, _ := postJSON(t, ts.URL, "/api/lab/fn/echo", []byte("dd-fn:payload-ok"), nil)
	if status != 200 || body["payload"] != "payload-ok" {
		t.Fatalf("fn/echo 不符: %v %v", status, body)
	}
	status, _, _ = postJSON(t, ts.URL, "/api/lab/fn/echo", []byte("raw"), nil)
	if status != 400 {
		t.Fatalf("缺前缀应 400，实际 %v", status)
	}

	// net/callback：code=201 → 201 + token；code=404 → 404。
	resp, err := http.Get(ts.URL + "/api/lab/net/callback?code=201")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var cb map[string]any
	raw, _ := io.ReadAll(resp.Body)
	_ = json.Unmarshal(raw, &cb)
	if resp.StatusCode != 201 || cb["token"] != "cb-201" {
		t.Fatalf("callback 201 不符: %v %v", resp.StatusCode, cb)
	}
	resp2, err := http.Get(ts.URL + "/api/lab/net/callback?code=404")
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != 404 {
		t.Fatalf("callback 404 不符: %v", resp2.StatusCode)
	}

	// exec/echo：X-Exec-Marker 头。
	status, body, _ = postJSON(t, ts.URL, "/api/lab/exec/echo", []byte("ping"), map[string]string{"X-Exec-Marker": "dd-exec"})
	if status != 200 || body["body_sha256"] == "" {
		t.Fatalf("exec/echo 不符: %v %v", status, body)
	}
	status, _, _ = postJSON(t, ts.URL, "/api/lab/exec/echo", []byte("ping"), nil)
	if status != 400 {
		t.Fatalf("缺标记头应 400，实际 %v", status)
	}

	// file/roundtrip：dd-file: 前缀。
	status, body, _ = postJSON(t, ts.URL, "/api/lab/file/roundtrip", []byte("dd-file:pipeline-io-ok"), nil)
	if status != 200 || body["content"] != "pipeline-io-ok" {
		t.Fatalf("file/roundtrip 不符: %v %v", status, body)
	}
}

func TestS11S13RegisteredInInfo(t *testing.T) {
	srv, ts := newTestServer(t)
	_ = srv
	resp, err := http.Get(ts.URL + "/api/lab/meta?scenario=s11")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("info s11 应 200，实际 %v", resp.StatusCode)
	}
	for _, id := range []string{"s12", "s13"} {
		resp, err := http.Get(ts.URL + "/api/lab/meta?scenario=" + id)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != 200 {
			t.Fatalf("info %s 应 200，实际 %v", id, resp.StatusCode)
		}
	}
}
