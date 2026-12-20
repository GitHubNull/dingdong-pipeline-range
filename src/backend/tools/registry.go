package tools

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"dingdong-pipeline-range/backend/crypto"
	"dingdong-pipeline-range/backend/laberr"
	"dingdong-pipeline-range/backend/scenarios"
	"dingdong-pipeline-range/backend/store"
)

const MaxBodyBytes = 1048576

type Tool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

type Service struct {
	BaseURL     string
	MCPURL      string
	Records     *store.RecordStore
	Logs        *store.LogStore
	LogCapacity int
	StartedAt   time.Time
}

var toolNames = []string{"info", "sample", "send", "records", "record", "records_reset", "logs"}

func Names() []string {
	out := make([]string, len(toolNames))
	copy(out, toolNames)
	return out
}

func objSchema(props map[string]any, required ...string) map[string]any {
	if required == nil {
		required = []string{}
	}
	return map[string]any{"type": "object", "properties": props, "required": required, "additionalProperties": false}
}

func strProp(desc string, enums ...string) map[string]any {
	m := map[string]any{"type": "string", "description": desc}
	if len(enums) > 0 {
		m["enum"] = enums
	}
	return m
}

func intProp(desc string, min, max int) map[string]any {
	return map[string]any{"type": "integer", "description": desc, "minimum": min, "maximum": max}
}

func (s *Service) Definitions() []Tool {
	strMap := map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string"}}
	return []Tool{
		{Name: "info", Description: "读取靶场服务信息、S1–S14 场景清单、公开测试密钥与限额（同 /api/lab/meta）", InputSchema: objSchema(map[string]any{"scenario": strProp("可选场景 ID 过滤，如 s1")})},
		{Name: "sample", Description: "为指定场景生成一份自洽的合法样例请求与期望断言（不发出请求）", InputSchema: objSchema(map[string]any{
			"scenario": strProp("场景 ID（s1–s14）"), "algorithm": strProp("算法/方案变体"), "encoding": strProp("载荷编码", "base64", "hex"),
			"order": strProp("SM2 密文顺序", "c1c3c2", "c1c2c3"), "variant": strProp("子端点/模式变体"), "codec": strProp("S5 编解码器"), "message": strProp("自定义样例消息"),
		}, "scenario")},
		{Name: "send", Description: "发送一条测试请求到靶场 /api/lab/*（可经本机回环代理）并取回响应与 record_id", InputSchema: objSchema(map[string]any{
			"method": strProp("HTTP 方法", "GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"), "path": strProp("必须以 /api/lab/ 开头的靶场路径"),
			"query": strMap, "headers": strMap, "body": strProp("请求体文本或 base64 字符串"), "body_encoding": strProp("body 编码", "text", "base64"),
			"proxy_url": strProp("可选本机回环代理，如 http://127.0.0.1:8080"), "follow_redirects": map[string]any{"type": "boolean", "description": "是否跟随重定向（最多 6 跳）"},
			"timeout_ms": intProp("超时毫秒数，默认 10000，最大 30000", 1, 30000),
		}, "method", "path")},
		{Name: "records", Description: "查看/过滤检查台请求记录列表，支持 since_id 增量与 wait_ms 长轮询", InputSchema: objSchema(map[string]any{
			"scenario": strProp("场景过滤"), "limit": intProp("返回条数，默认 20，最大 200", 1, 200), "since_id": strProp("仅返回该记录之后的新记录"),
			"validation_ok": map[string]any{"type": "boolean", "description": "按校验结论过滤"}, "wait_ms": intProp("无新数据时阻塞等待毫秒数（0–30000）", 0, 30000),
		})},
		{Name: "record", Description: "按记录 ID 查看单条完整详情（全量头、64KiB 体预览、解出明文与校验结论）", InputSchema: objSchema(map[string]any{"id": strProp("记录 ID，如 rec-000001")}, "id")},
		{Name: "records_reset", Description: "清空检查台全部请求记录（每次测试前归零）", InputSchema: objSchema(map[string]any{})},
		{Name: "logs", Description: "查看结构化运行日志（入站摘要、校验/解密失败原因、重置与工具调用审计），支持 wait_ms 长轮询", InputSchema: objSchema(map[string]any{
			"level": strProp("日志级别过滤", "debug", "info", "warn", "error"), "scenario": strProp("场景过滤"), "record_id": strProp("关联记录 ID"),
			"limit": intProp("返回条数，默认 50，最大 500", 1, 500), "since_seq": intProp("仅返回该 seq 之后的日志", 0, 1<<31-1), "wait_ms": intProp("无新日志时阻塞等待毫秒数（0–30000）", 0, 30000),
		})},
	}
}

