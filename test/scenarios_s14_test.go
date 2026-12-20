package test

import (
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/url"
	"strings"
	"testing"

	"dingdong-pipeline-range/backend/crypto"
	"dingdong-pipeline-range/backend/scenarios"
	"dingdong-pipeline-range/backend/store"
)

func wrapHybridKey(t *testing.T, key []byte) string {
	t.Helper()
	pub, err := crypto.ParseRSAPublicKey(crypto.RSAPubDERB64)
	if err != nil {
		t.Fatal(err)
	}
	wrapped, err := crypto.RSAEncrypt("rsa-oaep-sha256", pub, key)
	if err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(wrapped)
}

func aesHybridBody(t *testing.T, key []byte, plain string) string {
	t.Helper()
	wire, err := crypto.SymmetricEncryptWith("aes-128-cbc", []byte(plain), key, crypto.IV16, nil)
	if err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(wire)
}

func requireErrorCode(t *testing.T, status int, body map[string]any, wantStatus int, wantCode string) {
	t.Helper()
	if status != wantStatus {
		t.Fatalf("期望 HTTP %d，实际 %d: %v", wantStatus, status, body)
	}
	if body["ok"] != false {
		t.Fatalf("错误响应 ok 应为 false: %v", body)
	}
	errObj, _ := body["error"].(map[string]any)
	if errObj == nil || errObj["code"] != wantCode {
		t.Fatalf("期望错误码 %s，实际 %v", wantCode, body)
	}
}

func decryptMixedResponse(t *testing.T, scheme, enc, order string, body []byte) map[string]any {
	t.Helper()
	raw := strings.TrimSpace(string(body))
	var wire []byte
	var err error
	if enc == "hex" {
		wire, err = hex.DecodeString(raw)
	} else {
		wire, err = base64.StdEncoding.DecodeString(raw)
	}
	if err != nil {
		t.Fatalf("%s 解码响应失败: %v", enc, err)
	}
	var plain []byte
	if scheme == "sm2" {
		priv, perr := crypto.ParseSM2PrivateKey(crypto.SM2PrivHex)
		if perr != nil {
			t.Fatal(perr)
		}
		plain, err = crypto.SM2Decrypt(priv, wire, order)
	} else {
		priv, perr := crypto.ParseRSAPrivateKey(crypto.RSAPrivDERB64)
		if perr != nil {
			t.Fatal(perr)
		}
		plain, err = crypto.RSADecrypt(scheme, priv, wire)
	}
	if err != nil {
		t.Fatalf("%s 解密响应失败: %v", scheme, err)
	}
	var out map[string]any
	if err := json.Unmarshal(plain, &out); err != nil {
		t.Fatalf("响应明文不是 JSON: %v (%s)", err, plain)
	}
	return out
}

