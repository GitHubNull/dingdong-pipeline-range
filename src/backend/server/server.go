package server

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"dingdong-pipeline-range/backend/cliconfig"
	"dingdong-pipeline-range/backend/control"
	"dingdong-pipeline-range/backend/crypto"
	"dingdong-pipeline-range/backend/internal/buildinfo"
	"dingdong-pipeline-range/backend/laberr"
	"dingdong-pipeline-range/backend/mcp"
	"dingdong-pipeline-range/backend/scenarios"
	"dingdong-pipeline-range/backend/store"
	"dingdong-pipeline-range/backend/tools"
	"dingdong-pipeline-range/backend/web"
)

type Config struct {
	Host           string
	Port           int
	RecordCapacity int
	LogCapacity    int
	CLI            cliconfig.Config
}

type Server struct {
	Cfg     Config
	Records *store.RecordStore
	Logs    *store.LogStore
	Tools   *tools.Service
	MCP     *mcp.Handler
	Control *control.Service
	BaseURL string
}

func New(cfg Config) *Server {
	if cfg.RecordCapacity <= 0 {
		cfg.RecordCapacity = 200
	}
	if cfg.LogCapacity <= 0 {
		cfg.LogCapacity = 2000
	}
	baseURL := fmt.Sprintf("http://%s", net.JoinHostPort(cfg.Host, fmt.Sprintf("%d", cfg.Port)))
	s := &Server{
		Cfg: cfg, Records: store.NewRecordStore(cfg.RecordCapacity), Logs: store.NewLogStore(cfg.LogCapacity), BaseURL: baseURL,
	}
	s.Tools = &tools.Service{
		BaseURL: baseURL, MCPURL: baseURL + "/mcp",
		Records: s.Records, Logs: s.Logs, LogCapacity: cfg.LogCapacity, StartedAt: time.Now(),
	}
	s.MCP = mcp.New(s.Tools)
	s.Control = control.New(control.Config{CLI: cfg.CLI, Tools: s.Tools, Profile: buildinfo.Profile()})
	return s
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/mcp", s.Control.Protect(s.MCP))
	cliHandler := s.Control.Handler()
	mux.Handle("/cli/v1/", cliHandler)
	mux.Handle("/cli/v1", cliHandler)
	mux.HandleFunc("/api/lab/", s.handleAPI)
	mux.Handle("/", web.Handler())
	return s.recoverMiddleware(mux)
}

func (s *Server) ListenAndServe() error {
	addr := net.JoinHostPort(s.Cfg.Host, fmt.Sprintf("%d", s.Cfg.Port))
	isLoopback := s.Cfg.Host == "127.0.0.1" || s.Cfg.Host == "localhost" || s.Cfg.Host == "::1"
	s.Logs.Add("info", "startup", "", "", fmt.Sprintf("靶场启动于 %s", s.BaseURL), map[string]any{
		"version": crypto.Version, "loopback_only": isLoopback, "record_capacity": s.Cfg.RecordCapacity, "log_capacity": s.Cfg.LogCapacity,
		"cli_enabled": s.Cfg.CLI.IsEnabled(), "cli_remote_enabled": s.Cfg.CLI.RemoteEnabled,
	})
	if !isLoopback {
		log.Printf("[安全警告] 当前监听地址 %s 非本机回环！所有测试密钥公开，禁止公网暴露！", addr)
		s.Logs.Add("warn", "security_warning", "", "", "监听地址非回环，存在公网暴露风险", map[string]any{"addr": addr})
	}
	log.Printf("叮咚流水线靶场 %s 已启动: %s （仅限本机测试；所有测试密钥公开；禁止公网暴露）", crypto.Version, s.BaseURL)
	log.Printf("Web 实验台: %s/  |  MCP: %s/mcp  |  CLI 控制面: %s/cli/v1/status (enabled=%t remote=%t)",
		s.BaseURL, s.BaseURL, s.BaseURL, s.Cfg.CLI.IsEnabled(), s.Cfg.CLI.RemoteEnabled)
	return http.ListenAndServe(addr, s.Handler())
}

