package scenarios

import (
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/url"

	"dingdong-pipeline-range/backend/codecs"
	"dingdong-pipeline-range/backend/crypto"
	"dingdong-pipeline-range/backend/laberr"
)

type SampleOptions struct {
	Algorithm string
	Encoding  string
	Order     string
	Variant   string
	Codec     string
	Message   string
}

func pickEnc(enc string) string {
	if enc == "hex" {
		return "hex"
	}
	return "base64"
}

func BuildSample(scenarioID string, opts SampleOptions) (*Sample, *laberr.Error) {
	enc := pickEnc(opts.Encoding)
	switch scenarioID {
	case "s1":
		plain := `{"order":"DD-1001","amount":128,"note":"测试结算"}`
		if opts.Variant == "plain" {
			return &Sample{
				Scenario: "s1", Variant: map[string]any{"mode": "plain-control"},
				Request:   SampleRequest{Method: "POST", Path: "/api/lab/secret/settlement", Headers: map[string]string{"Content-Type": "text/plain"}, Body: plain, BodyEncoding: "text"},
				Expected:  map[string]any{"status": 400, "validation_ok": false, "error_code": "decrypt_failed"},
				Plaintext: plain, Notes: "明文对照：未走流水线加密时直接发明文，预期服务端返回 400。",
			}, nil
		}
		wire, _ := crypto.SymmetricEncrypt("aes-128-cbc", []byte(plain))
		body := string(encodePayload(enc, wire))
		return &Sample{
			Scenario: "s1", Variant: map[string]any{"encoding": enc},
			Request:   SampleRequest{Method: "POST", Path: "/api/lab/secret/settlement", Headers: map[string]string{"Content-Type": "text/plain"}, Body: body, BodyEncoding: "text"},
			Expected:  map[string]any{"status": 200, "validation_ok": true, "decrypted_contains": "DD-1001", "wire_body_sha256": sha256Sum([]byte(body))},
			Plaintext: plain, Notes: "合法 AES-128-CBC 密文请求；经叮咚代理且未改包放行时 wire_body_sha256 应与检查台 body_sha256 一致。",
		}, nil
	case "s2":
		alg := opts.Algorithm
		if alg == "" {
			alg = "aes-128-cbc"
		}
		if !crypto.IsSymmetricAlgorithm(alg) {
			return nil, laberr.BadRequest("unknown_algorithm", fmt.Sprintf("未知对称算法 %q", alg))
		}
		msg := opts.Message
		if msg == "" {
			msg = "symmetric-matrix-ok"
		}
		wire, err := crypto.SymmetricEncrypt(alg, []byte(msg))
		if err != nil {
			return nil, laberr.BadRequest("encrypt_failed", err.Error())
		}
		body := string(encodePayload(enc, wire))
		return &Sample{
			Scenario: "s2", Variant: map[string]any{"algorithm": alg, "encoding": enc},
			Request:   SampleRequest{Method: "POST", Path: "/api/lab/cipher/" + alg, Query: map[string]string{"enc": enc}, Headers: map[string]string{"Content-Type": "text/plain"}, Body: body, BodyEncoding: "text"},
			Expected:  map[string]any{"status": 200, "validation_ok": true, "decrypted_text": msg, "algorithm": alg, "wire_body_sha256": sha256Sum([]byte(body))},
			Plaintext: msg, Notes: "使用 §6.2 规范 key/iv/nonce 加密；响应可用同算法同编码解出 echo。",
		}, nil
	case "s3":
		scheme := opts.Algorithm
		if scheme == "" {
			scheme = "rsa-pkcs1"
		}
		if !crypto.IsEnvelopeScheme(scheme) {
			return nil, laberr.BadRequest("unknown_scheme", fmt.Sprintf("未知信封方案 %q", scheme))
		}
		order := opts.Order
		if order == "" {
			order = "c1c3c2"
		}
		plain := `{"nonce":"nonce-20261218","voucher":"V-8801"}`
		var wire []byte
		var err error
		if scheme == "sm2" {
			pub, _ := crypto.ParseSM2PublicKey(crypto.SM2PubHex)
			wire, err = crypto.SM2Encrypt(pub, []byte(plain), order)
		} else {
			pub, _ := crypto.ParseRSAPublicKey(crypto.RSAPubDERB64)
			wire, err = crypto.RSAEncrypt(scheme, pub, []byte(plain))
		}
		if err != nil {
			return nil, laberr.BadRequest("encrypt_failed", err.Error())
		}
		q := map[string]string{"enc": enc}
		if scheme == "sm2" {
			q["order"] = order
		}
		return &Sample{
			Scenario: "s3", Variant: map[string]any{"scheme": scheme, "encoding": enc, "order": order},
			Request:   SampleRequest{Method: "POST", Path: "/api/lab/envelope/" + scheme, Query: q, Headers: map[string]string{"Content-Type": "text/plain"}, Body: string(encodePayload(enc, wire)), BodyEncoding: "text"},
			Expected:  map[string]any{"status": 200, "validation_ok": true, "decrypted_text": plain, "scheme": scheme},
			Plaintext: plain, Notes: "RSA/SM2 加密具有随机化，每次密文不同；服务端用固定私钥解出 nonce 与 voucher。",
		}, nil
	case "s4":
		v := opts.Variant
		if v == "" {
			v = "display"
		}
		switch v {
		case "display":
			return simpleGetSample("s4", "/api/lab/digest/display", DigestDisplayBody, "响应展示图对 body 自哈希（md5/sha1/sha256/sm3 × hex/base64），与 X-Expected-* 对照头相等。"), nil
		case "binary":
			return simpleGetSample("s4", "/api/lab/binary", "512 字节确定性序列 (i mod 256)", "二进制体原样直通；展示链 sha256 写回后与 X-Lab-Body-Sha256 相等。"), nil
		case "derived":
			return simpleGetSample("s4", "/api/lab/derived", `{"derived":true,"message":"哈希派生密钥"}`, "hash(X-Key-Seed, sha256, hex, saveAs=k) → decrypt(aes-256-cbc, key={{k}})。"), nil
		default:
			return nil, laberr.BadRequest("unknown_variant", "s4 variant 仅支持 display|binary|derived")
		}
	case "s5":
		if opts.Variant == "layered" {
			plain := `{"msg":"双层封装"}`
			body := string(EncodeLayered([]byte(plain)))
			return &Sample{
				Scenario: "s5", Variant: map[string]any{"mode": "layered"},
				Request:   SampleRequest{Method: "POST", Path: "/api/lab/layered", Headers: map[string]string{"Content-Type": "text/plain"}, Body: body, BodyEncoding: "text"},
				Expected:  map[string]any{"status": 200, "validation_ok": true, "decrypted_text": plain},
				Plaintext: plain, Notes: "wire = base64url_nopad(AES-128-CBC(base64(JSON)))，需按 postReceive→preDisplay 顺序还原。",
			}, nil
		}
		codec := opts.Codec
		if codec == "" {
			codec = "base64"
		}
		if !codecs.IsValid(codec) {
			return nil, laberr.BadRequest("unknown_codec", fmt.Sprintf("未知编解码器 %q", codec))
		}
		msg := opts.Message
		if msg == "" {
			msg = "hello-codec"
		}
		switch codec {
		case "unicode":
			msg = "叮咚😀🎉"
		case "url":
			msg = "a b&c=d 中文"
		case "html":
			msg = `<tag a="1">&"'`
		}
		plain := "dd-codec:" + codec + ":" + msg
		wire, _ := codecs.Encode(codec, []byte(plain), false)
		bodyStr, bodyEnc := string(wire), "text"
		if codecs.CompressionCodecs[codec] {
			bodyStr, bodyEnc = base64.StdEncoding.EncodeToString(wire), "base64"
		}
		return &Sample{
			Scenario: "s5", Variant: map[string]any{"codec": codec},
			Request:   SampleRequest{Method: "POST", Path: "/api/lab/codec/" + codec, Headers: map[string]string{"Content-Type": codecs.ContentType(codec)}, Body: bodyStr, BodyEncoding: bodyEnc},
			Expected:  map[string]any{"status": 200, "validation_ok": true, "decrypted_text": plain, "codec": codec},
			Plaintext: plain, Notes: "压缩类编解码请求体以 body_encoding=base64 承载二进制字节。",
		}, nil
	case "s6":
		return sampleS6(opts)
	case "s7":
		return sampleS7(opts)
	case "s8":
		return sampleS8(opts)
	case "s9":
		v := opts.Variant
		if v == "" || v == "plain" {
			plain := `{"hello":"pipeline","n":1}`
			return &Sample{
				Scenario: "s9", Variant: map[string]any{"mode": "plain"},
				Request:  SampleRequest{Method: "POST", Path: "/api/lab/plain/json", Headers: map[string]string{"Content-Type": "application/json"}, Body: plain, BodyEncoding: "text"},
				Expected: map[string]any{"status": 200, "validation_ok": true}, Plaintext: plain,
				Notes: "明文对照组：任意流水线配置（含定位失败）下均原样透传并返回 200。",
			}, nil
		}
		if v != "bad-cipher" && v != "wrong-key" && v != "no-key" && v != "wrong-iv" {
			return nil, laberr.BadRequest("unknown_variant", "s9 variant 仅支持 plain|bad-cipher|wrong-key|no-key|wrong-iv")
		}
		return simpleGetSample("s9", "/api/lab/fail/"+v, "", "套用 S1 展示解密图后节点失败，整图 fail-open，展示原始响应字节。"), nil
	case "s10":
		if opts.Variant == "redirect" {
			return simpleGetSample("s10", "/api/lab/redirect?to=/api/lab/whoami&hops=2", "", "自动跟随 3 次跳转后落到 whoami；检查台可见 4 条独立记录。"), nil
		}
		return simpleGetSample("s10", "/api/lab/whoami", "", "回显 method/path/query/host/全量小写头与 body 摘要，用于验证重放 preSend 改写。"), nil
	case "s11":
		if opts.Variant == "route" {
			plain := `{"kind":"a"}`
			return &Sample{
				Scenario: "s11", Variant: map[string]any{"mode": "route"},
				Request:  SampleRequest{Method: "POST", Path: "/api/lab/flow/route", Headers: map[string]string{"Content-Type": "application/json"}, Body: plain, BodyEncoding: "text"},
				Expected: map[string]any{"status": 200, "port": "0"}, Plaintext: plain,
				Notes: "switch 分支验证：响应 port 为服务端视角的命中分支；change 改写 kind 后应变化。",
			}, nil
		}
		plain := "dd-template:flow-ok"
		return &Sample{
			Scenario: "s11", Variant: map[string]any{"mode": "template"},
			Request:  SampleRequest{Method: "POST", Path: "/api/lab/flow/template", Headers: map[string]string{"Content-Type": "text/plain"}, Body: plain, BodyEncoding: "text"},
			Expected: map[string]any{"status": 200, "value": "flow-ok"}, Plaintext: plain,
			Notes: "textTemplate 渲染落正文验证；正文缺 dd-template: 前缀时返回 400。",
		}, nil
	case "s12":
		switch opts.Variant {
		case "", "split-join":
			plain := `["alpha","beta"]`
			return &Sample{
				Scenario: "s12", Variant: map[string]any{"mode": "split-join"},
				Request:  SampleRequest{Method: "POST", Path: "/api/lab/seq/split-join", Headers: map[string]string{"Content-Type": "application/json"}, Body: plain, BodyEncoding: "text"},
				Expected: map[string]any{"status": 200, "count": 2}, Plaintext: plain,
				Notes: "split(array) → join(array) 往返校验；响应含 count 与 items_sha256。",
			}, nil
		case "json":
			plain := `{"token":"tok-2026"}`
			return &Sample{
				Scenario: "s12", Variant: map[string]any{"mode": "json"},
				Request:  SampleRequest{Method: "POST", Path: "/api/lab/parse/json", Headers: map[string]string{"Content-Type": "application/json"}, Body: plain, BodyEncoding: "text"},
				Expected: map[string]any{"status": 200, "token": "tok-2026"}, Plaintext: plain,
				Notes: "json 节点 extract(selector=token) 取回 token；响应头 X-Expected-Token 回传，缺非空 token 返回 400。",
			}, nil
		case "xml":
			body := `<user><name>叮咚</name><tag>vip</tag><tag>beta</tag></user>`
			return &Sample{
				Scenario: "s12", Variant: map[string]any{"mode": "xml"},
				Request:  SampleRequest{Method: "POST", Path: "/api/lab/parse/xml", Headers: map[string]string{"Content-Type": "application/xml"}, Body: body, BodyEncoding: "text"},
				Expected: map[string]any{"status": 200, "name": "叮咚"}, Plaintext: body,
				Notes: "xml 节点 toJson/fromJson 往返：发送 <user><name>…</name><tag>…</tag></user>，服务端回显 user.name / user.tag；结构不符 400。",
			}, nil
		case "yaml":
			body := "token: tok-2026\n"
			return &Sample{
				Scenario: "s12", Variant: map[string]any{"mode": "yaml"},
				Request:  SampleRequest{Method: "POST", Path: "/api/lab/parse/yaml", Headers: map[string]string{"Content-Type": "application/yaml"}, Body: body, BodyEncoding: "text"},
				Expected: map[string]any{"status": 200, "token": "tok-2026"}, Plaintext: body,
				Notes: "yaml 节点 toJson/fromJson 往返：发送含非空 token: 键的 YAML，服务端回显 token；缺 token 返回 400。",
			}, nil
		case "csv":
			body := "name,age\n叮咚,3\n小明,5\n"
			return &Sample{
				Scenario: "s12", Variant: map[string]any{"mode": "csv"},
				Request:  SampleRequest{Method: "POST", Path: "/api/lab/parse/csv", Headers: map[string]string{"Content-Type": "text/csv"}, Body: body, BodyEncoding: "text"},
				Expected: map[string]any{"status": 200, "rows": 2}, Plaintext: body,
				Notes: "csv 节点 parse/stringify 往返：发送 name,age 表头 CSV，服务端回显 rows 与 names；表头或列数不符返回 400。",
			}, nil
		case "html":
			return &Sample{
				Scenario: "s12", Variant: map[string]any{"mode": "html"},
				Request:  SampleRequest{Method: "GET", Path: "/api/lab/parse/html", Headers: map[string]string{}, Body: "", BodyEncoding: "text"},
				Expected: map[string]any{"status": 200},
				Notes:     "确定性页面：li.item 三条（alpha/beta/gamma）与 a#link（https://example.test/next），供 html 节点选择器提取。",
			}, nil
		default:
			return nil, laberr.BadRequest("unknown_variant", "s12 variant 仅支持 split-join|json|xml|yaml|csv|html")
		}
	case "s13":
		plain := "dd-fn:payload-ok"
		return &Sample{
			Scenario: "s13", Variant: map[string]any{"mode": "fn"},
			Request:  SampleRequest{Method: "POST", Path: "/api/lab/fn/echo", Headers: map[string]string{"Content-Type": "text/plain"}, Body: plain, BodyEncoding: "text"},
			Expected: map[string]any{"status": 200, "payload": "payload-ok"}, Plaintext: plain,
			Notes: "function 节点加工标记验证；另试 /api/lab/net/callback?code=201（httpRequest 目标）。",
		}, nil
	case "s14":
		v := opts.Variant
		if v == "" {
			v = "hybrid"
		}
		switch v {
		case "hybrid":
			plain := `{"hello":"hybrid","n":1}`
			wire, err := crypto.SymmetricEncrypt(s14SymAlg, []byte(plain))
			if err != nil {
				return nil, laberr.BadRequest("encrypt_failed", err.Error())
			}
			pub, err := crypto.ParseRSAPublicKey(crypto.RSAPubDERB64)
			if err != nil {
				return nil, laberr.BadRequest("encrypt_failed", err.Error())
			}
			wrapped, err := crypto.RSAEncrypt(s14KeyScheme, pub, crypto.Key128)
			if err != nil {
				return nil, laberr.BadRequest("encrypt_failed", err.Error())
			}
			body := string(encodePayload("base64", wire))
			return &Sample{
				Scenario: "s14",
				Variant:  map[string]any{"mode": "hybrid", "algorithm": s14SymAlg, "scheme": s14KeyScheme, "key_header": s14KeyHeader},
				Request: SampleRequest{
					Method: "POST", Path: s14HybridPath,
					Headers: map[string]string{"Content-Type": "text/plain", s14KeyHeader: base64.StdEncoding.EncodeToString(wrapped)},
					Body:    body, BodyEncoding: "text",
				},
				Expected: map[string]any{
					"status": 200, "validation_ok": true, "decrypted_text": plain,
					"response_format": s14HybridFmt, "wire_body_sha256": sha256Sum([]byte(body)),
				},
				Plaintext: plain,
				Notes:     "请求头 X-Wrapped-Key 为 RSA-OAEP-SHA256 封装的 AES 密钥（每次密文随机），请求体为 AES-128-CBC Base64。响应 JSON 的 headers.x-wrapped-key 与 body_text 可被示例 9B 解密展示。",
			}, nil
		case "mixed":
			scheme := opts.Algorithm
			if scheme == "" {
				scheme = "rsa-pkcs1"
			}
			if !crypto.IsEnvelopeScheme(scheme) {
				return nil, laberr.BadRequest("unknown_scheme", fmt.Sprintf("未知信封方案 %q", scheme))
			}
			enc := pickEnc(opts.Encoding)
			order := opts.Order
			if order == "" {
				order = "c1c3c2"
			}
			if scheme == "sm2" && order != "c1c3c2" && order != "c1c2c3" {
				return nil, laberr.BadRequest("invalid_order", "order 仅支持 c1c3c2 或 c1c2c3")
			}
			plain := `{"nonce":"nonce-20261218","voucher":"V-8801"}`
			wire, err := crypto.SymmetricEncrypt(s14SymAlg, []byte(plain))
			if err != nil {
				return nil, laberr.BadRequest("encrypt_failed", err.Error())
			}
			body := string(encodePayload(enc, wire))
			q := map[string]string{"scheme": scheme, "enc": enc}
			if scheme == "sm2" {
				q["order"] = order
			}
			return &Sample{
				Scenario: "s14",
				Variant:  map[string]any{"mode": "mixed", "request_algorithm": s14SymAlg, "response_scheme": scheme, "encoding": enc, "order": order},
				Request: SampleRequest{
					Method: "POST", Path: s14MixedPath, Query: q,
					Headers: map[string]string{"Content-Type": "text/plain"}, Body: body, BodyEncoding: "text",
				},
				Expected: map[string]any{
					"status": 200, "validation_ok": true, "decrypted_text": plain,
					"request_algorithm": s14SymAlg, "response_scheme": scheme, "wire_body_sha256": sha256Sum([]byte(body)),
				},
				Plaintext: plain,
				Notes:     "同端点双向不同流派：请求体为固定密钥 AES-128-CBC（" + enc + "）；响应为 " + scheme + " 公钥加密的 JSON，可用对应私钥解出 nonce/voucher 与双方算法标识。默认 scheme=rsa-pkcs1 与示例 5 配对。",
			}, nil
		default:
			return nil, laberr.BadRequest("unknown_variant", "s14 variant 仅支持 hybrid|mixed")
		}
	default:
		return nil, laberr.BadRequest("unknown_scenario", fmt.Sprintf("未知场景 %q，应为 s1–s14", scenarioID))
	}
}

