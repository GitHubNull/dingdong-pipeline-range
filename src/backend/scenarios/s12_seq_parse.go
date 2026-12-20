package scenarios

import (
	"encoding/json"
	"fmt"
	"strings"

	"dingdong-pipeline-range/backend/laberr"
)

// S12：序列与解析。验证 split/join/sort/batch 的序列折叠往返与
// json/xml/yaml/csv 解析节点的产物，以及 html 选择器提取素材。

// SeqSplitJoin 期望 JSON 数组正文：验证 split → （逐帧加工）→ join(array) 折叠往返。
// 原样回显数组与逐项摘要；元素仅接受字符串/数字/布尔。
func SeqSplitJoin(in *Input) (*Output, *laberr.Error) {
	var items []any
	if err := json.Unmarshal(in.Body, &items); err != nil {
		return failOut(400, "invalid_payload", "正文须为 JSON 数组（split/join 往返未生效）", string(in.Body))
	}
	for i, item := range items {
		switch item.(type) {
		case string, float64, bool:
		default:
			return failOut(400, "invalid_payload", fmt.Sprintf("第 %d 个元素类型不受支持（仅字符串/数字/布尔）", i), string(in.Body))
		}
	}
	val := okText(string(in.Body), "seq-split-join")
	val.BodySHA256 = sha256Sum(in.Body)
	val.Extra = map[string]any{"count": len(items)}
	return JSONOutput(200, map[string]any{
		"ok": true, "count": len(items), "items_sha256": sha256Sum(in.Body),
	}, val), nil
}

// ParseJSON 期望 {"token": "..."} 对象：验证 json extract（selector=token）。
func ParseJSON(in *Input) (*Output, *laberr.Error) {
	var body struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(in.Body, &body); err != nil || body.Token == "" {
		return failOut(400, "invalid_payload", "正文须为含非空 token 的 JSON 对象", string(in.Body))
	}
	val := okText(body.Token, "parse-json")
	val.Extra = map[string]any{"token": body.Token}
	return &Output{
		Status:     200,
		Headers:    map[string]string{"Content-Type": "application/json; charset=utf-8", "X-Expected-Token": body.Token},
		Body:       mustJSON(map[string]any{"ok": true, "token": body.Token}),
		Validation: val,
	}, nil
}

// ParseXML 期望 <user><name>..</name><tag>..</tag></user>：验证 xml toJson/fromJson。
func ParseXML(in *Input) (*Output, *laberr.Error) {
	text := strings.TrimSpace(string(in.Body))
	if !strings.HasPrefix(text, "<user") || !strings.HasSuffix(text, "</user>") {
		return failOut(400, "invalid_payload", "正文须为 <user>...</user> XML（fromJson 未生效）", text)
	}
	name := extractTag(text, "name")
	if name == "" {
		return failOut(400, "invalid_payload", "XML 缺少 <name> 子元素", text)
	}
	tags := extractAllTags(text, "tag")
	val := okText(text, "parse-xml")
	val.Extra = map[string]any{"name": name, "tag": tags}
	return JSONOutput(200, map[string]any{"ok": true, "user": map[string]any{"name": name, "tag": tags}}, val), nil
}

// ParseYAML 期望含 token: 键的 YAML 文档：验证 yaml toJson。
func ParseYAML(in *Input) (*Output, *laberr.Error) {
	text := string(in.Body)
	token := ""
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "token:") {
			token = strings.TrimSpace(strings.TrimPrefix(line, "token:"))
			token = strings.Trim(token, `"'`)
		}
	}
	if token == "" {
		return failOut(400, "invalid_payload", "YAML 文档须含非空 token: 键（yaml 节点未生效）", text)
	}
	val := okText(token, "parse-yaml")
	val.Extra = map[string]any{"token": token}
	return JSONOutput(200, map[string]any{"ok": true, "token": token}, val), nil
}

// ParseCSV 期望带 name,age 表头的 CSV：验证 csv parse 行数与字段。
func ParseCSV(in *Input) (*Output, *laberr.Error) {
	text := strings.TrimSpace(string(in.Body))
	lines := strings.Split(text, "\n")
	if len(lines) < 2 || strings.TrimSpace(lines[0]) != "name,age" {
		return failOut(400, "invalid_payload", "首行须为 name,age 表头", text)
	}
	names := make([]string, 0, len(lines)-1)
	for _, line := range lines[1:] {
		parts := strings.Split(line, ",")
		if len(parts) != 2 {
			return failOut(400, "invalid_payload", fmt.Sprintf("数据行 %q 须为两列", line), text)
		}
		names = append(names, parts[0])
	}
	val := okText(text, "parse-csv")
	val.Extra = map[string]any{"rows": len(names), "names": names}
	return JSONOutput(200, map[string]any{"ok": true, "rows": len(names), "names": names}, val), nil
}

// ParseHTML 返回确定性结构页面：html 选择器提取素材（li.item / a#link）。
func ParseHTML(in *Input) (*Output, *laberr.Error) {
	page := `<!doctype html><html><body>
<ul><li class="item" data-id="1">alpha</li><li class="item" data-id="2">beta</li><li class="item" data-id="3">gamma</li></ul>
<a id="link" href="https://example.test/next">next</a>
</body></html>`
	val := okText(page, "parse-html")
	val.BodySHA256 = sha256Sum([]byte(page))
	return &Output{
		Status:     200,
		Headers:    map[string]string{"Content-Type": "text/html; charset=utf-8"},
		Body:       []byte(page),
		Validation: val,
	}, nil
}

func extractTag(text, tag string) string {
	open := "<" + tag + ">"
	close := "</" + tag + ">"
	start := strings.Index(text, open)
	if start < 0 {
		return ""
	}
	start += len(open)
	end := strings.Index(text[start:], close)
	if end < 0 {
		return ""
	}
	return text[start : start+end]
}

func extractAllTags(text, tag string) []string {
	out := []string{}
	rest := text
	for {
		value := extractTag(rest, tag)
		if value == "" {
			return out
		}
		out = append(out, value)
		idx := strings.Index(rest, "</"+tag+">")
		if idx < 0 {
			return out
		}
		rest = rest[idx+len(tag)+3:]
	}
}

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}
