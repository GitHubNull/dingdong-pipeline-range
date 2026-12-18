package cli

import (
	"encoding/json"
	"fmt"
	"io"
)

func printPretty(w io.Writer, cmd string, res map[string]any) {
	switch cmd {
	case "info":
		fmt.Fprintf(w, "服务: %v v%v\nBase URL: %v\nMCP URL: %v\n提示: %v\n\n场景列表:\n", res["name"], res["version"], res["base_url"], res["mcp_url"], res["notice"])
		if list, ok := res["scenarios"].([]any); ok {
			for _, item := range list {
				if m, ok := item.(map[string]any); ok {
					fmt.Fprintf(w, "  [%v] %v\n", m["id"], m["name"])
				}
			}
		}
	case "sample":
		if req, ok := res["request"].(map[string]any); ok {
			fmt.Fprintf(w, "样例场景: %v\n请求: %v %v\n明文: %v\n说明: %v\n", res["scenario"], req["method"], req["path"], res["plaintext"], res["notes"])
		}
	case "send":
		fmt.Fprintf(w, "状态码: %v | 记录 ID: %v | 耗时: %vms\n", res["status"], res["record_id"], res["duration_ms"])
	case "records":
		fmt.Fprintf(w, "记录数: %v | timed_out: %v\n", res["count"], res["timed_out"])
		if list, ok := res["records"].([]any); ok {
			for _, item := range list {
				if m, ok := item.(map[string]any); ok {
					val, _ := m["validation"].(map[string]any)
					fmt.Fprintf(w, "  %v [%v] %v %v -> %v | ok=%v | %v\n", m["id"], m["scenario"], m["method"], m["path"], m["status"], val["ok"], val["decrypted_text"])
				}
			}
		}
	case "record":
		val, _ := res["validation"].(map[string]any)
		fmt.Fprintf(w, "记录 %v: %v %v%v -> %v\n校验: ok=%v reason=%v\n解出明文: %v\n请求体 SHA256: %v\n响应体 SHA256: %v\n",
			res["id"], res["method"], res["path"], res["query"], res["status"], val["ok"], val["reason"], res["request_body_utf8"], res["body_sha256"], res["response_body_sha256"])
	case "records_reset":
		fmt.Fprintf(w, "已清空 %v 条记录\n", res["cleared"])
	case "logs":
		fmt.Fprintf(w, "日志数: %v | timed_out: %v\n", res["count"], res["timed_out"])
		if list, ok := res["logs"].([]any); ok {
			for _, item := range list {
				if m, ok := item.(map[string]any); ok {
					fmt.Fprintf(w, "  #%v [%v] %v (%v/%v) %v\n", m["seq"], m["level"], m["event"], m["scenario"], m["record_id"], m["message"])
				}
			}
		}
	default:
		b, _ := json.MarshalIndent(res, "", "  ")
		fmt.Fprintln(w, string(b))
	}
}