func simpleGetSample(scenario, path, plain, notes string) *Sample {
	return &Sample{
		Scenario: scenario, Variant: map[string]any{"path": path},
		Request:   SampleRequest{Method: "GET", Path: path, Headers: map[string]string{}, Body: "", BodyEncoding: "text"},
		Expected:  map[string]any{"status": 200, "validation_ok": true},
		Plaintext: plain, Notes: notes,
	}
}

func sampleS6(opts SampleOptions) (*Sample, *laberr.Error) {
	wire, _ := crypto.SymmetricEncrypt("aes-128-cbc", []byte("grant-ok-2026"))
	b64 := base64.StdEncoding.EncodeToString(wire)
	v := opts.Variant
	if v == "" {
		v = "json"
	}
	switch v {
	case "json":
		plain := `{"user":"alice","auth":{"grant":"` + b64 + `"},"items":[{"sku":"A-1","qty":2}]}`
		return &Sample{Scenario: "s6", Variant: map[string]any{"mode": "json"}, Request: SampleRequest{Method: "POST", Path: "/api/lab/locate/json", Headers: map[string]string{"Content-Type": "application/json"}, Body: plain, BodyEncoding: "text"}, Expected: map[string]any{"status": 200, "validation_ok": true, "decrypted_text": "grant-ok-2026"}, Plaintext: "grant-ok-2026", Notes: "展示/发送链目标 jsonPointer=auth.grant（base64→raw / raw→base64）。"}, nil
	case "form":
		plain := "user=alice&grant=" + url.QueryEscape(b64) + "&qty=2"
		return &Sample{Scenario: "s6", Variant: map[string]any{"mode": "form"}, Request: SampleRequest{Method: "POST", Path: "/api/lab/locate/form", Headers: map[string]string{"Content-Type": "application/x-www-form-urlencoded"}, Body: plain, BodyEncoding: "text"}, Expected: map[string]any{"status": 200, "validation_ok": true, "decrypted_text": "grant-ok-2026"}, Plaintext: "grant-ok-2026", Notes: "目标 formField=grant。"}, nil
	case "header":
		mode := opts.Encoding
		if mode != "cipher" {
			mode = "plain"
		}
		val := "grant-ok-2026"
		if mode == "cipher" {
			val = b64
		}
		return &Sample{Scenario: "s6", Variant: map[string]any{"mode": "header", "enc": mode}, Request: SampleRequest{Method: "POST", Path: "/api/lab/locate/header", Query: map[string]string{"enc": mode}, Headers: map[string]string{"X-Grant": val}, Body: "", BodyEncoding: "text"}, Expected: map[string]any{"status": 200, "validation_ok": true, "decrypted_text": "grant-ok-2026"}, Plaintext: "grant-ok-2026", Notes: "重放通道验证 header 定位 preSend 双向改写。"}, nil
	case "query":
		mode := opts.Encoding
		if mode != "cipher" {
			mode = "plain"
		}
		val := "grant-ok-2026"
		if mode == "cipher" {
			val = b64
		}
		return &Sample{Scenario: "s6", Variant: map[string]any{"mode": "query", "enc": mode}, Request: SampleRequest{Method: "POST", Path: "/api/lab/locate/query", Query: map[string]string{"token": val, "enc": mode, "page": "3"}, Headers: map[string]string{}, Body: "", BodyEncoding: "text"}, Expected: map[string]any{"status": 200, "validation_ok": true, "decrypted_text": "grant-ok-2026"}, Plaintext: "grant-ok-2026", Notes: "重放通道验证 urlQuery 定位 preSend 双向改写。"}, nil
	default:
		return nil, laberr.BadRequest("unknown_variant", "s6 variant 仅支持 json|form|header|query")
	}
}

