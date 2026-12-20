package scenarios

import (
	"fmt"
	"strconv"
	"strings"

	"dingdong-pipeline-range/backend/laberr"
)

// S13：函数、网络与本地 IO。function 自定义加工标记、httpRequest 回调目标、
// exec 输出回写与 fileRead/fileWrite 固定素材的验证端点。

// FnEcho 期望正文 dd-fn:<payload>：验证 function 节点加工（如包一层标记）。
func FnEcho(in *Input) (*Output, *laberr.Error) {
	text := string(in.Body)
	const prefix = "dd-fn:"
	if !strings.HasPrefix(text, prefix) {
		return failOut(400, "invalid_payload", "正文须以 dd-fn: 开头（function 节点未生效）", text)
	}
	payload := strings.TrimPrefix(text, prefix)
	val := okText(payload, "fn-echo")
	val.Extra = map[string]any{"payload": payload}
	return JSONOutput(200, map[string]any{"ok": true, "payload": payload}, val), nil
}

// NetCallback 是 httpRequest 节点的回调目标：按 code 查询参数返回状态码
// 与 JSON {"token": "cb-<code>", "code": <code>}，验证 2xx/非 2xx 端口与
// saveAs/extractPointer/statusSaveAs。
func NetCallback(in *Input) (*Output, *laberr.Error) {
	code := 200
	if raw := in.Query.Get("code"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 100 || parsed > 599 {
			return failOut(400, "invalid_code", "code 须为 100..599 的整数", raw)
		}
		code = parsed
	}
	token := fmt.Sprintf("cb-%d", code)
	val := okText(token, "net-callback")
	val.Extra = map[string]any{"code": code, "token": token}
	return JSONOutput(code, map[string]any{"token": token, "code": code}, val), nil
}

// ExecEcho 期望 X-Exec-Marker 头并回显正文 SHA-256：验证 exec 节点
// stdoutTo=body（如 exec /bin/cat）与 saveExitCodeAs 等变量写回。
func ExecEcho(in *Input) (*Output, *laberr.Error) {
	marker := in.Headers.Get("X-Exec-Marker")
	if marker != "dd-exec" {
		return failOut(400, "invalid_payload", "缺少 X-Exec-Marker: dd-exec 头（exec 节点未生效）", string(in.Body))
	}
	digest := sha256Sum(in.Body)
	val := okText(string(in.Body), "exec-echo")
	val.BodySHA256 = digest
	val.Extra = map[string]any{"marker": marker}
	return JSONOutput(200, map[string]any{"ok": true, "body_sha256": digest, "marker": marker}, val), nil
}

// FileRoundtrip 期望正文为 dd-file:<text>（fileRead 读出的素材内容）：
// 文档约定先把「素材内容」写入固定临时文件，再用 fileRead 读入正文发送。
func FileRoundtrip(in *Input) (*Output, *laberr.Error) {
	text := string(in.Body)
	const prefix = "dd-file:"
	if !strings.HasPrefix(text, prefix) {
		return failOut(400, "invalid_payload", "正文须以 dd-file: 开头（fileRead 未生效）", text)
	}
	content := strings.TrimPrefix(text, prefix)
	val := okText(content, "file-roundtrip")
	val.Extra = map[string]any{"content": content}
	return JSONOutput(200, map[string]any{"ok": true, "content": content}, val), nil
}
