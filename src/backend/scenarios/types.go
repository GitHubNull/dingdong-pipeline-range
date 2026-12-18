package scenarios

import (
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"dingdong-pipeline-range/backend/laberr"
	"dingdong-pipeline-range/backend/store"
)

type Input struct {
	Method   string
	Path     string
	Query    url.Values
	RawQuery string
	Headers  http.Header
	Host     string
	Body     []byte
}

type Output struct {
	Status     int
	Headers    map[string]string
	Body       []byte
	Validation store.Validation
}

type Handler func(in *Input) (*Output, *laberr.Error)

type EndpointMeta struct {
	Method      string   `json:"method"`
	Path        string   `json:"path"`
	Description string   `json:"description"`
	QueryParams []string `json:"query_params,omitempty"`
}

type ScenarioMeta struct {
	ID           string         `json:"id"`
	Name         string         `json:"name"`
	Summary      string         `json:"summary"`
	Capabilities []string       `json:"capabilities"`
	Endpoints    []EndpointMeta `json:"endpoints"`
	Params       map[string]any `json:"params"`
	Steps        []string       `json:"steps"`
	Expected     []string       `json:"expected"`
	SampleHint   map[string]any `json:"sample_hint,omitempty"`
}

type SampleRequest struct {
	Method       string            `json:"method"`
	Path         string            `json:"path"`
	Query        map[string]string `json:"query,omitempty"`
	Headers      map[string]string `json:"headers"`
	Body         string            `json:"body"`
	BodyEncoding string            `json:"body_encoding"`
}

type Sample struct {
	Scenario  string         `json:"scenario"`
	Variant   map[string]any `json:"variant"`
	Request   SampleRequest  `json:"request"`
	Expected  map[string]any `json:"expected"`
	Plaintext string         `json:"plaintext"`
	Notes     string         `json:"notes"`
}

func JSONOutput(status int, v any, val store.Validation) *Output {
	b, _ := json.Marshal(v)
	if val.BodySHA256 == "" && status < 400 {
		val.BodySHA256 = sha256Of(v)
	}
	return &Output{
		Status:  status,
		Headers: map[string]string{"Content-Type": "application/json; charset=utf-8"},
		Body:    b,
		Validation: val,
	}
}

func sha256Of(v any) string {
	b, _ := json.Marshal(v)
	h := sha256Sum(b)
	return h
}

func okText(text, alg string) store.Validation {
	if utf8.RuneCountInString(text) > 4096 {
		r := []rune(text)
		text = string(r[:4096]) + "…(truncated)"
	}
	return store.Validation{OK: true, DecryptedText: text, Algorithm: alg}
}

func failOut(status int, code, msg, decrypted string) (*Output, *laberr.Error) {
	val := store.Validation{OK: false, Code: code, Reason: msg, DecryptedText: decrypted}
	return &Output{Status: status, Validation: val}, laberr.New(status, code, msg)
}

func decodePayload(enc string, raw []byte) ([]byte, *laberr.Error) {
	switch enc {
	case "", "base64":
		b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(raw)))
		if err != nil {
			return nil, laberr.BadRequest("decrypt_failed", "base64 解码失败: "+err.Error())
		}
		return b, nil
	case "hex":
		b, err := hex.DecodeString(strings.TrimSpace(string(raw)))
		if err != nil {
			return nil, laberr.BadRequest("decrypt_failed", "hex 解码失败: "+err.Error())
		}
		return b, nil
	default:
		return nil, laberr.BadRequest("invalid_encoding", fmt.Sprintf("不支持的编码 %q，仅支持 base64|hex", enc))
	}
}

func encodePayload(enc string, raw []byte) []byte {
	if enc == "hex" {
		return []byte(hex.EncodeToString(raw))
	}
	return []byte(base64.StdEncoding.EncodeToString(raw))
}

func nowRFC3339() string {
	return time.Now().UTC().Format(time.RFC3339)
}