func (s *Server) recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				s.Logs.Add("error", "panic_recovered", "", "", fmt.Sprintf("请求处理异常已恢复: %v", rec), map[string]any{"path": r.URL.Path})
				writeError(w, laberr.New(500, "internal_error", "服务内部异常已拦截，进程未崩溃"))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleAPI(w http.ResponseWriter, r *http.Request) {
	if isManagementPath(r.URL.Path) {
		s.handleManagement(w, r)
		return
	}
	s.handleBusiness(w, r)
}

func (s *Server) handleManagement(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	var out map[string]any
	var lerr *laberr.Error
	switch {
	case p == "/api/lab/health" && r.Method == http.MethodGet:
		out = map[string]any{"ok": true, "name": crypto.Name, "version": crypto.Version}
	case p == "/api/lab/meta" && r.Method == http.MethodGet:
		out, lerr = s.Tools.Call(r.Context(), "info", queryArgs(r))
	case p == "/api/lab/tools" && r.Method == http.MethodGet:
		out = map[string]any{"tools": s.Tools.Definitions()}
	case p == "/api/lab/sample" && r.Method == http.MethodGet:
		out, lerr = s.Tools.Call(r.Context(), "sample", queryArgs(r))
	case p == "/api/lab/records" && r.Method == http.MethodGet:
		out, lerr = s.Tools.Call(r.Context(), "records", queryArgs(r))
	case p == "/api/lab/records/reset" && r.Method == http.MethodPost:
		out, lerr = s.Tools.Call(r.Context(), "records_reset", nil)
	case strings.HasPrefix(p, "/api/lab/records/") && r.Method == http.MethodGet:
		id := strings.TrimPrefix(p, "/api/lab/records/")
		out, lerr = s.Tools.Call(r.Context(), "record", map[string]any{"id": id})
	default:
		lerr = laberr.New(404, "not_found", "未知的管理接口或方法不匹配")
	}
	if lerr != nil {
		writeError(w, lerr)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleBusiness(w http.ResponseWriter, r *http.Request) {
	reqBody, readErr := readBodyLimited(w, r)
	if readErr != nil {
		writeError(w, readErr)
		return
	}
	scenarioID, handler := scenarios.Match(r.Method, r.URL.Path)
	if handler == nil {
		code := "not_found"
		msg := fmt.Sprintf("未找到业务端点 %s %s", r.Method, r.URL.Path)
		if scenarios.IsKnownBusinessPath(r.URL.Path) {
			code = "method_not_allowed"
			msg = fmt.Sprintf("端点 %s 不支持方法 %s", r.URL.Path, r.Method)
		}
		val := store.Validation{OK: false, Code: code, Reason: msg}
		cw := newCaptureWriter()
		cw.Header().Set("Content-Type", "application/json; charset=utf-8")
		writeError(cw, laberr.New(404, code, msg))
		rec := s.Records.Add(buildRecord(r, "unknown", reqBody, cw, val))
		setDiagnosticHeaders(cw.Header(), rec)
		cw.flushTo(w)
		return
	}

	in := &scenarios.Input{
		Method: r.Method, Path: r.URL.Path, Query: r.URL.Query(), RawQuery: r.URL.RawQuery,
		Headers: r.Header.Clone(), Host: r.Host, Body: reqBody,
	}
	out, hErr := handler(in)
	if out == nil {
		out = &scenarios.Output{Status: 500}
	}
	cw := newCaptureWriter()
	for k, v := range out.Headers {
		cw.Header().Set(k, v)
	}
	val := out.Validation
	if val.Code != "" || hErr != nil {
		if hErr != nil && val.Code == "" {
			val.Code = hErr.Code
			val.Reason = hErr.Message
		}
		val.OK = false
	}
	if hErr != nil {
		cw.Header().Set("Content-Type", "application/json; charset=utf-8")
		writeError(cw, hErr)
	} else {
		cw.WriteHeader(out.Status)
		_, _ = cw.Write(out.Body)
	}
	rec := buildRecord(r, scenarioID, reqBody, cw, val)
	if hErr != nil && hErr.Extra != nil {
		if rec.Validation.Extra == nil {
			rec.Validation.Extra = map[string]any{}
		}
		for k, v := range hErr.Extra {
			rec.Validation.Extra[k] = v
		}
	}
	rec = s.Records.Add(rec)
	setDiagnosticHeaders(cw.Header(), rec)

	s.logRequest(in, rec, hErr)
	cw.flushTo(w)
}

func (s *Server) logRequest(in *scenarios.Input, rec store.Record, hErr *laberr.Error) {
	s.Logs.Add("info", "http_inbound", rec.Scenario, rec.ID,
		fmt.Sprintf("入站 %s %s Host=%s bytes=%d sha256=%s", in.Method, in.Path, in.Host, rec.BodyBytes, rec.BodySHA256),
		map[string]any{"query": in.RawQuery, "content_type": in.Headers.Get("Content-Type")},
	)
	if hErr != nil {
		details := map[string]any{"code": hErr.Code, "status": rec.Status, "body_sha256": rec.BodySHA256}
		if rec.Validation.DecryptedText != "" {
			details["decrypted_text"] = rec.Validation.DecryptedText
		}
		for k, v := range hErr.Extra {
			details[k] = v
		}
		s.Logs.Add("warn", "scenario_failed", rec.Scenario, rec.ID, fmt.Sprintf("校验/解密失败 [%s]: %s", hErr.Code, hErr.Message), details)
		return
	}
	details := map[string]any{"status": rec.Status, "body_sha256": rec.BodySHA256, "algorithm": rec.Validation.Algorithm}
	if rec.Validation.DecryptedText != "" {
		details["decrypted_text"] = rec.Validation.DecryptedText
	}
	event := "scenario_ok"
	if rec.Status == 302 {
		event = "redirect"
		details["location"] = rec.Validation.Extra["location"]
	}
	s.Logs.Add("info", event, rec.Scenario, rec.ID, fmt.Sprintf("场景 %s 处理成功 status=%d", rec.Scenario, rec.Status), details)
}

func readBodyLimited(w http.ResponseWriter, r *http.Request) ([]byte, *laberr.Error) {
	if r.Body == nil {
		return nil, nil
	}
	r.Body = http.MaxBytesReader(w, r.Body, tools.MaxBodyBytes)
	data, err := io.ReadAll(r.Body)
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return nil, laberr.New(413, "body_too_large", fmt.Sprintf("请求体超过上限 %d 字节（1 MiB）", tools.MaxBodyBytes))
		}
		return nil, laberr.BadRequest("read_body_failed", "读取请求体失败: "+err.Error())
	}
	return data, nil
}

func queryArgs(r *http.Request) map[string]any {
	out := map[string]any{}
	for k, vals := range r.URL.Query() {
		if len(vals) == 0 {
			continue
		}
		raw := vals[0]
		switch k {
		case "limit", "wait_ms", "since_seq":
			if n, err := strconv.Atoi(raw); err == nil {
				out[k] = n
				continue
			}
		case "validation_ok":
			if b, err := strconv.ParseBool(raw); err == nil {
				out[k] = b
				continue
			}
		}
		out[k] = raw
	}
	return out
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, err *laberr.Error) {
	payload := map[string]any{"code": err.Code, "message": err.Message}
	for k, v := range err.Extra {
		payload[k] = v
	}
	writeJSON(w, err.Status, map[string]any{"ok": false, "error": payload})
}

func sha256Hex(b []byte) string {
	return crypto.SHA256Hex(b)
}

func base64Std(b []byte) string {
	var buf bytes.Buffer
	enc := base64.NewEncoder(base64.StdEncoding, &buf)
	_, _ = enc.Write(b)
	_ = enc.Close()
	return buf.String()
}
