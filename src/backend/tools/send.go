package tools

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"dingdong-pipeline-range/backend/laberr"
)

type hopInfo struct {
	Status   int    `json:"status"`
	Location string `json:"location"`
}

func validateLabPath(rawPath string) (*laberr.Error) {
	if rawPath == "" || !strings.HasPrefix(rawPath, "/api/lab/") || strings.HasPrefix(rawPath, "//") {
		return laberr.BadRequest("forbidden_path", "path 必须以 /api/lab/ 开头，禁止任意 URL 或路径")
	}
	if strings.ContainsAny(rawPath, "\r\n\\") || strings.Contains(rawPath, "://") {
		return laberr.BadRequest("forbidden_path", "path 含非法字符或协议前缀")
	}
	ref, err := url.Parse(rawPath)
	if err != nil || ref.IsAbs() || ref.Host != "" || ref.User != nil {
		return laberr.BadRequest("forbidden_path", "path 必须是站内相对路径，禁止携带 scheme/host/userinfo")
	}
	cleaned := path.Clean(ref.Path)
	if !strings.HasPrefix(cleaned, "/api/lab/") {
		return laberr.BadRequest("forbidden_path", "path 不允许通过 .. 跳出 /api/lab/")
	}
	return nil
}

func parseLoopbackProxy(raw string) (*url.URL, *laberr.Error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, laberr.BadRequest("invalid_proxy", "proxy_url 必须是合法的 http/https 回环地址")
	}
	if !isLoopbackHost(u.Hostname()) {
		return nil, laberr.BadRequest("forbidden_proxy", "proxy_url 仅允许本机回环地址（127.0.0.1 / localhost / ::1）")
	}
	return u, nil
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func (s *Service) toolSend(ctx context.Context, args map[string]any) (map[string]any, *laberr.Error) {
	method := strings.ToUpper(strings.TrimSpace(strArg(args, "method")))
	if method == "" {
		method = "GET"
	}
	rawPath := strArg(args, "path")
	if lerr := validateLabPath(rawPath); lerr != nil {
		return nil, lerr
	}
	timeoutMs, lerr := boundedInt(args, "timeout_ms", 10000, 1, 30000)
	if lerr != nil {
		return nil, lerr
	}
	proxyURL, lerr := parseLoopbackProxy(strArg(args, "proxy_url"))
	if lerr != nil {
		return nil, lerr
	}
	bodyEnc := strArg(args, "body_encoding")
	if bodyEnc == "" {
		bodyEnc = "text"
	}
	var bodyBytes []byte
	if rawBody := strArg(args, "body"); rawBody != "" {
		switch bodyEnc {
		case "text", "utf8":
			bodyBytes = []byte(rawBody)
			bodyEnc = "text"
		case "base64":
			b, err := base64.StdEncoding.DecodeString(rawBody)
			if err != nil {
				return nil, laberr.BadRequest("invalid_body_encoding", "body_encoding=base64 时 body 不是合法 base64")
			}
			bodyBytes = b
		default:
			return nil, laberr.BadRequest("invalid_body_encoding", "body_encoding 仅支持 text 或 base64")
		}
	}
	if len(bodyBytes) > MaxBodyBytes {
		return nil, laberr.New(413, "body_too_large", fmt.Sprintf("请求体超过上限 %d 字节", MaxBodyBytes))
	}

	u, err := url.Parse(s.BaseURL)
	if err != nil {
		return nil, laberr.New(500, "internal_error", "无效的服务地址")
	}
	ref, err := url.Parse(rawPath)
	if err != nil {
		return nil, laberr.BadRequest("forbidden_path", "path 解析失败: "+err.Error())
	}
	u.Path = ref.Path
	q := ref.Query()
	if qm, ok := args["query"].(map[string]any); ok {
		for k, v := range qm {
			if sv, ok := v.(string); ok {
				q.Set(k, sv)
			}
		}
	}
	u.RawQuery = q.Encode()

	transport := &http.Transport{
		Proxy: nil, DialContext: (&net.Dialer{Timeout: 5 * time.Second}).DialContext,
		MaxIdleConns: 16, IdleConnTimeout: 30 * time.Second,
	}
	if proxyURL != nil {
		transport.Proxy = http.ProxyURL(proxyURL)
	}
	follow := false
	if v, ok := args["follow_redirects"].(bool); ok {
		follow = v
	}
	hops := make([]hopInfo, 0, 4)
	client := &http.Client{
		Transport: transport, Timeout: time.Duration(timeoutMs) * time.Millisecond,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if !follow {
				return http.ErrUseLastResponse
			}
			if len(via) >= 6 {
				return laberr.BadRequest("too_many_redirects", "重定向超过 6 跳上限")
			}
			if !isLoopbackHost(req.URL.Hostname()) || validateLabPath(req.URL.Path) != nil {
				return laberr.BadRequest("forbidden_redirect", "重定向目标必须仍指向本机靶场 /api/lab/*")
			}
			prevStatus := 0
			if req.Response != nil {
				prevStatus = req.Response.StatusCode
			}
			hops = append(hops, hopInfo{Status: prevStatus, Location: req.URL.String()})
			return nil
		},
	}

	var reader io.Reader
	if len(bodyBytes) > 0 {
		reader = bytes.NewReader(bodyBytes)
	}
	req, err := http.NewRequestWithContext(ctx, method, u.String(), reader)
	if err != nil {
		return nil, laberr.BadRequest("invalid_request", err.Error())
	}
	if hm, ok := args["headers"].(map[string]any); ok {
		for k, v := range hm {
			if sv, ok := v.(string); ok {
				if strings.ContainsAny(k, "\r\n:") || strings.ContainsAny(sv, "\r\n") {
					return nil, laberr.BadRequest("invalid_header", "请求头含非法换行或冒号")
				}
				req.Header.Set(k, sv)
			}
		}
	}

	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		if lerr, ok := err.(*laberr.Error); ok {
			return nil, lerr
		}
		if ue, ok := err.(*url.Error); ok {
			if le, ok := ue.Err.(*laberr.Error); ok {
				return nil, le
			}
		}
		return nil, laberr.New(502, "send_failed", "请求发送失败: "+err.Error())
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, laberr.New(502, "send_failed", "读取响应失败: "+err.Error())
	}
	headers := map[string]string{}
	for k, vals := range resp.Header {
		headers[k] = strings.Join(vals, ", ")
	}
	outBody := string(respBody)
	outEnc := "text"
	if !isMostlyText(respBody, headers["Content-Type"]) {
		outBody = base64.StdEncoding.EncodeToString(respBody)
		outEnc = "base64"
	}
	return map[string]any{
		"status": resp.StatusCode, "headers": headers, "body": outBody, "body_encoding": outEnc,
		"record_id": resp.Header.Get("X-Lab-Record-Id"), "duration_ms": time.Since(start).Milliseconds(), "hops": hops,
	}, nil
}

func isMostlyText(data []byte, contentType string) bool {
	ct := strings.ToLower(contentType)
	if strings.HasPrefix(ct, "text/") || strings.Contains(ct, "json") || strings.Contains(ct, "xml") || strings.Contains(ct, "x-www-form-urlencoded") {
		return true
	}
	if strings.HasPrefix(ct, "application/octet-stream") {
		return false
	}
	for i := 0; i < len(data) && i < 512; i++ {
		if data[i] == 0 {
			return false
		}
	}
	return true
}