func simplePostSample(scenario, path, plain, notes string) *Sample {
	s := simpleGetSample(scenario, path, plain, notes)
	s.Request.Method = "POST"
	s.Request.Headers = map[string]string{"Content-Type": "text/plain"}
	return s
}

func sampleS7(opts SampleOptions) (*Sample, *laberr.Error) {
	v := opts.Variant
	if v == "" {
		v = "json"
	}
	switch v {
	case "json":
		return simplePostSample("s7", "/api/lab/vars/json", "json-source-ok", "extract(json, key)→decrypt(jsonPointer cipher)。"), nil
	case "form":
		return simplePostSample("s7", "/api/lab/vars/form", "form-source-ok", "extract(form, key)→decrypt(formField cipher)。"), nil
	case "query":
		return simpleGetSample("s7", "/api/lab/vars/query?token="+crypto.Key128ASCII, "query-source-ok", "extract(query, token)→decrypt(body)。"), nil
	case "body":
		return simplePostSample("s7", "/api/lab/vars/body", "body-source-ok", "extract(body, regex)→decrypt(jsonPointer cipher)。"), nil
	case "fragmented":
		return simpleGetSample("s7", "/api/lab/vars/fragmented", "fragmented-key-ok", "extract 两段 header + template 拼接 key → decrypt(body)。"), nil
	default:
		return nil, laberr.BadRequest("unknown_variant", "s7 variant 仅支持 json|form|query|body|fragmented")
	}
}

