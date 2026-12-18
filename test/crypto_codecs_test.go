package test

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"strings"
	"testing"

	"dingdong-pipeline-range/backend/codecs"
	"dingdong-pipeline-range/backend/crypto"
)

func TestSymmetricMatrix(t *testing.T) {
	plain := []byte("叮咚对称算法矩阵 😀 payload with binary \x00\xff")
	for _, alg := range crypto.SymmetricAlgorithms {
		t.Run(alg, func(t *testing.T) {
			wire, err := crypto.SymmetricEncrypt(alg, plain)
			if err != nil {
				t.Fatalf("encrypt: %v", err)
			}
			got, err := crypto.SymmetricDecrypt(alg, wire)
			if err != nil {
				t.Fatalf("decrypt: %v", err)
			}
			if !bytes.Equal(got, plain) {
				t.Fatalf("roundtrip mismatch: %q != %q", got, plain)
			}
			bad := append([]byte{}, wire...)
			bad[len(bad)-1] ^= 0x01
			if _, err := crypto.SymmetricDecrypt(alg, bad); err == nil {
				t.Fatalf("expected tampered ciphertext to fail")
			}
		})
	}
}

func TestSymmetricEncodingsAndWrongParams(t *testing.T) {
	for _, alg := range []string{"aes-128-cbc", "aes-192-cbc", "aes-256-cbc", "sm4-cbc"} {
		key := crypto.CanonicalKeyFor(alg)
		if _, err := crypto.SymmetricDecryptWith(alg, mustEnc(t, alg, "abc"), bytes.Repeat([]byte("f"), len(key)), crypto.IV16, nil); err == nil {
			t.Fatalf("%s: wrong key should fail", alg)
		}
		if _, err := crypto.SymmetricDecryptWith(alg, mustEnc(t, alg, "abc"), key, make([]byte, 16), nil); err == nil {
			t.Fatalf("%s: wrong iv should fail", alg)
		}
	}
	// GCM wrong nonce must fail
	wire, _ := crypto.SymmetricEncrypt("aes-128-gcm", []byte("abc"))
	if _, err := crypto.SymmetricDecryptWith("aes-128-gcm", wire, crypto.Key128, nil, []byte("000000000000")); err == nil {
		t.Fatal("GCM wrong nonce should fail")
	}
}

func mustEnc(t *testing.T, alg, s string) []byte {
	t.Helper()
	b, err := crypto.SymmetricEncrypt(alg, []byte(s))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestEnvelopeRSAAndSM2(t *testing.T) {
	rsaPub, err := crypto.ParseRSAPublicKey(string(crypto.RSAPubPEM))
	if err != nil {
		t.Fatal(err)
	}
	rsaPriv, err := crypto.ParseRSAPrivateKey(string(crypto.RSAPrivPEM))
	if err != nil {
		t.Fatal(err)
	}
	rsaPubHex, _ := crypto.ParseRSAPublicKey(crypto.RSAPubDERHex)
	rsaPrivHex, _ := crypto.ParseRSAPrivateKey(crypto.RSAPrivDERHex)
	for _, scheme := range []string{"rsa-pkcs1", "rsa-oaep-sha1", "rsa-oaep-sha256"} {
		max := crypto.EnvelopeMaxPlaintext(scheme)
		msg := bytes.Repeat([]byte("A"), max)
		wire, err := crypto.RSAEncrypt(scheme, rsaPubHex, msg)
		if err != nil {
			t.Fatalf("%s encrypt max: %v", scheme, err)
		}
		got, err := crypto.RSADecrypt(scheme, rsaPrivHex, wire)
		if err != nil || !bytes.Equal(got, msg) {
			t.Fatalf("%s roundtrip: %v", scheme, err)
		}
		if _, err := crypto.RSAEncrypt(scheme, rsaPub, bytes.Repeat([]byte("A"), max+1)); err == nil || !strings.Contains(err.Error(), "plaintext_too_long") {
			t.Fatalf("%s expected plaintext_too_long, got %v", scheme, err)
		}
		if _, err := crypto.RSADecrypt(scheme, rsaPriv, []byte("short")); err == nil {
			t.Fatalf("%s short ciphertext should fail", scheme)
		}
	}

	sm2Pub, err := crypto.ParseSM2PublicKey(crypto.SM2PubB64)
	if err != nil {
		t.Fatal(err)
	}
	sm2Priv, err := crypto.ParseSM2PrivateKey(crypto.SM2PrivB64)
	if err != nil {
		t.Fatal(err)
	}
	for _, order := range []string{"c1c3c2", "c1c2c3"} {
		wire, err := crypto.SM2Encrypt(sm2Pub, []byte("sm2-envelope-ok"), order)
		if err != nil {
			t.Fatalf("sm2 encrypt %s: %v", order, err)
		}
		got, err := crypto.SM2Decrypt(sm2Priv, wire, order)
		if err != nil || string(got) != "sm2-envelope-ok" {
			t.Fatalf("sm2 decrypt %s: %v", order, err)
		}
		if _, err := crypto.SM2Encrypt(sm2Pub, nil, order); err == nil || !strings.Contains(err.Error(), "empty_plaintext") {
			t.Fatalf("sm2 empty plaintext must be rejected, got %v", err)
		}
		for _, bad := range [][]byte{nil, {0x04}, make([]byte, 96), append([]byte{0x04}, make([]byte, 120)...)} {
			if _, err := crypto.SM2Decrypt(sm2Priv, bad, order); err == nil {
				t.Fatalf("sm2 malformed ciphertext len=%d must fail without panic", len(bad))
			}
		}
	}
}

func TestHashesAndCodecs(t *testing.T) {
	// SM3("abc") standard vector
	sm3Hex, _ := crypto.DigestEncoded("sm3", "hex", []byte("abc"))
	if sm3Hex != "66c7f0f462eeedd9d1f2d46bdc10e4e24167c4875cf2f7a2297da02b8f4ba8e0" {
		t.Fatalf("SM3 vector mismatch: %s", sm3Hex)
	}
	shaHex, _ := crypto.DigestEncoded("sha256", "hex", []byte("abc"))
	if shaHex != "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad" {
		t.Fatalf("SHA256 vector mismatch: %s", shaHex)
	}
	if _, err := hex.DecodeString(shaHex); err != nil {
		t.Fatal(err)
	}
	if _, err := base64.StdEncoding.DecodeString("YQ=="); err != nil {
		t.Fatal(err)
	}

	samples := map[string]string{
		"unicode":   "dd-codec:unicode:叮咚😀🎉",
		"url":       "dd-codec:url:a b&c=d 中文+%",
		"html":      `dd-codec:html:<tag a="1">&"'`,
		"base64url": "dd-codec:base64url:任意字节 \xfb\xff\xbf",
	}
	for _, codec := range codecs.All {
		t.Run(codec, func(t *testing.T) {
			msg := "dd-codec:" + codec + ":hello-世界"
			if s, ok := samples[codec]; ok {
				msg = s
			}
			for _, pad := range []bool{false, true} {
				enc, err := codecs.Encode(codec, []byte(msg), pad)
				if err != nil {
					t.Fatalf("encode: %v", err)
				}
				dec, err := codecs.Decode(codec, enc)
				if err != nil || string(dec) != msg {
					t.Fatalf("roundtrip pad=%v: got %q err=%v", pad, dec, err)
				}
			}
		})
	}
}