func (s *Service) Call(ctx context.Context, name string, args map[string]any) (map[string]any, *laberr.Error) {
	if args == nil {
		args = map[string]any{}
	}
	start := time.Now()
	res, lerr := s.dispatch(ctx, name, args)
	s.audit(name, args, lerr, time.Since(start))
	return res, lerr
}

func (s *Service) dispatch(ctx context.Context, name string, args map[string]any) (map[string]any, *laberr.Error) {
	switch name {
	case "info":
		return s.toolInfo(args)
	case "sample":
		return s.toolSample(args)
	case "send":
		return s.toolSend(ctx, args)
	case "records":
		return s.toolRecords(args)
	case "record":
		return s.toolRecord(args)
	case "records_reset":
		return s.toolRecordsReset()
	case "logs":
		return s.toolLogs(args)
	default:
		return nil, laberr.New(404, "unknown_tool", fmt.Sprintf("未知工具 %q，可用工具：%s", name, strings.Join(toolNames, ", ")))
	}
}

func (s *Service) toolInfo(args map[string]any) (map[string]any, *laberr.Error) {
	list := scenarios.List()
	if id := strArg(args, "scenario"); id != "" {
		m, ok := scenarios.Get(id)
		if !ok {
			return nil, laberr.BadRequest("unknown_scenario", fmt.Sprintf("未知场景 %q", id))
		}
		list = []scenarios.ScenarioMeta{m}
	}
	return map[string]any{
		"name": crypto.Name, "version": crypto.Version, "base_url": s.BaseURL, "mcp_url": s.MCPURL,
		"notice":         "仅限本机测试；所有测试密钥公开；禁止公网暴露",
		"uptime_seconds": int(time.Since(s.StartedAt).Seconds()),
		"endpoints":      scenarios.AllEndpoints(),
		"scenarios":      list, "keys": crypto.PublicKeys(),
		"limits": map[string]any{
			"max_body_bytes": MaxBodyBytes, "record_capacity": s.Records.Capacity(), "log_capacity": s.LogCapacity,
			"default_send_timeout_ms": 10000, "max_send_timeout_ms": 30000, "max_redirect_hops": 6, "max_wait_ms": 30000,
		},
	}, nil
}

func (s *Service) toolSample(args map[string]any) (map[string]any, *laberr.Error) {
	id := strArg(args, "scenario")
	if id == "" {
		return nil, laberr.BadRequest("invalid_params", "缺少必填参数 scenario")
	}
	sample, lerr := scenarios.BuildSample(id, scenarios.SampleOptions{
		Algorithm: strArg(args, "algorithm"), Encoding: strArg(args, "encoding"), Order: strArg(args, "order"),
		Variant: strArg(args, "variant"), Codec: strArg(args, "codec"), Message: strArg(args, "message"),
	})
	if lerr != nil {
		return nil, lerr
	}
	b, _ := json.Marshal(sample)
	var out map[string]any
	_ = json.Unmarshal(b, &out)
	return out, nil
}

func (s *Service) toolRecords(args map[string]any) (map[string]any, *laberr.Error) {
	limit, lerr := boundedInt(args, "limit", 20, 1, 200)
	if lerr != nil {
		return nil, lerr
	}
	waitMs, lerr := boundedInt(args, "wait_ms", 0, 0, 30000)
	if lerr != nil {
		return nil, lerr
	}
	sinceID := strArg(args, "since_id")
	f := store.RecordFilter{Scenario: strArg(args, "scenario"), Limit: limit}
	if v, ok := args["validation_ok"].(bool); ok {
		f.ValidationOK = &v
	}
	var records []store.Record
	if sinceID != "" {
		for _, r := range s.Records.List(store.RecordFilter{Limit: 200}) {
			if r.ID == sinceID {
				f.SinceSeq = r.Seq
				break
			}
		}
	} else if waitMs > 0 {
		watermark := s.Records.CurrentSeq()
		if existing := s.Records.List(f); len(existing) > 0 {
			records = existing
		} else {
			f.SinceSeq = watermark
		}
	}
	if records == nil {
		records = s.Records.List(f)
	}
	if waitMs > 0 && len(records) == 0 {
		deadline := time.Now().Add(time.Duration(waitMs) * time.Millisecond)
		for {
			remaining := time.Until(deadline)
			if remaining <= 0 {
				break
			}
			waitChunk := int(remaining.Milliseconds())
			if waitChunk > 500 {
				waitChunk = 500
			}
			s.Records.Wait(s.Records.CurrentSeq(), waitChunk)
			records = s.Records.List(f)
			if len(records) > 0 {
				break
			}
		}
	}
	timedOut := waitMs > 0 && len(records) == 0
	if records == nil {
		records = []store.Record{}
	}
	for i := range records {
		records[i].RequestBodyB64 = ""
		records[i].ResponseBodyB64 = ""
		records[i].ResponsePreviewHex = ""
	}
	return map[string]any{"records": records, "count": len(records), "timed_out": timedOut, "latest_seq": s.Records.CurrentSeq()}, nil
}

