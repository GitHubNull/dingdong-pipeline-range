package scenarios

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"dingdong-pipeline-range/backend/laberr"
)

// S11：分支路由与报文改写。端点刻意只回显「服务端实际收到的东西」，
// 供 switch/change/range/textTemplate/httpIn/httpResponse/timeRange 节点经
// 叮咚流水线改写后由 records/检查台取证。

// FlowRoute 按 body 的 kind 字段给出「服务端视角的分支判定」。
// 验证方式：switch 分支 + change 改写 body 后，响应里的 port 应与命中分支一致。
func FlowRoute(in *Input) (*Output, *laberr.Error) {
	var body struct {
		Kind string `json:"kind"`
	}
	if err := json.Unmarshal(in.Body, &body); err != nil {
		return failOut(400, "invalid_payload", "body 须为 JSON 对象（含 kind 字段）", string(in.Body))
	}
	port := "otherwise"
	switch body.Kind {
	case "a":
		port = "0"
	case "b":
		port = "1"
	}
	val := okText(fmt.Sprintf("kind=%s port=%s", body.Kind, port), "flow-route")
	val.Extra = map[string]any{"kind": body.Kind, "port": port}
	return JSONOutput(200, map[string]any{"ok": true, "port": port, "received_kind": body.Kind}, val), nil
}

// FlowRewrite 全量回显收到的头/正文/查询串：验证 change 节点的
// set/delete/move（报文位置与变量写回线上报文）。
func FlowRewrite(in *Input) (*Output, *laberr.Error) {
	headers := map[string]string{}
	for name, values := range in.Headers {
		headers[strings.ToLower(name)] = strings.Join(values, ",")
	}
	query := map[string]string{}
	for key, values := range in.Query {
		query[key] = strings.Join(values, ",")
	}
	val := okText(fmt.Sprintf("headers=%d body=%dB", len(headers), len(in.Body)), "flow-rewrite")
	val.Extra = map[string]any{"headers": headers, "query": query}
	return JSONOutput(200, map[string]any{
		"ok": true, "headers": headers, "query": query,
		"body_text": string(in.Body), "host": in.Host,
	}, val), nil
}

// FlowTemplate 期望正文形如 dd-template:<value>：验证 textTemplate 输出落到正文。
func FlowTemplate(in *Input) (*Output, *laberr.Error) {
	text := string(in.Body)
	const prefix = "dd-template:"
	if !strings.HasPrefix(text, prefix) {
		return failOut(400, "invalid_payload", "正文须以 dd-template: 开头（textTemplate 节点未生效）", text)
	}
	value := strings.TrimPrefix(text, prefix)
	val := okText(value, "flow-template")
	val.Extra = map[string]any{"value": value}
	return JSONOutput(200, map[string]any{"ok": true, "value": value}, val), nil
}

// FlowRange 期望正文为 0..100 的数字：验证 range 节点（0..10 → 0..100 映射）。
func FlowRange(in *Input) (*Output, *laberr.Error) {
	text := strings.TrimSpace(string(in.Body))
	var value float64
	if err := json.Unmarshal([]byte(text), &value); err != nil {
		return failOut(400, "invalid_payload", "正文须为数字", text)
	}
	if value < 0 || value > 100 {
		return failOut(400, "out_of_range", fmt.Sprintf("数值 %v 超出 0..100（range 节点未映射）", value), text)
	}
	val := okText(text, "flow-range")
	val.Extra = map[string]any{"value": value}
	return JSONOutput(200, map[string]any{"ok": true, "in_range": true, "value": value}, val), nil
}

// FlowResponse 返回固定标记响应：验证 httpResponse 节点对状态码/头/正文的改写。
// 检查台记录的是服务端原始响应；客户端应看到改写后的版本。
func FlowResponse(in *Input) (*Output, *laberr.Error) {
	body := []byte("dd-response:" + time.Now().UTC().Format(time.RFC3339))
	val := okText(string(body), "flow-response")
	val.BodySHA256 = sha256Sum(body)
	return &Output{
		Status:     200,
		Headers:    map[string]string{"Content-Type": "text/plain; charset=utf-8", "X-Rewrite-Me": "yes"},
		Body:       body,
		Validation: val,
	}, nil
}

// FlowTimeGate 返回服务器当前时间要素：辅助构造 timeRange 窗口并验证分支命中。
func FlowTimeGate(in *Input) (*Output, *laberr.Error) {
	now := time.Now()
	weekday := int(now.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	hhmm := now.Format("15:04")
	val := okText(fmt.Sprintf("%s %s", now.Format("2006-01-02"), hhmm), "flow-time-gate")
	val.Extra = map[string]any{"weekday": weekday, "hhmm": hhmm}
	return JSONOutput(200, map[string]any{
		"ok": true, "now": now.Format(time.RFC3339), "weekday": weekday, "hhmm": hhmm,
	}, val), nil
}
