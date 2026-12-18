package test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"dingdong-pipeline-range/backend/codecs"
	"dingdong-pipeline-range/backend/crypto"
	"dingdong-pipeline-range/backend/scenarios"
	"dingdong-pipeline-range/backend/server"
	"dingdong-pipeline-range/backend/store"
)

func newTestServer(t *testing.T) (*server.Server, *httptest.Server) {
	t.Helper()
	srv := server.New(server.Config{Host: "127.0.0.1", Port: 18090, RecordCapacity: 200, LogCapacity: 1500})
	ts := httptest.NewServer(srv.Handler())
	srv.Tools.BaseURL = ts.URL
	srv.Tools.MCPURL = ts.URL + "/mcp"
	t.Cleanup(ts.Close)
	return srv, ts
}

func doReq(t *testing.T, method, url string, headers map[string]string, body []byte) (int, http.Header, []byte) {
	t.Helper()
	req, err := http.NewRequest(method, url, bytes.NewReader(body))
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
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header, b
}

func decodeJSON[T any](t *testing.T, b []byte) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatalf("unmarshal %s: %v", b, err)
	}
	return v
}

func TestScenarioS1ToS3(t *testing.T) {
	srv, ts := newTestServer(t)
	// S1 valid + plaintext control + invalid amount
	st, hdr, body := doReq(t, "POST", ts.URL+"/api/lab/secret/settlement", map[string]string{"Content-Type": "text/plain"}, mustCipherB64(t, `{"order":"DD-1","amount":99,"note":"n"}`))
	if st != 200 || hdr.Get("X-Lab-Scenario") != "s1" || hdr.Get("X-Enc-Key") != crypto.Key128Hex {
		t.Fatalf("S1 failed: %d %v %s", st, hdr, body)
	}
	if len(hdr.Get("X-Lab-Record-Id")) == 0 || len(hdr.Get("X-Lab-Request-Sha256")) != 64 {
		t.Fatalf("missing diagnostic headers: %v", hdr)
	}
	respWire, _ := base64.StdEncoding.DecodeString(string(body))
	respPlain, err := crypto.SymmetricDecrypt("aes-128-cbc", respWire)
	if err != nil || !strings.Contains(string(respPlain), `"settled_amount":99`) {
		t.Fatalf("S1 response decrypt: %v %s", err, respPlain)
	}
	_, _, detailBody := doReq(t, "GET", ts.URL+"/api/lab/records/"+hdr.Get("X-Lab-Record-Id"), nil, nil)
	s1Rec := decodeJSON[store.Record](t, detailBody)
	if s1Rec.Status != 200 || s1Rec.ResponseBytes != len(body) || s1Rec.ResponseBodySHA256 != crypto.SHA256Hex(body) || len(s1Rec.ResponseBodyB64) == 0 {
		t.Fatalf("S1 stored response mismatch: status=%d bytes=%d want=%d sha=%s want=%s", s1Rec.Status, s1Rec.ResponseBytes, len(body), s1Rec.ResponseBodySHA256, crypto.SHA256Hex(body))
	}
	st, _, b := doReq(t, "POST", ts.URL+"/api/lab/secret/settlement", nil, []byte(`{"order":"DD-1"}`))
	if st != 400 || decodeJSON[map[string]any](t, b)["ok"] != false {
		t.Fatalf("S1 plaintext should 400: %d %s", st, b)
	}
	errRecs := srv.Records.List(store.RecordFilter{Limit: 1})
	if len(errRecs) != 1 || errRecs[0].Status != 400 || errRecs[0].ResponseBytes != len(b) || errRecs[0].ResponseBodySHA256 != crypto.SHA256Hex(b) {
		t.Fatalf("S1 400 stored response mismatch: %+v", errRecs)
	}
	st, _, b = doReq(t, "POST", ts.URL+"/api/lab/secret/settlement", nil, mustCipherB64(t, `{"order":"DD-1","amount":-5,"note":"n"}`))
	if st != 400 || !strings.Contains(string(b), "invalid_payload") {
		t.Fatalf("S1 negative amount should 400 invalid_payload: %d %s", st, b)
	}

	// S2 all 7 algorithms x base64/hex
	for _, alg := range crypto.SymmetricAlgorithms {
		for _, enc := range []string{"base64", "hex"} {
			sample, lerr := scenarios.BuildSample("s2", scenarios.SampleOptions{Algorithm: alg, Encoding: enc})
			if lerr != nil {
				t.Fatal(lerr)
			}
			st, _, b := doReq(t, "POST", ts.URL+sample.Request.Path+"?enc="+enc, nil, []byte(sample.Request.Body))
			if st != 200 {
				t.Fatalf("S2 %s/%s failed: %d %s", alg, enc, st, b)
			}
		}
	}
	st, _, _ = doReq(t, "POST", ts.URL+"/api/lab/cipher/des", nil, []byte("AA=="))
	if st != 404 {
		t.Fatalf("unknown algorithm should 404, got %d", st)
	}

	// S3 RSA + SM2 all variants
	for _, scheme := range crypto.EnvelopeSchemes {
		orders := []string{"c1c3c2"}
		if scheme == "sm2" {
			orders = []string{"c1c3c2", "c1c2c3"}
		}
		for _, order := range orders {
			sample, _ := scenarios.BuildSample("s3", scenarios.SampleOptions{Algorithm: scheme, Order: order, Encoding: "hex"})
			q := url.Values{"enc": {"hex"}, "order": {order}}
			st, _, b := doReq(t, "POST", ts.URL+sample.Request.Path+"?"+q.Encode(), nil, []byte(sample.Request.Body))
			if st != 200 {
				t.Fatalf("S3 %s/%s failed: %d %s", scheme, order, st, b)
			}
		}
	}
}

