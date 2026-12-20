package scenarios

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"dingdong-pipeline-range/backend/crypto"
	"dingdong-pipeline-range/backend/laberr"
)

const (
	s14SymAlg     = "aes-128-cbc"
	s14KeyScheme  = "rsa-oaep-sha256"
	s14HybridFmt  = "hybrid-envelope-v1"
	s14KeyHeader  = "X-Wrapped-Key"
	s14MixedPath  = "/api/lab/mixed/sym-asym"
	s14HybridPath = "/api/lab/hybrid/envelope"
)

// HybridEnvelope 实现原生混合信封：请求头携带 RSA-OAEP-SHA256 封装的 AES-128 密钥，
// 请求体为 AES-128-CBC Base64 密文；响应返回 JSON 信封（headers.x-wrapped-key + body_text），
// 与叮咚「混合信封·展示」示例（9B）的字段路径直接对齐。
func HybridEnvelope(in *Input) (*Output, *laberr.Error) {
	wrappedB64 := strings.TrimSpace(in.Headers.Get(s14KeyHeader))
	if wrappedB64 == "" {
		return failOut(400, "missing_wrapped_key",
			"缺少 X-Wrapped-Key 请求头（应为 Base64 的 RSA-OAEP-SHA256 封装 AES-128 密钥）", "")
	}
	wrapped, err := base64.StdEncoding.DecodeString(wrappedB64)
	if err != nil {
		return failOut(400, "invalid_wrapped_key", "X-Wrapped-Key 头不是合法 Base64: "+err.Error(), "")
	}
	priv, err := crypto.ParseRSAPrivateKey(crypto.RSAPrivDERB64)
	if err != nil {
		return failOut(500, "internal_error", "加载内置 RSA 私钥失败: "+err.Error(), "")
	}
	key, err := crypto.RSADecrypt(s14KeyScheme, priv, wrapped)
	if err != nil {
		return failOut(400, "unwrap_failed", "RSA-OAEP-SHA256 解封 AES 密钥失败: "+err.Error(), "")
	}
	if len(key) != len(crypto.Key128) {
		return failOut(400, "invalid_key",
			fmt.Sprintf("解封出的 AES 密钥须为 %d 字节（AES-128），实际 %d 字节", len(crypto.Key128), len(key)), "")
	}
	wire, lerr := decodePayload("base64", in.Body)
	if lerr != nil {
		return failOut(400, "decrypt_failed", "请求体 Base64 解码失败: "+lerr.Message, "")
	}
	plain, err := crypto.SymmetricDecryptWith(s14SymAlg, wire, key, crypto.IV16, nil)
	if err != nil {
		return failOut(400, "decrypt_failed", "AES-128-CBC 解密失败（密钥来自 X-Wrapped-Key）: "+err.Error(), "")
	}
	text := string(plain)
	if !utf8.Valid(plain) {
		return failOut(400, "invalid_payload", "解密结果不是合法 UTF-8 文本", text)
	}
	var payload map[string]json.RawMessage
	if json.Unmarshal(plain, &payload) != nil || len(payload) == 0 {
		return failOut(400, "invalid_payload", "解密结果须为非空 JSON 对象", text)
	}
	respPlain, err := json.Marshal(map[string]any{
		"ok": true, "echo": json.RawMessage(bytes.TrimSpace(plain)),
		"algorithm": s14SymAlg, "scheme": s14KeyScheme, "server": "ok",
	})
	if err != nil {
		return failOut(500, "internal_error", "编码响应明文失败: "+err.Error(), text)
	}
	respWire, err := crypto.SymmetricEncryptWith(s14SymAlg, respPlain, key, crypto.IV16, nil)
	if err != nil {
		return failOut(500, "internal_error", "AES-128-CBC 加密响应失败: "+err.Error(), text)
	}
	pub, err := crypto.ParseRSAPublicKey(crypto.RSAPubDERB64)
	if err != nil {
		return failOut(500, "internal_error", "加载内置 RSA 公钥失败: "+err.Error(), text)
	}
	wrappedResp, err := crypto.RSAEncrypt(s14KeyScheme, pub, key)
	if err != nil {
		return failOut(500, "internal_error", "RSA-OAEP-SHA256 封装响应密钥失败: "+err.Error(), text)
	}
	envelope, err := json.Marshal(map[string]any{
		"ok":        true,
		"format":    s14HybridFmt,
		"algorithm": s14SymAlg,
		"scheme":    s14KeyScheme,
		"headers":   map[string]string{"x-wrapped-key": base64.StdEncoding.EncodeToString(wrappedResp)},
		"body_text": base64.StdEncoding.EncodeToString(respWire),
		"server":    "ok",
	})
	if err != nil {
		return failOut(500, "internal_error", "编码响应信封失败: "+err.Error(), text)
	}
	val := okText(text, s14SymAlg+"+"+s14KeyScheme)
	val.BodySHA256 = sha256Sum(respPlain)
	val.Extra = map[string]any{
		"format": s14HybridFmt, "symmetric_algorithm": s14SymAlg, "key_scheme": s14KeyScheme,
		"key_bytes": len(key), "response_plain_sha256": sha256Sum(respPlain),
	}
	return &Output{
		Status: 200,
		Headers: map[string]string{
			"Content-Type":        "application/json; charset=utf-8",
			"X-Lab-Algorithm":     s14SymAlg,
			"X-Lab-Scheme":        s14KeyScheme,
			"X-Lab-Encoding":      "base64",
			"X-Lab-Envelope-Form": s14HybridFmt,
		},
		Body:       envelope,
		Validation: val,
	}, nil
}