func TestS14HybridEnvelope(t *testing.T) {
	_, ts := newTestServer(t)

	sample, lerr := scenarios.BuildSample("s14", scenarios.SampleOptions{})
	if lerr != nil {
		t.Fatalf("S14 默认样例失败: %v", lerr)
	}
	if sample.Request.Path != "/api/lab/hybrid/envelope" || sample.Request.Headers["X-Wrapped-Key"] == "" {
		t.Fatalf("混合信封样例不符: %+v", sample.Request)
	}
	status, body, hdr := postJSON(t, ts.URL, sample.Request.Path, []byte(sample.Request.Body), sample.Request.Headers)
	if status != 200 || body["ok"] != true {
		t.Fatalf("混合信封应 200，实际 %d %v", status, body)
	}
	if hdr.Get("X-Lab-Algorithm") != "aes-128-cbc" || hdr.Get("X-Lab-Scheme") != "rsa-oaep-sha256" || hdr.Get("X-Lab-Encoding") != "base64" {
		t.Fatalf("混合信封响应头不符: %v", hdr)
	}
	if body["format"] != "hybrid-envelope-v1" || body["algorithm"] != "aes-128-cbc" || body["scheme"] != "rsa-oaep-sha256" {
		t.Fatalf("响应信封元数据不符: %v", body)
	}
	headers, _ := body["headers"].(map[string]any)
	if headers == nil || headers["x-wrapped-key"] == "" || body["body_text"] == "" {
		t.Fatalf("响应信封缺少 headers.x-wrapped-key/body_text: %v", body)
	}

	// 响应体可按示例 9B 的字段路径解开：RSA 私钥解密钥 → AES 解密 body_text。
	wrappedResp, err := base64.StdEncoding.DecodeString(headers["x-wrapped-key"].(string))
	if err != nil {
		t.Fatal(err)
	}
	priv, err := crypto.ParseRSAPrivateKey(crypto.RSAPrivDERB64)
	if err != nil {
		t.Fatal(err)
	}
	respKey, err := crypto.RSADecrypt("rsa-oaep-sha256", priv, wrappedResp)
	if err != nil {
		t.Fatalf("响应密钥解封失败: %v", err)
	}
	if string(respKey) != crypto.Key128ASCII {
		t.Fatalf("响应解封 AES 密钥预期 %q，实际 %q", crypto.Key128ASCII, respKey)
	}
	respWire, err := base64.StdEncoding.DecodeString(body["body_text"].(string))
	if err != nil {
		t.Fatal(err)
	}
	respPlain, err := crypto.SymmetricDecryptWith("aes-128-cbc", respWire, respKey, crypto.IV16, nil)
	if err != nil {
		t.Fatalf("响应用信封密钥解密失败: %v", err)
	}
	var respObj map[string]any
	if err := json.Unmarshal(respPlain, &respObj); err != nil {
		t.Fatalf("响应明文不是 JSON: %v", err)
	}
	if respObj["ok"] != true || respObj["algorithm"] != "aes-128-cbc" || respObj["scheme"] != "rsa-oaep-sha256" {
		t.Fatalf("响应明文元数据不符: %v", respObj)
	}
	echo, _ := respObj["echo"].(map[string]any)
	if echo == nil || echo["hello"] != "hybrid" || echo["n"] != float64(1) {
		t.Fatalf("响应回显请求明文不符: %v", respObj)
	}

	// 检查台 validation：记录请求明文、算法标识与响应明文摘要。
	_, _, recBody := doReq(t, "GET", ts.URL+"/api/lab/records/"+hdr.Get("X-Lab-Record-Id"), nil, nil)
	rec := decodeJSON[store.Record](t, recBody)
	if !rec.Validation.OK || rec.Validation.Algorithm != "aes-128-cbc+rsa-oaep-sha256" || rec.Validation.DecryptedText != sample.Plaintext {
		t.Fatalf("检查台 validation 不符: %+v", rec.Validation)
	}
	if rec.Validation.BodySHA256 != crypto.SHA256Hex(respPlain) {
		t.Fatalf("validation.body_sha256 应为响应明文摘要: %q vs %q", rec.Validation.BodySHA256, crypto.SHA256Hex(respPlain))
	}
	if rec.Scenario != "s14" {
		t.Fatalf("记录场景应为 s14，实际 %q", rec.Scenario)
	}

	// 异常输入全部结构化 4xx。
	validHeader := map[string]string{"Content-Type": "text/plain", "X-Wrapped-Key": wrapHybridKey(t, crypto.Key128)}
	cases := []struct {
		name    string
		headers map[string]string
		body    string
		want    int
		code    string
	}{
		{"缺头", map[string]string{"Content-Type": "text/plain"}, sample.Request.Body, 400, "missing_wrapped_key"},
		{"头坏 Base64", map[string]string{"X-Wrapped-Key": "@@not-base64@@"}, sample.Request.Body, 400, "invalid_wrapped_key"},
		{"头密文长度错", map[string]string{"X-Wrapped-Key": base64.StdEncoding.EncodeToString(make([]byte, 256))}, sample.Request.Body, 400, "unwrap_failed"},
		{"解出密钥非16字节", map[string]string{"X-Wrapped-Key": wrapHybridKey(t, []byte("0123456789abcde"))}, sample.Request.Body, 400, "invalid_key"},
		{"请求体坏 Base64", validHeader, "@@not-base64@@", 400, "decrypt_failed"},
		{"请求体空", map[string]string{"X-Wrapped-Key": validHeader["X-Wrapped-Key"]}, "", 400, "decrypt_failed"},
		{"请求体截断密文", map[string]string{"X-Wrapped-Key": validHeader["X-Wrapped-Key"]}, base64.StdEncoding.EncodeToString([]byte("short")), 400, "decrypt_failed"},
		{"请求体非 JSON", validHeader, aesHybridBody(t, crypto.Key128, "not-json"), 400, "invalid_payload"},
		{"请求体空对象", validHeader, aesHybridBody(t, crypto.Key128, "{}"), 400, "invalid_payload"},
		{"请求体数组", validHeader, aesHybridBody(t, crypto.Key128, `[1,2]`), 400, "invalid_payload"},
		{"请求体 null", validHeader, aesHybridBody(t, crypto.Key128, "null"), 400, "invalid_payload"},
	}
	for _, tc := range cases {
		st, out, _ := postJSON(t, ts.URL, "/api/lab/hybrid/envelope", []byte(tc.body), tc.headers)
		requireErrorCode(t, st, out, tc.want, tc.code)
		if tc.name == "请求体非 JSON" {
			if out["error"] == nil {
				t.Fatalf("错误体缺少 error 字段: %v", out)
			}
		}
	}

	// 失败记录保留已解出的明文（invalid_payload 场景）。
	st, hdr2, _ := doReq(t, "POST", ts.URL+"/api/lab/hybrid/envelope", validHeader, []byte(aesHybridBody(t, crypto.Key128, "not-json")))
	if st != 400 {
		t.Fatalf("非 JSON 应 400，实际 %d", st)
	}
	_, _, recBody = doReq(t, "GET", ts.URL+"/api/lab/records/"+hdr2.Get("X-Lab-Record-Id"), nil, nil)
	rec = decodeJSON[store.Record](t, recBody)
	if rec.Validation.OK || rec.Validation.Code != "invalid_payload" || rec.Validation.DecryptedText != "not-json" {
		t.Fatalf("失败记录 validation 不符: %+v", rec.Validation)
	}
}