func (s *Service) toolRecord(args map[string]any) (map[string]any, *laberr.Error) {
	id := strArg(args, "id")
	if id == "" {
		return nil, laberr.BadRequest("invalid_params", "缺少必填参数 id")
	}
	rec, ok := s.Records.Get(id)
	if !ok {
		return nil, laberr.New(404, "record_not_found", fmt.Sprintf("未找到记录 %q", id))
	}
	out := recordDetail(rec)
	return out, nil
}

func (s *Service) toolRecordsReset() (map[string]any, *laberr.Error) {
	cleared := s.Records.Reset()
	s.Logs.Add("info", "records_reset", "", "", fmt.Sprintf("清空检查台记录 %d 条", cleared), map[string]any{"cleared": cleared})
	return map[string]any{"ok": true, "cleared": cleared}, nil
}

func (s *Service) toolLogs(args map[string]any) (map[string]any, *laberr.Error) {
	limit, lerr := boundedInt(args, "limit", 50, 1, 500)
	if lerr != nil {
		return nil, lerr
	}
	waitMs, lerr := boundedInt(args, "wait_ms", 0, 0, 30000)
	if lerr != nil {
		return nil, lerr
	}
	sinceSeq := uint64(intArg(args, "since_seq", 0))
	f := store.LogFilter{
		Level: strArg(args, "level"), Scenario: strArg(args, "scenario"), RecordID: strArg(args, "record_id"),
		SinceSeq: sinceSeq, Limit: limit,
	}
	logs, latest := s.Logs.Query(f)
	if waitMs > 0 && len(logs) == 0 {
		deadline := time.Now().Add(time.Duration(waitMs) * time.Millisecond)
		for {
			remaining := time.Until(deadline)
			if remaining <= 0 {
				break
			}
			waitChunk := int(remaining.Milliseconds())
			if waitChunk > 500 {
				waitChunk = 500
			}
			s.Logs.Wait(s.Logs.CurrentSeq(), waitChunk)
			logs, latest = s.Logs.Query(f)
			if len(logs) > 0 {
				break
			}
		}
	}
	timedOut := waitMs > 0 && len(logs) == 0
	if logs == nil {
		logs = []store.LogEntry{}
	}
	return map[string]any{"logs": logs, "count": len(logs), "timed_out": timedOut, "latest_seq": latest}, nil
}

func recordDetail(rec store.Record) map[string]any {
	b, _ := json.Marshal(rec)
	var out map[string]any
	_ = json.Unmarshal(b, &out)
	out["request_body_utf8"] = previewUTF8(rec.RequestBodyB64)
	out["response_body_utf8"] = previewUTF8(rec.ResponseBodyB64)
	return out
}

func previewUTF8(b64 string) string {
	if b64 == "" {
		return ""
	}
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil || !utf8.Valid(raw) {
		return ""
	}
	if len(raw) > 4096 {
		return string(raw[:4096]) + "…(truncated)"
	}
	return string(raw)
}

func (s *Service) audit(tool string, args map[string]any, lerr *laberr.Error, dur time.Duration) {
	summary := map[string]any{"tool": tool, "duration_ms": dur.Milliseconds()}
	for _, k := range []string{"scenario", "method", "path", "id", "proxy_url", "wait_ms"} {
		if v, ok := args[k]; ok {
			summary[k] = v
		}
	}
	if lerr != nil {
		summary["ok"] = false
		summary["error_code"] = lerr.Code
		s.Logs.Add("warn", "tool_call", strArg(args, "scenario"), strArg(args, "id"), fmt.Sprintf("工具 %s 调用失败: %s", tool, lerr.Code), summary)
		return
	}
	summary["ok"] = true
	s.Logs.Add("info", "tool_call", strArg(args, "scenario"), strArg(args, "id"), fmt.Sprintf("工具 %s 调用成功", tool), summary)
}

func strArg(args map[string]any, key string) string {
	if v, ok := args[key].(string); ok {
		return v
	}
	return ""
}

func intArg(args map[string]any, key string, def int) int {
	switch v := args[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	case json.Number:
		n, err := v.Int64()
		if err == nil {
			return int(n)
		}
	}
	return def
}

func boundedInt(args map[string]any, key string, def, min, max int) (int, *laberr.Error) {
	if _, exists := args[key]; !exists || args[key] == nil {
		return def, nil
	}
	v := intArg(args, key, -1)
	if v < min || v > max {
		return 0, laberr.BadRequest("invalid_params", fmt.Sprintf("参数 %s 须在 %d–%d 之间", key, min, max))
	}
	return v, nil
}
