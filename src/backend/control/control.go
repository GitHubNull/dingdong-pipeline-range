package control

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"dingdong-pipeline-range/backend/cliconfig"
	"dingdong-pipeline-range/backend/internal/buildinfo"
	"dingdong-pipeline-range/backend/tools"
)

type Config struct {
	CLI     cliconfig.Config
	Tools   *tools.Service
	Profile string
	Logf    func(format string, args ...any)
}

type Service struct {
	cfg     cliconfig.Config
	tools   *tools.Service
	profile string
	logf    func(format string, args ...any)
}

func New(cfg Config) *Service {
	profile := cfg.Profile
	if profile == "" {
		profile = buildinfo.Profile()
	}
	logf := cfg.Logf
	if logf == nil {
		logf = log.Printf
	}
	return &Service{cfg: cfg.CLI, tools: cfg.Tools, profile: profile, logf: logf}
}

func (s *Service) Enabled() bool { return s.cfg.IsEnabled() }

type auditState struct {
	command string
	source  string
	errCode string
}

type auditKey struct{}

func stateFrom(ctx context.Context) *auditState {
	st, _ := ctx.Value(auditKey{}).(*auditState)
	return st
}

// Protect enforces enablement, Origin rejection, loopback bypass and remote bearer auth.
func (s *Service) Protect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		source, loopback := peerFromRemoteAddr(r.RemoteAddr)
		st := &auditState{command: defaultCommand(r), source: source}
		if cmd := peekCommand(r); cmd != "" {
			st.command = cmd
		}
		r = r.WithContext(context.WithValue(r.Context(), auditKey{}, st))
		finish := func(status int) {
			code := st.errCode
			ok := status < 400 && code == ""
			if !ok && code == "" {
				code = "http_" + strconv.Itoa(status)
			}
			s.audit(st.command, st.source, ok, code, time.Since(start))
		}

		if !s.cfg.IsEnabled() {
			st.errCode = "cli_disabled"
			writeControlError(w, http.StatusForbidden, "cli_disabled",
				"CLI 控制面未启用（cli_disabled）：开发构建默认开启，生产构建需通过 --cli on、DINGDONG_CLI=1 或配置文件 enabled: true 显式开启")
			finish(http.StatusForbidden)
			return
		}
		if strings.TrimSpace(r.Header.Get("Origin")) != "" {
			st.errCode = "origin_forbidden"
			writeControlError(w, http.StatusForbidden, "origin_forbidden", "控制面禁止携带 Origin 头的浏览器跨域请求")
			finish(http.StatusForbidden)
			return
		}
		if !loopback {
			if strings.TrimSpace(r.Header.Get("Authorization")) == "" {
				st.errCode = "unauthorized"
				writeControlError(w, http.StatusUnauthorized, "unauthorized", "非回环访问需要 Authorization: Bearer <token>")
				finish(http.StatusUnauthorized)
				return
			}
			if !s.cfg.RemoteEnabled || !s.cfg.HasValidRemoteToken() ||
				!bearerMatches(r.Header.Get("Authorization"), s.cfg.EffectiveToken()) {
				st.errCode = "forbidden"
				writeControlError(w, http.StatusForbidden, "forbidden", "远程访问被拒绝：未开启远程访问或 token 无效")
				finish(http.StatusForbidden)
				return
			}
		}

		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		finish(sw.status)
	})
}

func (s *Service) audit(command, source string, ok bool, errorCode string, dur time.Duration) {
	if strings.TrimSpace(errorCode) == "" {
		errorCode = "-"
	}
	s.logf("[cli-audit] command=%s source=%s ok=%t errorCode=%s durationMs=%d",
		sanitizeAudit(command), sanitizeAudit(source), ok, sanitizeAudit(errorCode), dur.Milliseconds())
}

func sanitizeAudit(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return "-"
	}
	var b strings.Builder
	runes := 0
	for _, r := range v {
		if runes >= 64 {
			break
		}
		if r <= 0x20 || r == 0x7f {
			b.WriteRune('_')
		} else {
			b.WriteRune(r)
		}
		runes++
	}
	return b.String()
}

func peerFromRemoteAddr(addr string) (string, bool) {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}
	host = strings.TrimSpace(strings.Trim(host, "[]"))
	if host == "" {
		return "unknown", false
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return host, false
	}
	if ip.IsLoopback() {
		return "local", true
	}
	return ip.String(), false
}

func bearerMatches(header, expected string) bool {
	if expected == "" {
		return false
	}
	parts := strings.Fields(header)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(parts[1]), []byte(expected)) == 1
}

func defaultCommand(r *http.Request) string {
	switch {
	case r.URL.Path == "/cli/v1/status":
		return "status"
	case r.URL.Path == "/cli/v1/invoke":
		return "invoke"
	case r.URL.Path == "/mcp":
		return "mcp"
	case strings.HasPrefix(r.URL.Path, "/cli/v1/"):
		if rest := strings.TrimPrefix(r.URL.Path, "/cli/v1/"); rest != "" {
			return rest
		}
		return "cli"
	default:
		return "-"
	}
}

func peekCommand(r *http.Request) string {
	if r.Method != http.MethodPost || r.Body == nil {
		return ""
	}
	if r.URL.Path != "/cli/v1/invoke" && r.URL.Path != "/mcp" {
		return ""
	}
	buf := peekBody(r, 64<<10)
	if len(buf) == 0 {
		return ""
	}
	if r.URL.Path == "/cli/v1/invoke" {
		var req struct {
			Command string `json:"command"`
		}
		if json.Unmarshal(buf, &req) == nil && strings.TrimSpace(req.Command) != "" {
			return strings.TrimSpace(req.Command)
		}
		return ""
	}
	var req struct {
		Method string `json:"method"`
		Params struct {
			Name string `json:"name"`
		} `json:"params"`
	}
	if json.Unmarshal(buf, &req) != nil {
		return ""
	}
	if req.Method == "tools/call" && strings.TrimSpace(req.Params.Name) != "" {
		return strings.TrimSpace(req.Params.Name)
	}
	if strings.TrimSpace(req.Method) != "" {
		return strings.TrimSpace(req.Method)
	}
	return ""
}

func peekBody(r *http.Request, limit int64) []byte {
	orig := r.Body
	buf, _ := io.ReadAll(io.LimitReader(orig, limit))
	r.Body = &combinedReadCloser{Reader: io.MultiReader(bytes.NewReader(buf), orig), Closer: orig}
	return buf
}

type combinedReadCloser struct {
	io.Reader
	io.Closer
}

type statusWriter struct {
	http.ResponseWriter
	status int
	wrote  bool
}

func (w *statusWriter) WriteHeader(code int) {
	if !w.wrote {
		w.status = code
		w.wrote = true
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if !w.wrote {
		w.status = http.StatusOK
		w.wrote = true
	}
	return w.ResponseWriter.Write(b)
}

func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