func sampleS8(opts SampleOptions) (*Sample, *laberr.Error) {
	v := opts.Variant
	if v == "" {
		v = "sign"
	}
	switch v {
	case "sign":
		plain := `{"action":"transfer","amount":66}`
		return &Sample{Scenario: "s8", Variant: map[string]any{"mode": "sign"}, Request: SampleRequest{Method: "POST", Path: "/api/lab/custom/sign", Headers: map[string]string{"Content-Type": "application/json", "X-Custom-Sign": ExpectedCustomSign([]byte(plain))}, Body: plain, BodyEncoding: "text"}, Expected: map[string]any{"status": 200, "validation_ok": true}, Plaintext: plain, Notes: "修改 body 而不更新 X-Custom-Sign 将返回 400 sign_mismatch。"}, nil
	case "obfuscate":
		plain := `{"item":"book","qty":3}`
		wire := xorBytes([]byte(plain))
		return &Sample{Scenario: "s8", Variant: map[string]any{"mode": "obfuscate"}, Request: SampleRequest{Method: "POST", Path: "/api/lab/custom/obfuscate", Headers: map[string]string{"Content-Type": "text/plain"}, Body: hex.EncodeToString(wire), BodyEncoding: "text"}, Expected: map[string]any{"status": 200, "validation_ok": true, "decrypted_text": plain}, Plaintext: plain, Notes: "goScript 请求 XOR+hex，响应 hex+XOR。"}, nil
	case "setvar":
		return simplePostSample("s8", "/api/lab/custom/setvar", "setvar-ok-8", "goScript 解析 X-Custom-Token setVars → decrypt({{key}})。"), nil
	default:
		return nil, laberr.BadRequest("unknown_variant", "s8 variant 仅支持 sign|obfuscate|setvar")
	}
}
