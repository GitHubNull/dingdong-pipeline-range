package crypto

import (
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"strings"

	"github.com/tjfoc/gmsm/sm2"
)

var EnvelopeSchemes = []string{"rsa-pkcs1", "rsa-oaep-sha1", "rsa-oaep-sha256", "sm2"}

func IsEnvelopeScheme(s string) bool {
	for _, v := range EnvelopeSchemes {
		if v == s {
			return true
		}
	}
	return false
}

func EnvelopeMaxPlaintext(scheme string) int {
	switch scheme {
	case "rsa-pkcs1":
		return 245
	case "rsa-oaep-sha1":
		return 214
	case "rsa-oaep-sha256":
		return 190
	case "sm2":
		return 1024
	default:
		return 0
	}
}

func ParseRSAPrivateKey(text string) (*rsa.PrivateKey, error) {
	candidates, err := keyCandidates(text)
	if err != nil {
		return nil, err
	}
	for _, der := range candidates {
		if key, err := x509.ParsePKCS1PrivateKey(der); err == nil {
			return key, nil
		}
		if parsed, err := x509.ParsePKCS8PrivateKey(der); err == nil {
			if key, ok := parsed.(*rsa.PrivateKey); ok {
				return key, nil
			}
		}
	}
	return nil, fmt.Errorf("invalid RSA private key: none of PEM/DER-hex/DER-base64 parsed")
}

func ParseRSAPublicKey(text string) (*rsa.PublicKey, error) {
	candidates, err := keyCandidates(text)
	if err != nil {
		return nil, err
	}
	for _, der := range candidates {
		if key, err := x509.ParsePKCS1PublicKey(der); err == nil {
			return key, nil
		}
		if parsed, err := x509.ParsePKIXPublicKey(der); err == nil {
			if key, ok := parsed.(*rsa.PublicKey); ok {
				return key, nil
			}
		}
	}
	return nil, fmt.Errorf("invalid RSA public key: none of PEM/DER-hex/DER-base64 parsed")
}

// keyCandidates returns PEM/hex/base64 candidates; hex is preferred over base64
// because pure hex strings of multiple-of-4 length are also valid base64.
func keyCandidates(text string) ([][]byte, error) {
	trimmed := strings.TrimSpace(text)
	if strings.Contains(trimmed, "-----BEGIN") {
		block, _ := pem.Decode([]byte(trimmed))
		if block == nil {
			return nil, fmt.Errorf("invalid PEM block")
		}
		return [][]byte{block.Bytes}, nil
	}
	var out [][]byte
	if b, err := hex.DecodeString(trimmed); err == nil {
		out = append(out, b)
	}
	if b, err := base64.StdEncoding.DecodeString(trimmed); err == nil {
		out = append(out, b)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("key is not valid PEM, hex or base64")
	}
	return out, nil
}

func RSAEncrypt(scheme string, pub *rsa.PublicKey, plain []byte) ([]byte, error) {
	if pub == nil {
		return nil, fmt.Errorf("nil RSA public key")
	}
	if len(plain) > EnvelopeMaxPlaintext(scheme) {
		return nil, fmt.Errorf("plaintext_too_long: %d > %d", len(plain), EnvelopeMaxPlaintext(scheme))
	}
	switch scheme {
	case "rsa-pkcs1":
		return rsa.EncryptPKCS1v15(rand.Reader, pub, plain)
	case "rsa-oaep-sha1":
		return rsa.EncryptOAEP(sha1.New(), rand.Reader, pub, plain, nil)
	case "rsa-oaep-sha256":
		return rsa.EncryptOAEP(sha256.New(), rand.Reader, pub, plain, nil)
	default:
		return nil, fmt.Errorf("unsupported RSA scheme %q", scheme)
	}
}

func RSADecrypt(scheme string, priv *rsa.PrivateKey, wire []byte) ([]byte, error) {
	if priv == nil {
		return nil, fmt.Errorf("nil RSA private key")
	}
	if len(wire) != priv.Size() {
		return nil, fmt.Errorf("RSA ciphertext must be %d bytes, got %d", priv.Size(), len(wire))
	}
	switch scheme {
	case "rsa-pkcs1":
		return rsa.DecryptPKCS1v15(rand.Reader, priv, wire)
	case "rsa-oaep-sha1":
		return rsa.DecryptOAEP(sha1.New(), rand.Reader, priv, wire, nil)
	case "rsa-oaep-sha256":
		return rsa.DecryptOAEP(sha256.New(), rand.Reader, priv, wire, nil)
	default:
		return nil, fmt.Errorf("unsupported RSA scheme %q", scheme)
	}
}

