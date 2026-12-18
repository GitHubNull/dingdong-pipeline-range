package scenarios

import (
	"encoding/json"
	"net/url"

	"dingdong-pipeline-range/backend/crypto"
	"dingdong-pipeline-range/backend/laberr"
)

func decryptCanonicalGrant(b64Text string) (string, *laberr.Error) {
	wire, lerr := decodePayload("base64", []byte(b64Text))
	if lerr != nil {
		return "", lerr
	}
	plain, err := crypto.SymmetricDecrypt("aes-128-cbc", wire)
	if err != nil {
		return "", laberr.BadRequest("decrypt_failed", "AES-128-CBC 解密失败: "+err.Error())
	}
	return string(plain), nil
}

func LocateJSON(in *Input) (*Output, *laberr.Error) {
	var doc map[string]any
	if json.Unmarshal(in.Body, &doc) != nil {
		return failOut(400, "invalid_payload", "请求体不是合法 JSON 对象", "")
	}
	auth, ok := doc["auth"].(map[string]any)
	if !ok {
		return failOut(400, "missing_field", "缺少 auth 对象", "")
	}
	grant, ok := auth["grant"].(string)
	if !ok || grant == "" {
		return failOut(400, "missing_field", "缺少字符串字段 auth.grant", "")
	}
	plain, lerr := decryptCanonicalGrant(grant)
	if lerr != nil {
		return failOut(400, lerr.Code, lerr.Message, "")
	}
	out := JSONOutput(200, map[string]any{"ok": true, "grant": plain, "field": "auth.grant"}, okText(plain, "jsonPointer:auth.grant"))
	return out, nil
}

func LocateForm(in *Input) (*Output, *laberr.Error) {
	vals, err := url.ParseQuery(string(in.Body))
	if err != nil {
		return failOut(400, "invalid_payload", "非法 form-urlencoded 请求体", "")
	}
	grant := vals.Get("grant")
	if grant == "" {
		return failOut(400, "missing_field", "缺少表单字段 grant", "")
	}
	plain, lerr := decryptCanonicalGrant(grant)
	if lerr != nil {
		return failOut(400, lerr.Code, lerr.Message, "")
	}
	return JSONOutput(200, map[string]any{"ok": true, "grant": plain, "field": "grant"}, okText(plain, "formField:grant")), nil
}

func LocateHeader(in *Input) (*Output, *laberr.Error) {
	enc := in.Query.Get("enc")
	if enc == "" {
		enc = "plain"
	}
	raw := in.Headers.Get("X-Grant")
	if raw == "" {
		return failOut(400, "missing_field", "缺少请求头 X-Grant", "")
	}
	val := raw
	if enc == "cipher" {
		plain, lerr := decryptCanonicalGrant(raw)
		if lerr != nil {
			return failOut(400, lerr.Code, lerr.Message, "")
		}
		val = plain
	} else if enc != "plain" {
		return failOut(400, "invalid_encoding", "enc 仅支持 plain 或 cipher", "")
	}
	out := JSONOutput(200, map[string]any{"ok": true, "header_grant": val, "enc": enc}, okText(val, "header:X-Grant"))
	out.Headers["X-Lab-Observed-Grant"] = val
	return out, nil
}

func LocateQuery(in *Input) (*Output, *laberr.Error) {
	enc := in.Query.Get("enc")
	if enc == "" {
		enc = "plain"
	}
	raw := in.Query.Get("token")
	if raw == "" {
		return failOut(400, "missing_field", "缺少查询参数 token", "")
	}
	val := raw
	if enc == "cipher" {
		plain, lerr := decryptCanonicalGrant(raw)
		if lerr != nil {
			return failOut(400, lerr.Code, lerr.Message, "")
		}
		val = plain
	} else if enc != "plain" {
		return failOut(400, "invalid_encoding", "enc 仅支持 plain 或 cipher", "")
	}
	resp := map[string]any{"ok": true, "query_token": val, "enc": enc}
	if page := in.Query.Get("page"); page != "" {
		resp["page"] = page
	}
	return JSONOutput(200, resp, okText(val, "urlQuery:token")), nil
}
