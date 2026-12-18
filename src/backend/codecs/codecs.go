package codecs

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"compress/zlib"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"html"
	"io"
	"net/url"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/andybalholm/brotli"
	"github.com/klauspost/compress/zstd"
)

var All = []string{
	"base64", "base64url", "hex", "url", "html", "unicode",
	"gzip", "zlib", "deflate", "brotli", "zstd",
}

var CompressionCodecs = map[string]bool{
	"gzip": true, "zlib": true, "deflate": true, "brotli": true, "zstd": true,
}

func IsValid(name string) bool {
	for _, c := range All {
		if c == name {
			return true
		}
	}
	return false
}

func ContentType(name string) string {
	if CompressionCodecs[name] {
		return "application/octet-stream"
	}
	return "text/plain; charset=utf-8"
}

func Encode(name string, data []byte, pad bool) ([]byte, error) {
	switch name {
	case "base64":
		return []byte(base64.StdEncoding.EncodeToString(data)), nil
	case "base64url":
		if pad {
			return []byte(base64.URLEncoding.EncodeToString(data)), nil
		}
		return []byte(base64.RawURLEncoding.EncodeToString(data)), nil
	case "hex":
		return []byte(hex.EncodeToString(data)), nil
	case "url":
		return []byte(percentEncode(string(data))), nil
	case "html":
		return []byte(html.EscapeString(string(data))), nil
	case "unicode":
		return []byte(unicodeEscape(string(data))), nil
	case "gzip":
		var buf bytes.Buffer
		w := gzip.NewWriter(&buf)
		if _, err := w.Write(data); err != nil {
			return nil, err
		}
		if err := w.Close(); err != nil {
			return nil, err
		}
		return buf.Bytes(), nil
	case "zlib":
		var buf bytes.Buffer
		w := zlib.NewWriter(&buf)
		if _, err := w.Write(data); err != nil {
			return nil, err
		}
		if err := w.Close(); err != nil {
			return nil, err
		}
		return buf.Bytes(), nil
	case "deflate":
		var buf bytes.Buffer
		w, err := flate.NewWriter(&buf, flate.DefaultCompression)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(data); err != nil {
			return nil, err
		}
		if err := w.Close(); err != nil {
			return nil, err
		}
		return buf.Bytes(), nil
	case "brotli":
		var buf bytes.Buffer
		w := brotli.NewWriter(&buf)
		if _, err := w.Write(data); err != nil {
			return nil, err
		}
		if err := w.Close(); err != nil {
			return nil, err
		}
		return buf.Bytes(), nil
	case "zstd":
		var buf bytes.Buffer
		w, err := zstd.NewWriter(&buf)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(data); err != nil {
			return nil, err
		}
		if err := w.Close(); err != nil {
			return nil, err
		}
		return buf.Bytes(), nil
	default:
		return nil, fmt.Errorf("unsupported codec %q", name)
	}
}

func Decode(name string, data []byte) ([]byte, error) {
	switch name {
	case "base64":
		return base64.StdEncoding.DecodeString(strings.TrimSpace(string(data)))
	case "base64url":
		s := strings.TrimSpace(string(data))
		if b, err := base64.URLEncoding.DecodeString(s); err == nil {
			return b, nil
		}
		return base64.RawURLEncoding.DecodeString(strings.TrimRight(s, "="))
	case "hex":
		return hex.DecodeString(strings.TrimSpace(string(data)))
	case "url":
		s, err := url.QueryUnescape(string(data))
		return []byte(s), err
	case "html":
		return []byte(html.UnescapeString(string(data))), nil
	case "unicode":
		return unicodeUnescape(string(data))
	case "gzip":
		r, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			return nil, err
		}
		defer r.Close()
		return readLimited(r)
	case "zlib":
		r, err := zlib.NewReader(bytes.NewReader(data))
		if err != nil {
			return nil, err
		}
		defer r.Close()
		return readLimited(r)
	case "deflate":
		r := flate.NewReader(bytes.NewReader(data))
		defer r.Close()
		return readLimited(r)
	case "brotli":
		return readLimited(brotli.NewReader(bytes.NewReader(data)))
	case "zstd":
		r, err := zstd.NewReader(bytes.NewReader(data))
		if err != nil {
			return nil, err
		}
		defer r.Close()
		return readLimited(r)
	default:
		return nil, fmt.Errorf("unsupported codec %q", name)
	}
}

func readLimited(r io.Reader) ([]byte, error) {
	return io.ReadAll(io.LimitReader(r, 4<<20))
}

func percentEncode(s string) string {
	var b strings.Builder
	const hexDigits = "0123456789ABCDEF"
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_' || c == '.' || c == '~' {
			b.WriteByte(c)
		} else {
			b.WriteByte('%')
			b.WriteByte(hexDigits[c>>4])
			b.WriteByte(hexDigits[c&15])
		}
	}
	return b.String()
}

func unicodeEscape(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r > 0xFFFF {
			r1, r2 := utf16.EncodeRune(r)
			fmt.Fprintf(&b, "\\u%04x\\u%04x", r1, r2)
		} else {
			fmt.Fprintf(&b, "\\u%04x", r)
		}
	}
	return b.String()
}

func unicodeUnescape(s string) ([]byte, error) {
	var units []uint16
	for i := 0; i < len(s); {
		if s[i] == '\\' && i+1 < len(s) && s[i+1] == 'u' {
			if i+6 > len(s) {
				return nil, fmt.Errorf("truncated \\u escape")
			}
			v, err := hex.DecodeString(s[i+2 : i+6])
			if err != nil {
				return nil, fmt.Errorf("invalid \\u escape %q", s[i:i+6])
			}
			units = append(units, uint16(v[0])<<8|uint16(v[1]))
			i += 6
		} else {
			r, size := utf8.DecodeRuneInString(s[i:])
			for _, u := range utf16.Encode([]rune{r}) {
				units = append(units, u)
			}
			i += size
		}
	}
	return []byte(string(utf16.Decode(units))), nil
}
