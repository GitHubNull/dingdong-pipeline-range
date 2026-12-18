package scenarios

import (
	"encoding/json"
	"fmt"
	"strconv"

	"dingdong-pipeline-range/backend/crypto"
	"dingdong-pipeline-range/backend/laberr"
	"dingdong-pipeline-range/backend/store"
)

const DigestDisplayBody = "digest-me-ok"

func DigestDisplay(in *Input) (*Output, *laberr.Error) {
	body := []byte(DigestDisplayBody)
	headers := map[string]string{"Content-Type": "text/plain; charset=utf-8"}
	for _, alg := range crypto.HashAlgorithms {
		hexVal, _ := crypto.DigestEncoded(alg, "hex", body)
		b64Val, _ := crypto.DigestEncoded(alg, "base64", body)
		headerBase := "X-Expected-" + canonicalHashName(alg)
		headers[headerBase+"-Hex"] = hexVal
		headers[headerBase+"-B64"] = b64Val
	}
	return &Output{
		Status:  200,
		Headers: headers,
		Body:    body,
		Validation: store.Validation{
			OK: true, DecryptedText: DigestDisplayBody, BodySHA256: sha256Sum(body),
			Extra: map[string]any{"expected_digests": headers},
		},
	}, nil
}

func canonicalHashName(alg string) string {
	switch alg {
	case "md5":
		return "Md5"
	case "sha1":
		return "Sha1"
	case "sha256":
		return "Sha256"
	case "sm3":
		return "Sm3"
	default:
		return alg
	}
}

func Binary(in *Input) (*Output, *laberr.Error) {
	n := 512
	if raw := in.Query.Get("bytes"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 || v > 1048576 {
			return failOut(400, "invalid_bytes", "bytes 须为 1–1048576 的整数", "")
		}
		n = v
	}
	body := make([]byte, n)
	for i := range body {
		body[i] = byte(i % 256)
	}
	sum := sha256Sum(body)
	return &Output{
		Status:  200,
		Headers: map[string]string{
			"Content-Type": "application/octet-stream", "X-Lab-Body-Sha256": sum, "X-Lab-Body-Bytes": strconv.Itoa(n),
		},
		Body: body,
		Validation: store.Validation{
			OK: true, BodySHA256: sum, Algorithm: "deterministic-bytes",
			Extra: map[string]any{"bytes": n},
		},
	}, nil
}

func Derived(in *Input) (*Output, *laberr.Error) {
	key, err := crypto.Digest("sha256", []byte(crypto.DerivedSeed))
	if err != nil {
		return failOut(500, "internal_error", err.Error(), "")
	}
	respPlain, _ := json.Marshal(map[string]any{"derived": true, "message": "哈希派生密钥"})
	wire, err := crypto.SymmetricEncryptWith("aes-256-cbc", respPlain, key, crypto.IV16, nil)
	if err != nil {
		return failOut(500, "internal_error", err.Error(), "")
	}
	plainText := string(respPlain)
	return &Output{
		Status:  200,
		Headers: map[string]string{"Content-Type": "text/plain; charset=utf-8", "X-Key-Seed": crypto.DerivedSeed},
		Body:    encodePayload("base64", wire),
		Validation: store.Validation{
			OK: true, DecryptedText: plainText, Algorithm: "sha256->aes-256-cbc", BodySHA256: sha256Sum(respPlain),
			Extra: map[string]any{"derived_key_hex": fmt.Sprintf("%x", key)},
		},
	}, nil
}