func decodeLayeredContains(t *testing.T, wire []byte, want string) bool {
	t.Helper()
	l1, err := base64.RawURLEncoding.DecodeString(strings.TrimSpace(string(wire)))
	if err != nil {
		return false
	}
	l2, err := crypto.SymmetricDecrypt("aes-128-cbc", l1)
	if err != nil {
		return false
	}
	plain, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(l2)))
	return err == nil && strings.Contains(string(plain), want)
}

func mustCipherB64(t *testing.T, plain string) []byte {
	t.Helper()
	w, err := crypto.SymmetricEncrypt("aes-128-cbc", []byte(plain))
	if err != nil {
		t.Fatal(err)
	}
	return []byte(base64.StdEncoding.EncodeToString(w))
}

func TestScenarioS4ToS7(t *testing.T) {
	_, ts := newTestServer(t)
	st, hdr, body := doReq(t, "GET", ts.URL+"/api/lab/digest/display", nil, nil)
	if st != 200 || string(body) != "digest-me-ok" {
		t.Fatalf("S4 display: %d", st)
	}
	for _, pair := range [][2]string{{"Md5", "md5"}, {"Sha1", "sha1"}, {"Sha256", "sha256"}, {"Sm3", "sm3"}} {
		for _, enc := range [][2]string{{"Hex", "hex"}, {"B64", "base64"}} {
			want, _ := crypto.DigestEncoded(pair[1], enc[1], body)
			if hdr.Get("X-Expected-"+pair[0]+"-"+enc[0]) != want {
				t.Fatalf("digest header mismatch %s-%s", pair[0], enc[0])
			}
		}
	}
	st, hdr, body = doReq(t, "GET", ts.URL+"/api/lab/binary?bytes=1024", nil, nil)
	if st != 200 || len(body) != 1024 || body[255] != 255 || body[256] != 0 || hdr.Get("X-Lab-Body-Sha256") != crypto.SHA256Hex(body) {
		t.Fatalf("S4 binary mismatch")
	}
	st, _, _ = doReq(t, "GET", ts.URL+"/api/lab/binary?bytes=1048577", nil, nil)
	if st != 400 {
		t.Fatalf("binary >1MiB should 400, got %d", st)
	}
	st, hdr, _ = doReq(t, "GET", ts.URL+"/api/lab/derived", nil, nil)
	seed := hdr.Get("X-Key-Seed")
	if seed != crypto.DerivedSeed {
		t.Fatalf("derived seed header missing")
	}

	// S5 all codecs + layered
	for _, codec := range codecs.All {
		sample, _ := scenarios.BuildSample("s5", scenarios.SampleOptions{Codec: codec})
		var payload []byte
		if sample.Request.BodyEncoding == "base64" {
			payload, _ = base64.StdEncoding.DecodeString(sample.Request.Body)
		} else {
			payload = []byte(sample.Request.Body)
		}
		st, _, b := doReq(t, "POST", ts.URL+sample.Request.Path, map[string]string{"Content-Type": sample.Request.Headers["Content-Type"]}, payload)
		if st != 200 {
			t.Fatalf("S5 codec %s failed: %d %s", codec, st, b)
		}
	}
	sample, _ := scenarios.BuildSample("s5", scenarios.SampleOptions{Variant: "layered"})
	st, _, b := doReq(t, "POST", ts.URL+"/api/lab/layered", nil, []byte(sample.Request.Body))
	if st != 200 || !decodeLayeredContains(t, b, "双层封装") {
		t.Fatalf("S5 layered failed: %d %s", st, b)
	}

	// S6 json / form / header / query
	for _, v := range []string{"json", "form", "header", "query"} {
		s, _ := scenarios.BuildSample("s6", scenarios.SampleOptions{Variant: v})
		u := ts.URL + s.Request.Path
		if len(s.Request.Query) > 0 {
			q := url.Values{}
			for k, val := range s.Request.Query {
				q.Set(k, val)
			}
			u += "?" + q.Encode()
		}
		st, _, b := doReq(t, s.Request.Method, u, s.Request.Headers, []byte(s.Request.Body))
		if st != 200 || !strings.Contains(string(b), "grant-ok-2026") {
			t.Fatalf("S6 %s failed: %d %s", v, st, b)
		}
	}

	// S7 five sources
	for _, v := range []string{"json", "form", "query", "body", "fragmented"} {
		s, _ := scenarios.BuildSample("s7", scenarios.SampleOptions{Variant: v})
		st, _, b := doReq(t, s.Request.Method, ts.URL+s.Request.Path, nil, nil)
		if st != 200 {
			t.Fatalf("S7 %s failed: %d %s", v, st, b)
		}
	}
}