// MixedSymAsym 实现同端点双向不同流派：请求体为固定密钥 AES-128-CBC 密文 JSON，
// 响应按 scheme 用 RSA/SM2 公钥加密（默认 rsa-pkcs1 + base64，与示例 5 直接配对）。
func MixedSymAsym(in *Input) (*Output, *laberr.Error) {
	scheme := in.Query.Get("scheme")
	if scheme == "" {
		scheme = "rsa-pkcs1"
	}
	enc := in.Query.Get("enc")
	if enc == "" {
		enc = "base64"
	}
	order := in.Query.Get("order")
	if order == "" {
		order = "c1c3c2"
	}
	if !crypto.IsEnvelopeScheme(scheme) {
		return failOut(404, "unknown_scheme", fmt.Sprintf("未知信封方案 %q", scheme), "")
	}
	if enc != "base64" && enc != "hex" {
		return failOut(400, "invalid_encoding", "enc 仅支持 base64 或 hex", "")
	}
	if scheme != "sm2" && in.Query.Get("order") != "" && order != "c1c3c2" && order != "c1c2c3" {
		return failOut(400, "invalid_order", "order 仅支持 c1c3c2 或 c1c2c3", "")
	}
	if scheme == "sm2" && order != "c1c3c2" && order != "c1c2c3" {
		return failOut(400, "invalid_order", "order 仅支持 c1c3c2 或 c1c2c3", "")
	}
	wire, lerr := decodePayload(enc, in.Body)
	if lerr != nil {
		return failOut(400, "decrypt_failed", lerr.Message, "")
	}
	plain, err := crypto.SymmetricDecrypt(s14SymAlg, wire)
	if err != nil {
		return failOut(400, "decrypt_failed", "AES-128-CBC 固定密钥解密请求失败: "+err.Error(), "")
	}
	text := string(plain)
	if !utf8.Valid(plain) {
		return failOut(400, "invalid_payload", "解密结果不是合法 UTF-8 文本", text)
	}
	var req envelopeReq
	if json.Unmarshal(plain, &req) != nil || len(req.Nonce) < 8 || req.Voucher == "" {
		return failOut(400, "invalid_payload", "明文须为 JSON 且含 nonce（≥8 字符）与 voucher", text)
	}
	respPlain, err := json.Marshal(map[string]any{
		"ok": true, "nonce": req.Nonce, "voucher": req.Voucher,
		"request_algorithm": s14SymAlg, "response_scheme": scheme, "server": "ok",
	})
	if err != nil {
		return failOut(500, "internal_error", "编码响应明文失败: "+err.Error(), text)
	}
	var respWire []byte
	if scheme == "sm2" {
		pub, perr := crypto.ParseSM2PublicKey(crypto.SM2PubHex)
		if perr != nil {
			return failOut(500, "internal_error", perr.Error(), text)
		}
		respWire, err = crypto.SM2Encrypt(pub, respPlain, order)
	} else {
		pub, perr := crypto.ParseRSAPublicKey(crypto.RSAPubDERB64)
		if perr != nil {
			return failOut(500, "internal_error", perr.Error(), text)
		}
		respWire, err = crypto.RSAEncrypt(scheme, pub, respPlain)
	}
	if err != nil {
		if strings.Contains(err.Error(), "plaintext_too_long") {
			return failOut(400, "plaintext_too_long",
				fmt.Sprintf("%s 响应明文超过上限（nonce/voucher 过长）: %v", scheme, err), text)
		}
		return failOut(500, "internal_error", err.Error(), text)
	}
	val := okText(text, s14SymAlg+"->"+scheme)
	val.BodySHA256 = sha256Sum(respPlain)
	val.Extra = map[string]any{
		"nonce": req.Nonce, "voucher": req.Voucher, "order": order,
		"request_algorithm": s14SymAlg, "response_scheme": scheme, "encoding": enc,
	}
	return &Output{
		Status: 200,
		Headers: map[string]string{
			"Content-Type":            "text/plain; charset=utf-8",
			"X-Lab-Request-Algorithm": s14SymAlg,
			"X-Lab-Response-Scheme":   scheme,
			"X-Lab-Encoding":          enc,
		},
		Body:       encodePayload(enc, respWire),
		Validation: val,
	}, nil
}
