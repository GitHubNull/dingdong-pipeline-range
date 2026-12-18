package crypto

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"math/big"

	"github.com/tjfoc/gmsm/sm3"
)

type bigInt = big.Int

var HashAlgorithms = []string{"md5", "sha1", "sha256", "sm3"}

func Digest(alg string, data []byte) ([]byte, error) {
	switch alg {
	case "md5":
		sum := md5.Sum(data)
		return sum[:], nil
	case "sha1":
		sum := sha1.Sum(data)
		return sum[:], nil
	case "sha256":
		sum := sha256.Sum256(data)
		return sum[:], nil
	case "sm3":
		sum := sm3.Sm3Sum(data)
		return sum, nil
	default:
		return nil, fmt.Errorf("unsupported hash algorithm %q", alg)
	}
}

func DigestEncoded(alg, enc string, data []byte) (string, error) {
	raw, err := Digest(alg, data)
	if err != nil {
		return "", err
	}
	switch enc {
	case "hex":
		return hex.EncodeToString(raw), nil
	case "base64":
		return base64.StdEncoding.EncodeToString(raw), nil
	default:
		return "", fmt.Errorf("unsupported digest encoding %q", enc)
	}
}

func SHA256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