func TestScenarioS8ToS10AndLimits(t *testing.T) {
	srv, ts := newTestServer(t)
	signSample, _ := scenarios.BuildSample("s8", scenarios.SampleOptions{Variant: "sign"})
	st, _, _ := doReq(t, "POST", ts.URL+"/api/lab/custom/sign", signSample.Request.Headers, []byte(signSample.Request.Body))
	if st != 200 {
		t.Fatalf("S8 sign failed: %d", st)
	}
	st, _, b := doReq(t, "POST", ts.URL+"/api/lab/custom/sign", map[string]string{"X-Custom-Sign": "SIG:bad"}, []byte(`{"tampered":1}`))
	if st != 400 || !strings.Contains(string(b), "expected_sign") {
		t.Fatalf("S8 sign mismatch should include expected_sign: %d %s", st, b)
	}
	for _, v := range []string{"obfuscate", "setvar"} {
		s, _ := scenarios.BuildSample("s8", scenarios.SampleOptions{Variant: v})
		st, _, b := doReq(t, s.Request.Method, ts.URL+s.Request.Path, s.Request.Headers, []byte(s.Request.Body))
		if st != 200 {
			t.Fatalf("S8 %s failed: %d %s", v, st, b)
		}
	}

	for _, fc := range []string{"bad-cipher", "wrong-key", "no-key", "wrong-iv"} {
		st, hdr, _ := doReq(t, "GET", ts.URL+"/api/lab/fail/"+fc, nil, nil)
		if st != 200 || hdr.Get("X-Lab-Scenario") != "s9" {
			t.Fatalf("S9 fail fixture %s: %d", fc, st)
		}
	}
	st, _, _ = doReq(t, "POST", ts.URL+"/api/lab/plain/json", map[string]string{"Content-Type": "application/json"}, []byte(`{"a":1}`))
	if st != 200 {
		t.Fatalf("S9 plain/json: %d", st)
	}

	st, _, b = doReq(t, "POST", ts.URL+"/api/lab/whoami?page=1", map[string]string{"X-Custom": "abc"}, []byte("raw-body"))
	if st != 200 || !strings.Contains(string(b), `"x-custom":"abc"`) || !strings.Contains(string(b), `"body_bytes":8`) {
		t.Fatalf("S10 whoami: %d %s", st, b)
	}
	noRedirect := &http.Client{CheckRedirect: func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse }}
	cur := ts.URL + "/api/lab/redirect?to=/api/lab/whoami&hops=2"
	hops := 0
	for {
		resp, err := noRedirect.Get(cur)
		if err != nil {
			t.Fatal(err)
		}
		respBytes, _ := io.ReadAll(resp.Body)
		respID := resp.Header.Get("X-Lab-Record-Id")
		resp.Body.Close()
		_, _, recBody := doReq(t, "GET", ts.URL+"/api/lab/records/"+respID, nil, nil)
		hopRec := decodeJSON[store.Record](t, recBody)
		if hopRec.Status != resp.StatusCode || hopRec.ResponseBytes != len(respBytes) || hopRec.ResponseBodySHA256 != crypto.SHA256Hex(respBytes) {
			t.Fatalf("redirect hop record mismatch: status=%d/%d bytes=%d/%d", hopRec.Status, resp.StatusCode, hopRec.ResponseBytes, len(respBytes))
		}
		if resp.StatusCode != 302 {
			break
		}
		hops++
		loc, _ := resp.Location()
		cur = loc.String()
	}
	if hops != 3 {
		t.Fatalf("expected 3 redirects, got %d", hops)
	}
	st, _, _ = doReq(t, "GET", ts.URL+"/api/lab/redirect?to=https://evil.example&hops=0", nil, nil)
	if st != 400 {
		t.Fatalf("external redirect target must be rejected, got %d", st)
	}

	// 1 MiB boundary: exactly 1 MiB accepted (400 from scenario decode, NOT 413); 1 MiB+1 rejected 413
	st, _, _ = doReq(t, "POST", ts.URL+"/api/lab/plain/json", nil, bytes.Repeat([]byte("a"), 1048576))
	if st != 200 {
		t.Fatalf("1 MiB exact should succeed, got %d", st)
	}
	st, _, b = doReq(t, "POST", ts.URL+"/api/lab/plain/json", nil, bytes.Repeat([]byte("a"), 1048577))
	if st != 413 || !strings.Contains(string(b), "body_too_large") {
		t.Fatalf("1 MiB+1 should 413, got %d %s", st, b)
	}

	// Verify diagnostic X-Lab-Request-Sha256 matches stored record (413 itself is not a completed business record)
	recs := srv.Records.List(store.RecordFilter{Limit: 1})
	if len(recs) == 0 || recs[0].BodySHA256 != crypto.SHA256Hex(bytes.Repeat([]byte("a"), 1048576)) {
		t.Fatalf("latest record sha mismatch")
	}

	// REST query params must coerce numeric and boolean types identically to MCP arguments
	st, _, b = doReq(t, "GET", ts.URL+"/api/lab/records?limit=200&scenario=s9&validation_ok=true", nil, nil)
	if st != 200 {
		t.Fatalf("REST records with limit=200 should 200, got %d %s", st, b)
	}
	listRes := decodeJSON[struct {
		Records []store.Record `json:"records"`
		Count   int            `json:"count"`
	}](t, b)
	if listRes.Count == 0 {
		t.Fatalf("REST records validation_ok=true filter returned 0 records")
	}
	for _, rec := range listRes.Records {
		if rec.Scenario != "s9" || !rec.Validation.OK {
			t.Fatalf("REST records filter mismatch: %+v", rec)
		}
	}
	st, _, _ = doReq(t, "GET", ts.URL+"/api/lab/records?limit=201", nil, nil)
	if st != 400 {
		t.Fatalf("REST records limit=201 should still 400, got %d", st)
	}
	fmt.Println("scenarios S1-S10 & limits OK")
}
