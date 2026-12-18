package scenarios

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"dingdong-pipeline-range/backend/crypto"
	"dingdong-pipeline-range/backend/laberr"
	"dingdong-pipeline-range/backend/store"
)

func sha256Sum(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

type settlementReq struct {
	Order  string `json:"order"`
	Amount int64  `json:"amount"`
	Note   string `json:"note"`
}

func Settlement(in *Input) (*Output, *laberr.Error) {
	wire, lerr := decodePayload("base64", in.Body)
	if lerr != nil {
		return failOut(400, lerr.Code, lerr.Message, "")
	}
	plain, err := crypto.SymmetricDecrypt("aes-128-cbc", wire)
	if err != nil {
		return failOut(400, "decrypt_failed", "AES-128-CBC 解密失败（请确认使用规范 key/iv 与 base64 密文）: "+err.Error(), "")
	}
	text := string(plain)
	var req settlementReq
	if !utf8.Valid(plain) || json.Unmarshal(plain, &req) != nil {
		return failOut(400, "invalid_payload", "解密结果不是合法 JSON 对象", text)
	}
	var rawMap map[string]json.RawMessage
	_ = json.Unmarshal(plain, &rawMap)
	var notePtr *string
	if rawNote, ok := rawMap["note"]; ok {
		var n string
		if json.Unmarshal(rawNote, &n) == nil {
			notePtr = &n
		}
	}
	if strings.TrimSpace(req.Order) == "" || req.Amount <= 0 || notePtr == nil {
		return failOut(400, "invalid_payload", "字段校验失败：order 须非空、amount 须为正整数、note 须为字符串", text)
	}
	respPlain, _ := json.Marshal(map[string]any{
		"ok": true, "order": req.Order, "settled_amount": req.Amount,
		"note": *notePtr, "server_time": nowRFC3339(),
	})
	wireResp, err := crypto.SymmetricEncrypt("aes-128-cbc", respPlain)
	if err != nil {
		return failOut(500, "internal_error", err.Error(), text)
	}
	out := &Output{
		Status:  200,
		Headers: map[string]string{"Content-Type": "text/plain; charset=utf-8", "X-Enc-Key": crypto.Key128Hex, "X-Enc-Iv": crypto.IV16Hex},
		Body:    encodePayload("base64", wireResp),
		Validation: okText(text, "aes-128-cbc"),
	}
	out.Validation.Extra = map[string]any{"order": req.Order, "amount": req.Amount, "note": *notePtr}
	return out, nil
}

func Cipher(in *Input) (*Output, *laberr.Error) {
	alg := strings.TrimPrefix(in.Path, "/api/lab/cipher/")
	enc := in.Query.Get("enc")
	if enc == "" {
		enc = "base64"
	}
	if !crypto.IsSymmetricAlgorithm(alg) {
		return failOut(404, "unknown_algorithm", fmt.Sprintf("未知对称算法 %q", alg), "")
	}
	if enc != "base64" && enc != "hex" {
		return failOut(400, "invalid_encoding", "enc 仅支持 base64 或 hex", "")
	}
	wire, lerr := decodePayload(enc, in.Body)
	if lerr != nil {
		return failOut(400, "decrypt_failed", lerr.Message, "")
	}
	plain, err := crypto.SymmetricDecrypt(alg, wire)
	if err != nil {
		return failOut(400, "decrypt_failed", fmt.Sprintf("%s 解密失败: %v", alg, err), "")
	}
	if !utf8.Valid(plain) {
		return failOut(400, "decrypt_failed", "解密结果不是合法 UTF-8 文本", "")
	}
	respPlain, _ := json.Marshal(map[string]any{
		"ok": true, "echo": string(plain), "algorithm": alg, "server": "ok",
	})
	respWire, err := crypto.SymmetricEncrypt(alg, respPlain)
	if err != nil {
		return failOut(500, "internal_error", err.Error(), string(plain))
	}
	return &Output{
		Status:  200,
		Headers: map[string]string{"Content-Type": "text/plain; charset=utf-8", "X-Lab-Algorithm": alg, "X-Lab-Encoding": enc},
		Body:    encodePayload(enc, respWire),
		Validation: func() store.Validation {
			v := okText(string(plain), alg)
			v.BodySHA256 = sha256Sum(respPlain)
			return v
		}(),
	}, nil
}
