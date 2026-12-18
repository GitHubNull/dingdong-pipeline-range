package scenarios

import (
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"strings"

	"dingdong-pipeline-range/backend/crypto"
	"dingdong-pipeline-range/backend/laberr"
	"dingdong-pipeline-range/backend/store"
)

func ExpectedCustomSign(rawBody []byte) string {
	payload := append([]byte(crypto.SignSalt), rawBody...)
	sum := crypto.SHA256Hex(payload)
	runes := []rune(sum)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return "SIG:" + string(runes)
}

func CustomSign(in *Input) (*Output, *laberr.Error) {
	expected := ExpectedCustomSign(in.Body)
	got := in.Headers.Get("X-Custom-Sign")
	if got != expected {
		err := laberr.BadRequest("sign_mismatch", "X-Custom-Sign 缺失或与原始请求体签名不匹配")
		laberr.WithExtra(err, "expected_sign", expected)
		out, _ := failOut(400, "sign_mismatch", err.Message, "")
		return out, err
	}
	sum := crypto.SHA256Hex(in.Body)
	return JSONOutput(200, map[string]any{
		"ok": true, "sign_matched": true, "body_sha256": sum,
	}, store.Validation{OK: true, Algorithm: "sha256-reverse-hex", BodySHA256: sha256Sum(in.Body), Extra: map[string]any{"sign": expected}}), nil
}

func xorBytes(data []byte) []byte {
	key := []byte(crypto.XORKey)
	out := make([]byte, len(data))
	for i, b := range data {
		out[i] = b ^ key[i%len(key)]
	}
	return out
}

func CustomObfuscate(in *Input) (*Output, *laberr.Error) {
	raw, err := hex.DecodeString(strings.TrimSpace(string(in.Body)))
	if err != nil {
		return failOut(400, "decode_failed", "请求体须为小写 hex 文本: "+err.Error(), "")
	}
	plain := xorBytes(raw)
	var req struct {
		Item string `json:"item"`
		Qty  *int64 `json:"qty"`
	}
	if json.Unmarshal(plain, &req) != nil || req.Item == "" || req.Qty == nil {
		return failOut(400, "invalid_payload", "XOR 解出结果须为含 item 与整数 qty 的 JSON", string(plain))
	}
	respPlain, _ := json.Marshal(map[string]any{
		"ok": true, "item": req.Item, "qty": *req.Qty, "server": "ok",
	})
	respWire := xorBytes(respPlain)
	val := okText(string(plain), "xor-hex")
	val.BodySHA256 = sha256Sum(respPlain)
	val.Extra = map[string]any{"item": req.Item, "qty": *req.Qty}
	return &Output{
		Status:  200,
		Headers: map[string]string{"Content-Type": "text/plain; charset=utf-8", "X-Lab-Transform": "xor-hex"},
		Body:    []byte(hex.EncodeToString(respWire)),
		Validation: val,
	}, nil
}

func CustomSetvar(in *Input) (*Output, *laberr.Error) {
	token := "TKN-" + base64.StdEncoding.EncodeToString([]byte(crypto.Key128ASCII)) + "-END"
	cipher := canonicalCipherText("setvar-ok-8")
	return &Output{
		Status:  200,
		Headers: map[string]string{"Content-Type": "text/plain; charset=utf-8", "X-Custom-Token": token},
		Body:    []byte(cipher),
		Validation: store.Validation{
			OK: true, DecryptedText: "setvar-ok-8", Algorithm: "goScript(setVars)->aes-128-cbc", BodySHA256: sha256Sum([]byte("setvar-ok-8")),
		},
	}, nil
}
