package control

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"dingdong-pipeline-range/backend/crypto"
	"dingdong-pipeline-range/backend/tools"
)

const maxInvokeBodyBytes = 2 << 20

// Handler returns the protected `/cli/v1/*` handler (status + invoke).
func (s *Service) Handler() http.Handler {
	return s.Protect(http.HandlerFunc(s.serveCLI))
}

func (s *Service) serveCLI(w http.ResponseWriter, r *http.Request) {
	st := stateFrom(r.Context())
	switch r.URL.Path {
	case "/cli/v1/status":
		if r.Method != http.MethodGet {
			s.fail(w, st, http.StatusMethodNotAllowed, "method_not_allowed", "GET /cli/v1/status 仅支持 GET")
			return
		}
		if st != nil {
			st.command = "status"
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ok": true,
			"result": map[string]any{
				"name":       crypto.Name,
				"version":    crypto.Version,
				"profile":    s.profile,
				"cliEnabled": true,
				"commands":   tools.Names(),
			},
		})
	case "/cli/v1/invoke":
		s.handleInvoke(w, r, st)
	default:
		s.fail(w, st, http.StatusNotFound, "not_found", "未知的 CLI 控制面端点")
	}
}

func (s *Service) handleInvoke(w http.ResponseWriter, r *http.Request, st *auditState) {
	if r.Method != http.MethodPost {
		s.fail(w, st, http.StatusMethodNotAllowed, "method_not_allowed", "POST /cli/v1/invoke 仅支持 POST")
		return
	}
	if r.Body == nil {
		s.fail(w, st, http.StatusBadRequest, "bad_request", "请求体不能为空")
		return
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxInvokeBodyBytes))
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			s.fail(w, st, http.StatusBadRequest, "bad_request", fmt.Sprintf("请求体超过上限 %d 字节", maxInvokeBodyBytes))
			return
		}
		s.fail(w, st, http.StatusBadRequest, "bad_request", "读取请求体失败: "+err.Error())
		return
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		s.fail(w, st, http.StatusBadRequest, "bad_request", "请求体不能为空，需要 {command,args}")
		return
	}
	var req struct {
		Command string          `json:"command"`
		Args    json.RawMessage `json:"args"`
	}
	if err := json.Unmarshal(raw, &req); err != nil {
		s.fail(w, st, http.StatusBadRequest, "bad_request", "请求体须为 JSON 对象 {command,args}: "+err.Error())
		return
	}
	req.Command = strings.TrimSpace(req.Command)
	if req.Command == "" {
		s.fail(w, st, http.StatusBadRequest, "bad_request", "缺少必填字段 command")
		return
	}
	if st != nil {
		st.command = req.Command
	}
	if !isKnownCommand(req.Command) {
		s.fail(w, st, http.StatusNotFound, "unknown_command",
			fmt.Sprintf("未知命令 %q，可用命令：%s", req.Command, strings.Join(tools.Names(), ", ")))
		return
	}

	args := map[string]any{}
	if trimmed := bytes.TrimSpace(req.Args); len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("null")) {
		if err := json.Unmarshal(trimmed, &args); err != nil {
			s.fail(w, st, http.StatusBadRequest, "bad_request", "args 须为 JSON 对象: "+err.Error())
			return
		}
		if args == nil {
			args = map[string]any{}
		}
	}

	out, lerr := s.tools.Call(r.Context(), req.Command, args)
	if lerr != nil {
		status := http.StatusUnprocessableEntity
		code := "command_failed"
		if lerr.Status == http.StatusBadRequest || lerr.Status == http.StatusUnprocessableEntity {
			status = http.StatusBadRequest
			code = "bad_request"
		}
		s.fail(w, st, status, code, lerr.Message)
		return
	}
	if out == nil {
		out = map[string]any{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "result": out})
}

func (s *Service) fail(w http.ResponseWriter, st *auditState, status int, code, message string) {
	if st != nil {
		st.errCode = code
	}
	writeControlError(w, status, code, message)
}

func isKnownCommand(name string) bool {
	for _, n := range tools.Names() {
		if n == name {
			return true
		}
	}
	return false
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

type controlErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type controlErrorEnvelope struct {
	OK    bool             `json:"ok"`
	Error controlErrorBody `json:"error"`
}

func writeControlError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, controlErrorEnvelope{
		OK:    false,
		Error: controlErrorBody{Code: code, Message: message},
	})
}