func TestS14MixedSymAsym(t *testing.T) {
	_, ts := newTestServer(t)

	for _, scheme := range crypto.EnvelopeSchemes {
		orders := []string{"c1c3c2"}
		if scheme == "sm2" {
			orders = []string{"c1c3c2", "c1c2c3"}
		}
		for _, enc := range []string{"base64", "hex"} {
			for _, order := range orders {
				sample, lerr := scenarios.BuildSample("s14", scenarios.SampleOptions{
					Variant: "mixed", Algorithm: scheme, Encoding: enc, Order: order,
				})
				if lerr != nil {
					t.Fatalf("s14 mixed 样例失败 %s/%s/%s: %v", scheme, enc, order, lerr)
				}
				path := sample.Request.Path
				if len(sample.Request.Query) > 0 {
					q := url.Values{}
					for k, v := range sample.Request.Query {
						q.Set(k, v)
					}
					path += "?" + q.Encode()
				}
				st, hdr, raw := doReq(t, "POST", ts.URL+path, sample.Request.Headers, []byte(sample.Request.Body))
				if st != 200 {
					t.Fatalf("%s/%s/%s 应 200，实际 %d %s", scheme, enc, order, st, raw)
				}
				if hdr.Get("X-Lab-Request-Algorithm") != "aes-128-cbc" || hdr.Get("X-Lab-Response-Scheme") != scheme || hdr.Get("X-Lab-Encoding") != enc {
					t.Fatalf("%s/%s/%s 响应头不符: %v", scheme, enc, order, hdr)
				}
				out := decryptMixedResponse(t, scheme, enc, order, raw)
				if out["ok"] != true || out["nonce"] != "nonce-20261218" || out["voucher"] != "V-8801" {
					t.Fatalf("%s/%s/%s 响应明文不符: %v", scheme, enc, order, out)
				}
				if out["request_algorithm"] != "aes-128-cbc" || out["response_scheme"] != scheme {
					t.Fatalf("%s/%s/%s 响应算法标识不符: %v", scheme, enc, order, out)
				}
				_, _, recBody := doReq(t, "GET", ts.URL+"/api/lab/records/"+hdr.Get("X-Lab-Record-Id"), nil, nil)
				rec := decodeJSON[store.Record](t, recBody)
				if !rec.Validation.OK || rec.Validation.Algorithm != "aes-128-cbc->"+scheme || rec.Validation.DecryptedText != sample.Plaintext {
					t.Fatalf("%s/%s/%s 检查台 validation 不符: %+v", scheme, enc, order, rec.Validation)
				}
			}
		}
	}

	// 默认查询参数（无 scheme/enc/order）与示例 5 配对：请求 AES-128-CBC Base64，响应 rsa-pkcs1 Base64。
	plain := `{"nonce":"nonce-20261218","voucher":"V-8801"}`
	wire, err := crypto.SymmetricEncrypt("aes-128-cbc", []byte(plain))
	if err != nil {
		t.Fatal(err)
	}
	st, _, raw := doReq(t, "POST", ts.URL+"/api/lab/mixed/sym-asym", map[string]string{"Content-Type": "text/plain"}, []byte(base64.StdEncoding.EncodeToString(wire)))
	if st != 200 {
		t.Fatalf("默认参数应 200，实际 %d %s", st, raw)
	}
	out := decryptMixedResponse(t, "rsa-pkcs1", "base64", "c1c3c2", raw)
	if out["nonce"] != "nonce-20261218" || out["response_scheme"] != "rsa-pkcs1" {
		t.Fatalf("默认响应解密不符: %v", out)
	}

	// enc=hex 且缺省 scheme：响应为 hex 编码的 rsa-pkcs1 密文。
	st, hdr, raw := doReq(t, "POST", ts.URL+"/api/lab/mixed/sym-asym?enc=hex", map[string]string{"Content-Type": "text/plain"}, []byte(hex.EncodeToString(wire)))
	if st != 200 || hdr.Get("X-Lab-Encoding") != "hex" {
		t.Fatalf("enc=hex 默认 scheme 应 200，实际 %d %v", st, hdr)
	}
	out = decryptMixedResponse(t, "rsa-pkcs1", "hex", "c1c3c2", raw)
	if out["nonce"] != "nonce-20261218" {
		t.Fatalf("enc=hex 响应解密不符: %v", out)
	}

	// 异常输入全部结构化 4xx。
	st, body, _ := postJSON(t, ts.URL, "/api/lab/mixed/sym-asym?scheme=bogus", []byte("x"), nil)
	requireErrorCode(t, st, body, 404, "unknown_scheme")
	st, body, _ = postJSON(t, ts.URL, "/api/lab/mixed/sym-asym?enc=bogus", []byte("x"), nil)
	requireErrorCode(t, st, body, 400, "invalid_encoding")
	st, body, _ = postJSON(t, ts.URL, "/api/lab/mixed/sym-asym?scheme=sm2&order=bad", []byte("x"), nil)
	requireErrorCode(t, st, body, 400, "invalid_order")
	st, body, _ = postJSON(t, ts.URL, "/api/lab/mixed/sym-asym?scheme=rsa-pkcs1&order=bad", []byte("x"), nil)
	requireErrorCode(t, st, body, 400, "invalid_order")
	st, body, _ = postJSON(t, ts.URL, "/api/lab/mixed/sym-asym", []byte("@@not-base64@@"), nil)
	requireErrorCode(t, st, body, 400, "decrypt_failed")
	st, body, _ = postJSON(t, ts.URL, "/api/lab/mixed/sym-asym", []byte(""), nil)
	requireErrorCode(t, st, body, 400, "decrypt_failed")
	st, body, _ = postJSON(t, ts.URL, "/api/lab/mixed/sym-asym?enc=hex", []byte("zz"), nil)
	requireErrorCode(t, st, body, 400, "decrypt_failed")

	for _, badPlain := range []string{"not-json", "{}", `{"nonce":"short","voucher":"V"}`, `{"nonce":"nonce-20261218","voucher":""}`} {
		badWire, _ := crypto.SymmetricEncrypt("aes-128-cbc", []byte(badPlain))
		st, body, _ := postJSON(t, ts.URL, "/api/lab/mixed/sym-asym", []byte(base64.StdEncoding.EncodeToString(badWire)), nil)
		requireErrorCode(t, st, body, 400, "invalid_payload")
	}

	// RSA-OAEP-SHA256 响应明文上限 190 字节：超长 voucher 应返回 400 plaintext_too_long（不得 500）。
	longPlain, _ := json.Marshal(map[string]any{"nonce": "nonce-20261218", "voucher": strings.Repeat("V", 300)})
	longWire, _ := crypto.SymmetricEncrypt("aes-128-cbc", longPlain)
	st, body, _ = postJSON(t, ts.URL, "/api/lab/mixed/sym-asym?scheme=rsa-oaep-sha256", []byte(base64.StdEncoding.EncodeToString(longWire)), nil)
	requireErrorCode(t, st, body, 400, "plaintext_too_long")
}