func ParseSM2PublicKey(text string) (*sm2.PublicKey, error) {
	raw, err := decodeHexOrB64(text)
	if err != nil {
		return nil, err
	}
	curve := sm2.P256Sm2()
	if len(raw) != 65 || raw[0] != 0x04 {
		return nil, fmt.Errorf("SM2 public key must be 65-byte uncompressed 04||X||Y")
	}
	x, y := elliptic.Unmarshal(curve, raw)
	if x == nil {
		return nil, fmt.Errorf("SM2 public key point is not on curve")
	}
	return &sm2.PublicKey{Curve: curve, X: x, Y: y}, nil
}

func ParseSM2PrivateKey(text string) (*sm2.PrivateKey, error) {
	raw, err := decodeHexOrB64(text)
	if err != nil {
		return nil, err
	}
	curve := sm2.P256Sm2()
	if len(raw) != 32 {
		return nil, fmt.Errorf("SM2 private key must be 32 bytes")
	}
	d := new(bigInt).SetBytes(raw)
	if d.Sign() <= 0 || d.Cmp(curve.Params().N) >= 0 {
		return nil, fmt.Errorf("SM2 private scalar out of range")
	}
	x, y := curve.ScalarBaseMult(raw)
	priv := &sm2.PrivateKey{
		PublicKey: sm2.PublicKey{Curve: curve, X: x, Y: y},
		D:         d,
	}
	return priv, nil
}

func decodeHexOrB64(text string) ([]byte, error) {
	trimmed := strings.TrimSpace(text)
	if b, err := hex.DecodeString(trimmed); err == nil {
		return b, nil
	}
	if b, err := base64.StdEncoding.DecodeString(trimmed); err == nil {
		return b, nil
	}
	return nil, fmt.Errorf("invalid hex/base64 key")
}

func SM2Encrypt(pub *sm2.PublicKey, plain []byte, order string) (out []byte, err error) {
	if pub == nil || pub.X == nil || pub.Y == nil {
		return nil, fmt.Errorf("nil SM2 public key")
	}
	if len(plain) == 0 {
		return nil, fmt.Errorf("empty_plaintext: SM2 rejects empty plaintext")
	}
	if len(plain) > EnvelopeMaxPlaintext("sm2") {
		return nil, fmt.Errorf("plaintext_too_long: %d > 1024", len(plain))
	}
	mode, err := sm2Mode(order)
	if err != nil {
		return nil, err
	}
	defer func() {
		if r := recover(); r != nil {
			out, err = nil, fmt.Errorf("SM2 encrypt failed: %v", r)
		}
	}()
	return sm2.Encrypt(pub, plain, rand.Reader, mode)
}

func SM2Decrypt(priv *sm2.PrivateKey, wire []byte, order string) (out []byte, err error) {
	if priv == nil || priv.D == nil {
		return nil, fmt.Errorf("nil SM2 private key")
	}
	if len(wire) < 97 || wire[0] != 0x04 {
		return nil, fmt.Errorf("invalid SM2 ciphertext: need >=97 bytes with 04 prefix")
	}
	mode, err := sm2Mode(order)
	if err != nil {
		return nil, err
	}
	defer func() {
		if r := recover(); r != nil {
			out, err = nil, fmt.Errorf("SM2 decrypt failed: %v", r)
		}
	}()
	plain, err := sm2.Decrypt(priv, wire, mode)
	if err != nil {
		return nil, err
	}
	if len(plain) == 0 {
		return nil, fmt.Errorf("SM2 decrypted to empty plaintext")
	}
	return plain, nil
}

func sm2Mode(order string) (int, error) {
	switch order {
	case "", "c1c3c2":
		return sm2.C1C3C2, nil
	case "c1c2c3":
		return sm2.C1C2C3, nil
	default:
		return 0, fmt.Errorf("invalid SM2 cipher order %q", order)
	}
}
