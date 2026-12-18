package scenarios

import (
	"encoding/json"
	"fmt"
	"strings"

	"dingdong-pipeline-range/backend/crypto"
	"dingdong-pipeline-range/backend/laberr"
)

type envelopeReq struct {
	Nonce   string `json:"nonce"`
	Voucher string `json:"voucher"`
}

func Envelope(in *Input) (*Output, *laberr.Error) {
	scheme := strings.TrimPrefix(in.Path, "/api/lab/envelope/")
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
	var plain []byte
	var err error
	if scheme == "sm2" {
		priv, perr := crypto.ParseSM2PrivateKey(crypto.SM2PrivHex)
		if perr != nil {
			return failOut(500, "internal_error", perr.Error(), "")
		}
		plain, err = crypto.SM2Decrypt(priv, wire, order)
	} else {
		priv, perr := crypto.ParseRSAPrivateKey(crypto.RSAPrivDERB64)
		if perr != nil {
			return failOut(500, "internal_error", perr.Error(), "")
		}
		plain, err = crypto.RSADecrypt(scheme, priv, wire)
	}
	if err != nil {
		return failOut(400, "decrypt_failed", fmt.Sprintf("%s 私钥解密失败: %v", scheme, err), "")
	}
	text := string(plain)
	var req envelopeReq
	if json.Unmarshal(plain, &req) != nil || len(req.Nonce) < 8 || req.Voucher == "" {
		return failOut(400, "invalid_payload", "明文须为 JSON 且含 nonce（≥8 字符）与 voucher", text)
	}
	respPlain, _ := json.Marshal(map[string]any{
		"ok": true, "nonce": req.Nonce, "voucher": req.Voucher, "server": "ok",
	})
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
		return failOut(500, "internal_error", err.Error(), text)
	}
	val := okText(text, scheme)
	val.BodySHA256 = sha256Sum(respPlain)
	val.Extra = map[string]any{"nonce": req.Nonce, "voucher": req.Voucher, "order": order}
	return &Output{
		Status:  200,
		Headers: map[string]string{"Content-Type": "text/plain; charset=utf-8", "X-Lab-Scheme": scheme, "X-Lab-Encoding": enc},
		Body:    encodePayload(enc, respWire),
		Validation: val,
	}, nil
}
