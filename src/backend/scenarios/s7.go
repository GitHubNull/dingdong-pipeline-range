package scenarios

import (
	"net/url"

	"dingdong-pipeline-range/backend/crypto"
	"dingdong-pipeline-range/backend/laberr"
	"dingdong-pipeline-range/backend/store"
)

func canonicalCipherText(plain string) string {
	wire, err := crypto.SymmetricEncrypt("aes-128-cbc", []byte(plain))
	if err != nil {
		panic(err)
	}
	return string(encodePayload("base64", wire))
}

func VarsJSON(in *Input) (*Output, *laberr.Error) {
	cipher := canonicalCipherText("json-source-ok")
	return JSONOutput(200, map[string]any{
		"ok": true, "key": crypto.Key128ASCII, "cipher": cipher,
	}, store.Validation{OK: true, DecryptedText: "json-source-ok", Algorithm: "extract(json)->aes-128-cbc"}), nil
}

func VarsForm(in *Input) (*Output, *laberr.Error) {
	cipher := canonicalCipherText("form-source-ok")
	body := "ok=true&key=" + url.QueryEscape(crypto.Key128ASCII) + "&cipher=" + url.QueryEscape(cipher)
	return &Output{
		Status:  200,
		Headers: map[string]string{"Content-Type": "application/x-www-form-urlencoded; charset=utf-8"},
		Body:    []byte(body),
		Validation: store.Validation{
			OK: true, DecryptedText: "form-source-ok", Algorithm: "extract(form)->aes-128-cbc", BodySHA256: sha256Sum([]byte("form-source-ok")),
		},
	}, nil
}

func VarsQuery(in *Input) (*Output, *laberr.Error) {
	token := in.Query.Get("token")
	if token != crypto.Key128ASCII {
		return failOut(400, "invalid_token", "查询参数 token 须等于公开的 AES-128 ASCII 密钥", "")
	}
	cipher := canonicalCipherText("query-source-ok")
	return &Output{
		Status:  200,
		Headers: map[string]string{"Content-Type": "text/plain; charset=utf-8"},
		Body:    []byte(cipher),
		Validation: store.Validation{
			OK: true, DecryptedText: "query-source-ok", Algorithm: "extract(query)->aes-128-cbc", BodySHA256: sha256Sum([]byte("query-source-ok")),
		},
	}, nil
}

func VarsBody(in *Input) (*Output, *laberr.Error) {
	cipher := canonicalCipherText("body-source-ok")
	return JSONOutput(200, map[string]any{
		"ok": true, "token": crypto.Key128ASCII, "cipher": cipher,
	}, store.Validation{OK: true, DecryptedText: "body-source-ok", Algorithm: "extract(body-regex)->aes-128-cbc"}), nil
}

func VarsFragmented(in *Input) (*Output, *laberr.Error) {
	cipher := canonicalCipherText("fragmented-key-ok")
	return &Output{
		Status: 200,
		Headers: map[string]string{
			"Content-Type": "text/plain; charset=utf-8",
			"X-Key-Part":   "01234567",
			"X-Key-Tag":    "Bearer k=89abcdef; ver=1",
		},
		Body: []byte(cipher),
		Validation: store.Validation{
			OK: true, DecryptedText: "fragmented-key-ok", Algorithm: "template(header+regex)->aes-128-cbc", BodySHA256: sha256Sum([]byte("fragmented-key-ok")),
		},
	}, nil
}
