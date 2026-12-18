package scenarios

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"dingdong-pipeline-range/backend/crypto"
	"dingdong-pipeline-range/backend/laberr"
	"dingdong-pipeline-range/backend/store"
)

func FailCase(in *Input) (*Output, *laberr.Error) {
	name := strings.TrimPrefix(in.Path, "/api/lab/fail/")
	cipher := canonicalCipherText("fail-case-" + name)
	headers := map[string]string{"Content-Type": "text/plain; charset=utf-8"}
	body := cipher
	switch name {
	case "bad-cipher":
		headers["X-Enc-Key"] = crypto.Key128Hex
		body = "@@not-valid-base64@@"
	case "wrong-key":
		headers["X-Enc-Key"] = crypto.WrongKeyHex
	case "no-key":
	case "wrong-iv":
		headers["X-Enc-Key"] = crypto.Key128Hex
		headers["X-Enc-Iv"] = crypto.WrongIVHex
	default:
		return failOut(404, "unknown_fail_case", fmt.Sprintf("未知失败样例 %q", name), "")
	}
	return &Output{
		Status:  200,
		Headers: headers,
		Body:    []byte(body),
		Validation: store.Validation{
			OK: true, Algorithm: "fail-open-fixture", BodySHA256: sha256Sum([]byte(body)),
			Extra: map[string]any{"case": name, "note": "本端点恒返回 200，供流水线制造节点失败并验证 fail-open"},
		},
	}, nil
}

func PlainJSON(in *Input) (*Output, *laberr.Error) {
	var received any
	trimmed := strings.TrimSpace(string(in.Body))
	if trimmed == "" {
		received = nil
	} else if json.Unmarshal(in.Body, &received) != nil {
		received = string(in.Body)
	}
	return JSONOutput(200, map[string]any{
		"ok": true, "received": received, "bytes": len(in.Body),
	}, store.Validation{OK: true, Algorithm: "plain-control", BodySHA256: sha256Sum(in.Body), DecryptedText: trimmed}), nil
}

func Whoami(in *Input) (*Output, *laberr.Error) {
	headers := make(map[string]string, len(in.Headers))
	for k, vals := range in.Headers {
		headers[strings.ToLower(k)] = strings.Join(vals, ", ")
	}
	headers["host"] = in.Host
	resp := map[string]any{
		"ok": true, "method": in.Method, "path": in.Path, "query": in.RawQuery,
		"host": in.Host, "headers": headers,
		"body_sha256": sha256Sum(in.Body), "body_bytes": len(in.Body),
	}
	return JSONOutput(200, resp, store.Validation{
		OK: true, Algorithm: "whoami", BodySHA256: sha256Sum(in.Body),
		Extra: map[string]any{"observed_host": in.Host, "observed_headers": headers},
	}), nil
}

func Redirect(in *Input) (*Output, *laberr.Error) {
	to := in.Query.Get("to")
	if !strings.HasPrefix(to, "/api/lab/") || strings.HasPrefix(to, "//") || strings.ContainsAny(to, "\r\n") {
		return failOut(400, "invalid_redirect_target", "to 必须以 /api/lab/ 开头", "")
	}
	hops := 0
	if raw := in.Query.Get("hops"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 0 || v > 6 {
			return failOut(400, "invalid_hops", "hops 须为 0–6 的整数", "")
		}
		hops = v
	}
	target := to
	if hops > 0 {
		q := url.Values{}
		q.Set("to", to)
		q.Set("hops", strconv.Itoa(hops-1))
		target = "/api/lab/redirect?" + q.Encode()
	}
	return &Output{
		Status:  302,
		Headers: map[string]string{"Location": target, "Content-Type": "application/json; charset=utf-8"},
		Body:    []byte(fmt.Sprintf(`{"ok":true,"redirect_to":%q,"remaining_hops":%d}`, target, hops)),
		Validation: store.Validation{
			OK: true, Algorithm: "redirect", BodySHA256: sha256Sum([]byte(target)),
			Extra: map[string]any{"location": target, "remaining_hops": hops},
		},
	}, nil
}
