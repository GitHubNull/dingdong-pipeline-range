package mcp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"dingdong-pipeline-range/backend/crypto"
	"dingdong-pipeline-range/backend/tools"
)

const ProtocolVersion = "2025-06-18"

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type Handler struct {
	Svc *tools.Service
}

func New(svc *tools.Service) *Handler {
	return &Handler{Svc: svc}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method == http.MethodOptions {
		w.Header().Set("Allow", "POST, OPTIONS")
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		writeRPC(w, http.StatusMethodNotAllowed, rpcResponse{
			JSONRPC: "2.0", ID: json.RawMessage("null"),
			Error: &rpcError{Code: -32000, Message: "MCP HTTP 端点仅支持 POST（Streamable HTTP JSON 模式）"},
		})
		return
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, 2<<20))
	if err != nil || len(bytes.TrimSpace(raw)) == 0 {
		writeRPC(w, http.StatusBadRequest, rpcResponse{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcError{Code: -32700, Message: "Parse error: 空请求体"}})
		return
	}
	if bytes.HasPrefix(bytes.TrimSpace(raw), []byte("[")) {
		writeRPC(w, http.StatusBadRequest, rpcResponse{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcError{Code: -32600, Message: "本期不支持批量 JSON-RPC 请求"}})
		return
	}
	var req rpcRequest
	if err := json.Unmarshal(raw, &req); err != nil || req.JSONRPC != "2.0" || req.Method == "" {
		writeRPC(w, http.StatusBadRequest, rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32600, Message: "Invalid Request: 需要 jsonrpc=2.0 与 method"}})
		return
	}
	if len(req.ID) == 0 || string(req.ID) == "null" {
		if strings.HasPrefix(req.Method, "notifications/") {
			w.WriteHeader(http.StatusAccepted)
			return
		}
	}
	resp := h.handle(r, req)
	if resp == nil {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	writeRPC(w, http.StatusOK, *resp)
}

func (h *Handler) handle(r *http.Request, req rpcRequest) *rpcResponse {
	id := req.ID
	if len(id) == 0 {
		id = json.RawMessage("null")
	}
	switch req.Method {
	case "initialize":
		var p struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(req.Params, &p)
		ver := ProtocolVersion
		if p.ProtocolVersion == "2024-11-05" || p.ProtocolVersion == "2025-03-26" {
			ver = p.ProtocolVersion
		}
		return &rpcResponse{JSONRPC: "2.0", ID: id, Result: map[string]any{
			"protocolVersion": ver,
			"capabilities":    map[string]any{"tools": map[string]any{"listChanged": false}},
			"serverInfo":      map[string]any{"name": crypto.Name + "-mcp", "version": crypto.Version},
			"instructions":    "叮咚流水线靶场本机调试工具：info 读场景密钥 → sample 取合法样例 → send 发请求（可经本机叮咚代理）→ records/record 看解出明文与字节摘要 → logs 查失败原因 → records_reset 归零。",
		}}
	case "ping":
		return &rpcResponse{JSONRPC: "2.0", ID: id, Result: map[string]any{}}
	case "tools/list":
		return &rpcResponse{JSONRPC: "2.0", ID: id, Result: map[string]any{"tools": h.Svc.Definitions()}}
	case "tools/call":
		var p struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil || p.Name == "" {
			return &rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: -32602, Message: "Invalid params: 需要 tools/call 的 name 与 arguments"}}
		}
		out, lerr := h.Svc.Call(r.Context(), p.Name, p.Arguments)
		if lerr != nil {
			errPayload := map[string]any{"error": map[string]any{"code": lerr.Code, "message": lerr.Message}}
			for k, v := range lerr.Extra {
				errPayload["error"].(map[string]any)[k] = v
			}
			b, _ := json.Marshal(errPayload)
			return &rpcResponse{JSONRPC: "2.0", ID: id, Result: map[string]any{
				"content": []map[string]any{{"type": "text", "text": string(b)}},
				"structuredContent": errPayload, "isError": true,
			}}
		}
		b, _ := json.Marshal(out)
		return &rpcResponse{JSONRPC: "2.0", ID: id, Result: map[string]any{
			"content": []map[string]any{{"type": "text", "text": string(b)}},
			"structuredContent": out, "isError": false,
		}}
	default:
		if strings.HasPrefix(req.Method, "notifications/") {
			return nil
		}
		return &rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: -32601, Message: fmt.Sprintf("Method not found: %s", req.Method)}}
	}
}

func writeRPC(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
