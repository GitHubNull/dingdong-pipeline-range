package scenarios

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	"dingdong-pipeline-range/backend/codecs"
	"dingdong-pipeline-range/backend/crypto"
	"dingdong-pipeline-range/backend/laberr"
)

func Codec(in *Input) (*Output, *laberr.Error) {
	codec := strings.TrimPrefix(in.Path, "/api/lab/codec/")
	pad := in.Query.Get("pad") == "1"
	if !codecs.IsValid(codec) {
		return failOut(404, "unknown_codec", fmt.Sprintf("未知编解码器 %q", codec), "")
	}
	plain, err := codecs.Decode(codec, in.Body)
	if err != nil {
		return failOut(400, "decode_failed", fmt.Sprintf("%s 解码失败: %v", codec, err), "")
	}
	prefix := "dd-codec:" + codec + ":"
	if !strings.HasPrefix(string(plain), prefix) {
		return failOut(400, "invalid_payload", fmt.Sprintf("解码后明文须以 %q 开头", prefix), string(plain))
	}
	msg := strings.TrimPrefix(string(plain), prefix)
	respPlain, _ := json.Marshal(map[string]any{
		"ok": true, "codec": codec, "message": msg, "received_bytes": len(plain),
	})
	wire, err := codecs.Encode(codec, respPlain, pad)
	if err != nil {
		return failOut(500, "internal_error", err.Error(), string(plain))
	}
	val := okText(string(plain), codec)
	val.BodySHA256 = sha256Sum(respPlain)
	val.Extra = map[string]any{"codec": codec, "message": msg, "received_bytes": len(plain)}
	return &Output{
		Status:  200,
		Headers: map[string]string{"Content-Type": codecs.ContentType(codec), "X-Lab-Codec": codec},
		Body:    wire,
		Validation: val,
	}, nil
}

func Layered(in *Input) (*Output, *laberr.Error) {
	l1, err := base64.RawURLEncoding.DecodeString(strings.TrimSpace(string(in.Body)))
	if err != nil {
		return failOut(400, "decode_failed", "第 1 层 base64url 解码失败: "+err.Error(), "")
	}
	l2, err := crypto.SymmetricDecrypt("aes-128-cbc", l1)
	if err != nil {
		return failOut(400, "decrypt_failed", "第 2 层 AES-128-CBC 解密失败: "+err.Error(), "")
	}
	plain, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(l2)))
	if err != nil {
		return failOut(400, "decode_failed", "第 3 层 base64 解码失败: "+err.Error(), "")
	}
	var m map[string]any
	if json.Unmarshal(plain, &m) != nil {
		return failOut(400, "invalid_payload", "最内层明文不是合法 JSON 对象", string(plain))
	}
	respPlain, _ := json.Marshal(map[string]any{"ok": true, "echo": m, "layer": "double"})
	inner := base64.StdEncoding.EncodeToString(respPlain)
	enc, err := crypto.SymmetricEncrypt("aes-128-cbc", []byte(inner))
	if err != nil {
		return failOut(500, "internal_error", err.Error(), string(plain))
	}
	val := okText(string(plain), "base64url->aes-128-cbc->base64")
	val.BodySHA256 = sha256Sum(respPlain)
	val.Extra = map[string]any{"echo": m, "layers": 3}
	return &Output{
		Status:  200,
		Headers: map[string]string{"Content-Type": "text/plain; charset=utf-8", "X-Lab-Layer": "double"},
		Body:    []byte(base64.RawURLEncoding.EncodeToString(enc)),
		Validation: val,
	}, nil
}

func EncodeLayered(plain []byte) []byte {
	inner := base64.StdEncoding.EncodeToString(plain)
	enc, _ := crypto.SymmetricEncrypt("aes-128-cbc", []byte(inner))
	return []byte(base64.RawURLEncoding.EncodeToString(enc))
}