func TestS14RegisteredInInfoAndTools(t *testing.T) {
	_, ts := newTestServer(t)

	st, _, raw := doReq(t, "GET", ts.URL+"/api/lab/meta?scenario=s14", nil, nil)
	if st != 200 {
		t.Fatalf("info s14 应 200，实际 %d %s", st, raw)
	}
	meta := decodeJSON[struct {
		Scenarios []scenarios.ScenarioMeta `json:"scenarios"`
	}](t, raw)
	if len(meta.Scenarios) != 1 || meta.Scenarios[0].ID != "s14" || len(meta.Scenarios[0].Endpoints) != 2 {
		t.Fatalf("s14 元数据不符: %+v", meta.Scenarios)
	}
	paths := []string{meta.Scenarios[0].Endpoints[0].Path, meta.Scenarios[0].Endpoints[1].Path}
	joined := strings.Join(paths, ",")
	if !strings.Contains(joined, "/api/lab/hybrid/envelope") || !strings.Contains(joined, "/api/lab/mixed/sym-asym") {
		t.Fatalf("s14 端点列表缺少新端点: %v", paths)
	}

	st, _, raw = doReq(t, "GET", ts.URL+"/api/lab/tools", nil, nil)
	if st != 200 {
		t.Fatalf("tools 应 200，实际 %d", st)
	}
	var toolList struct {
		Tools []struct {
			Name        string `json:"name"`
			Description string `json:"description"`
			InputSchema struct {
				Properties map[string]struct {
					Description string `json:"description"`
				} `json:"properties"`
			} `json:"inputSchema"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(raw, &toolList); err != nil {
		t.Fatalf("tools 解析失败: %v", err)
	}
	for _, tool := range toolList.Tools {
		if tool.Name == "info" && !strings.Contains(tool.Description, "S1–S14") {
			t.Fatalf("info 工具描述未更新为 S1–S14: %q", tool.Description)
		}
		if tool.Name == "sample" && !strings.Contains(tool.InputSchema.Properties["scenario"].Description, "s1–s14") {
			t.Fatalf("sample 工具场景描述未更新为 s1–s14: %q", tool.InputSchema.Properties["scenario"].Description)
		}
	}

	_, lerr := scenarios.BuildSample("s99", scenarios.SampleOptions{})
	if lerr == nil || lerr.Code != "unknown_scenario" || !strings.Contains(lerr.Message, "s1–s14") {
		t.Fatalf("未知场景错误应提示 s1–s14: %v", lerr)
	}
	mixed, lerr := scenarios.BuildSample("s14", scenarios.SampleOptions{Variant: "mixed", Algorithm: "sm2", Encoding: "hex", Order: "c1c2c3"})
	if lerr != nil || mixed.Request.Query["order"] != "c1c2c3" || mixed.Request.Query["enc"] != "hex" {
		t.Fatalf("s14 mixed sm2 样例不符: %+v %v", mixed, lerr)
	}
}
