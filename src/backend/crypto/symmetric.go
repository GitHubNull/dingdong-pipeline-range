package crypto

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"fmt"

	"github.com/tjfoc/gmsm/sm4"
)

var SymmetricAlgorithms = []string{
	"aes-128-cbc", "aes-192-cbc", "aes-256-cbc",
	"aes-128-gcm", "aes-256-gcm", "sm4-ecb", "sm4-cbc",
}

func IsSymmetricAlgorithm(alg string) bool {
	for _, a := range SymmetricAlgorithms {
		if a == alg {
			return true
		}
	}
	return false
}

func CanonicalKeyFor(alg string) []byte {
	switch alg {
	case "aes-192-cbc":
		return Key192
	case "aes-256-cbc", "aes-256-gcm":
		return Key256
	default:
		return Key128
	}
}

func pkcs7Pad(data []byte, blockSize int) []byte {
	pad := blockSize - len(data)%blockSize
	return append(append([]byte{}, data...), bytes.Repeat([]byte{byte(pad)}, pad)...)
}

func pkcs7Unpad(data []byte, blockSize int) ([]byte, error) {
	if len(data) == 0 || len(data)%blockSize != 0 {
		return nil, fmt.Errorf("invalid padded data length %d", len(data))
	}
	pad := int(data[len(data)-1])
	if pad == 0 || pad > blockSize || pad > len(data) {
		return nil, fmt.Errorf("invalid PKCS7 padding")
	}
	for _, b := range data[len(data)-pad:] {
		if int(b) != pad {
			return nil, fmt.Errorf("invalid PKCS7 padding bytes")
		}
	}
	return data[:len(data)-pad], nil
}

// SymmetricEncrypt encrypts plaintext using the canonical key/IV/nonce for alg.
func SymmetricEncrypt(alg string, plain []byte) ([]byte, error) {
	return SymmetricEncryptWith(alg, plain, CanonicalKeyFor(alg), IV16, Nonce12)
}

func SymmetricDecrypt(alg string, wire []byte) ([]byte, error) {
	return SymmetricDecryptWith(alg, wire, CanonicalKeyFor(alg), IV16, Nonce12)
}

func SymmetricEncryptWith(alg string, plain, key, iv, nonce []byte) ([]byte, error) {
	if len(nonce) == 0 {
		nonce = Nonce12
	}
	switch alg {
	case "aes-128-cbc", "aes-192-cbc", "aes-256-cbc":
		if len(iv) != aes.BlockSize {
			return nil, fmt.Errorf("CBC IV must be 16 bytes, got %d", len(iv))
		}
		block, err := aes.NewCipher(key)
		if err != nil {
			return nil, err
		}
		padded := pkcs7Pad(plain, aes.BlockSize)
		out := make([]byte, len(padded))
		cipher.NewCBCEncrypter(block, iv).CryptBlocks(out, padded)
		return out, nil
	case "aes-128-gcm", "aes-256-gcm":
		if len(nonce) != 12 {
			return nil, fmt.Errorf("GCM nonce must be 12 bytes, got %d", len(nonce))
		}
		block, err := aes.NewCipher(key)
		if err != nil {
			return nil, err
		}
		gcm, err := cipher.NewGCM(block)
		if err != nil {
			return nil, err
		}
		return gcm.Seal(nil, nonce, plain, nil), nil
	case "sm4-ecb":
		block, err := sm4.NewCipher(key)
		if err != nil {
			return nil, err
		}
		padded := pkcs7Pad(plain, block.BlockSize())
		out := make([]byte, len(padded))
		for i := 0; i < len(padded); i += block.BlockSize() {
			block.Encrypt(out[i:i+block.BlockSize()], padded[i:i+block.BlockSize()])
		}
		return out, nil
	case "sm4-cbc":
		if len(iv) != 16 {
			return nil, fmt.Errorf("SM4-CBC IV must be 16 bytes, got %d", len(iv))
		}
		block, err := sm4.NewCipher(key)
		if err != nil {
			return nil, err
		}
		padded := pkcs7Pad(plain, block.BlockSize())
		out := make([]byte, len(padded))
		cipher.NewCBCEncrypter(block, iv).CryptBlocks(out, padded)
		return out, nil
	default:
		return nil, fmt.Errorf("unsupported symmetric algorithm %q", alg)
	}
}

func SymmetricDecryptWith(alg string, wire, key, iv, nonce []byte) ([]byte, error) {
	if len(nonce) == 0 {
		nonce = Nonce12
	}
	switch alg {
	case "aes-128-cbc", "aes-192-cbc", "aes-256-cbc":
		if len(iv) != aes.BlockSize {
			return nil, fmt.Errorf("CBC IV must be 16 bytes, got %d", len(iv))
		}
		if len(wire) == 0 || len(wire)%aes.BlockSize != 0 {
			return nil, fmt.Errorf("ciphertext length %d is not a multiple of 16", len(wire))
		}
		block, err := aes.NewCipher(key)
		if err != nil {
			return nil, err
		}
		out := make([]byte, len(wire))
		cipher.NewCBCDecrypter(block, iv).CryptBlocks(out, wire)
		return pkcs7Unpad(out, aes.BlockSize)
	case "aes-128-gcm", "aes-256-gcm":
		if len(nonce) != 12 {
			return nil, fmt.Errorf("GCM nonce must be 12 bytes, got %d", len(nonce))
		}
		block, err := aes.NewCipher(key)
		if err != nil {
			return nil, err
		}
		gcm, err := cipher.NewGCM(block)
		if err != nil {
			return nil, err
		}
		if len(wire) < gcm.Overhead() {
			return nil, fmt.Errorf("GCM ciphertext shorter than tag")
		}
		return gcm.Open(nil, nonce, wire, nil)
	case "sm4-ecb":
		block, err := sm4.NewCipher(key)
		if err != nil {
			return nil, err
		}
		bs := block.BlockSize()
		if len(wire) == 0 || len(wire)%bs != 0 {
			return nil, fmt.Errorf("ciphertext length %d is not a multiple of %d", len(wire), bs)
		}
		out := make([]byte, len(wire))
		for i := 0; i < len(wire); i += bs {
			block.Decrypt(out[i:i+bs], wire[i:i+bs])
		}
		return pkcs7Unpad(out, bs)
	case "sm4-cbc":
		if len(iv) != 16 {
			return nil, fmt.Errorf("SM4-CBC IV must be 16 bytes, got %d", len(iv))
		}
		block, err := sm4.NewCipher(key)
		if err != nil {
			return nil, err
		}
		bs := block.BlockSize()
		if len(wire) == 0 || len(wire)%bs != 0 {
			return nil, fmt.Errorf("ciphertext length %d is not a multiple of %d", len(wire), bs)
		}
		out := make([]byte, len(wire))
		cipher.NewCBCDecrypter(block, iv).CryptBlocks(out, wire)
		return pkcs7Unpad(out, bs)
	default:
		return nil, fmt.Errorf("unsupported symmetric algorithm %q", alg)
	}
}
