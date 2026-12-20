package scenarios

import "dingdong-pipeline-range/backend/crypto"

var catalog = []ScenarioMeta{
	{
		ID: "s1", Name: "响应头密钥 · AES-CBC 双轨核心闭环",
		Summary:      "请求使用固定 AES-128-CBC 密文，响应通过 X-Enc-Key / X-Enc-Iv 响应头下发密钥；验证展示链解密、未改包线上直通与拦截改包重加密。",
		Capabilities: []string{"aes-128-cbc", "base64", "extract(header)", "{{var}} 作 key/iv", "postReceive/preDisplay", "preSend 双向", "双轨字节一致"},
		Endpoints:    []EndpointMeta{{Method: "POST", Path: "/api/lab/secret/settlement", Description: "结算接口：请求/响应均为 base64(AES-128-CBC-PKCS7(JSON))"}},
		Params:       map[string]any{"algorithm": "aes-128-cbc", "key_hex": crypto.Key128Hex, "iv_hex": crypto.IV16Hex, "keyEncoding": "hex", "ivEncoding": "hex", "inputEncoding": "base64", "outputEncoding": "raw", "wrong_key_hex": crypto.WrongKeyHex, "wrong_iv_hex": crypto.WrongIVHex},
		Steps: []string{
			"请求展示链：postReceive 或 preDisplay 配 decrypt（aes-128-cbc，key/iv 填固定 hex，keyEncoding/ivEncoding=hex，inputEncoding=base64，outputEncoding=raw）。",
			"响应展示链：extract(header X-Enc-Key→k) + extract(header X-Enc-Iv→iv) → decrypt(key={{k}}, iv={{iv}}, hex)。",
			"改包闭环：拦截请求改 amount/note 放行，配请求 preSend encrypt（固定 key/iv，raw→base64）；拦截响应改 note 放行，配响应 preSend encrypt。",
		},
		Expected: []string{
			"历史/拦截详情显示请求与响应明文 JSON。",
			"未改包放行时检查台 body_sha256 与客户端发出的密文体摘要一致，响应线上字节逐字节直通。",
			"改包放行后检查台 validation.decrypted_text 显示修改后的明文；客户端收到编辑后的加密响应。",
			"直接发明文或关闭流水线时服务端返回 400（decrypt_failed）。",
		},
	},
	{
		ID: "s2", Name: "对称算法矩阵",
		Summary:      "覆盖 AES-128/192/256-CBC、AES-128/256-GCM、SM4-ECB/CBC 共 7 种对称算法及 base64/hex 载荷编码。",
		Capabilities: []string{"aes-128/192/256-cbc", "aes-128/256-gcm", "sm4-ecb/cbc", "PKCS7", "GCM 12B nonce+16B tag", "utf8/hex/base64 key"},
		Endpoints:    []EndpointMeta{{Method: "POST", Path: "/api/lab/cipher/{algorithm}", Description: "按路径算法与 enc=base64|hex 解密回显任意 UTF-8 文本", QueryParams: []string{"enc=base64|hex"}}},
		Params:       map[string]any{"algorithms": crypto.SymmetricAlgorithms, "key_128_utf8": crypto.Key128ASCII, "key_192_utf8": crypto.Key192ASCII, "key_256_utf8": crypto.Key256ASCII, "iv_utf8": crypto.IVASCII, "gcm_nonce": crypto.GCMNonce},
		Steps: []string{
			"对 7 种算法逐一配置请求展示 decrypt → 拦截改明文 → 请求 preSend encrypt → 响应展示 decrypt。",
			"GCM 算法使用 12 字节 nonce=nonce1234567，密文为 ciphertext‖16B tag；SM4-ECB 无需 IV。",
			"keyEncoding/ivEncoding 分别切换 utf8 / hex / base64 各验证一次。",
		},
		Expected: []string{"每个算法均回显修改后的 echo；错误算法或错误 IV 导致节点失败并 fail-open，服务端仍只收到原密文。"},
	},
	{
		ID: "s3", Name: "非对称信封（RSA / SM2）",
		Summary:      "覆盖 RSA PKCS#1 v1.5、OAEP-SHA1、OAEP-SHA256 与 SM2（c1c3c2 / c1c2c3）公钥加密、私钥解密的信封往返。",
		Capabilities: []string{"rsa-pkcs1", "rsa-oaep-sha1", "rsa-oaep-sha256", "sm2 c1c3c2/c1c2c3", "PEM/DER 密钥", "空明文拒绝"},
		Endpoints:    []EndpointMeta{{Method: "POST", Path: "/api/lab/envelope/{scheme}", Description: "scheme ∈ rsa-pkcs1|rsa-oaep-sha1|rsa-oaep-sha256|sm2；明文 JSON 含 nonce(≥8) 与 voucher", QueryParams: []string{"enc=base64|hex", "order=c1c3c2|c1c2c3"}}},
		Params:       map[string]any{"rsa_max_plaintext": map[string]int{"rsa-pkcs1": 245, "rsa-oaep-sha1": 214, "rsa-oaep-sha256": 190}, "sm2_max_plaintext": 1024, "sm2_public_hex": crypto.SM2PubHex, "sm2_private_hex": crypto.SM2PrivHex},
		Steps: []string{
			"用 meta 中公布的 RSA 公钥（PEM / DER-base64 / DER-hex）加密请求，私钥在展示链 decrypt 解出响应。",
			"SM2 分别用 hex 与 base64 公/私钥完成 c1c3c2 与 c1c2c3 两种顺序往返。",
			"拦截编辑清空明文触发 SM2 空明文报错，验证整图 fail-open。",
		},
		Expected: []string{"各变体往返成功；超长明文返回 400 plaintext_too_long；错误密文/填充返回 400 decrypt_failed。"},
	},
	{
		ID: "s4", Name: "摘要、二进制体与派生密钥",
		Summary:      "提供 4 算法 × 2 编码对照头、确定性二进制体与 SHA-256 派生 AES-256 密钥素材。",
		Capabilities: []string{"md5/sha1/sha256/sm3", "hex/base64 输出", "自哈希写回", "hash saveAs 派生 key", "二进制 raw body"},
		Endpoints: []EndpointMeta{
			{Method: "GET", Path: "/api/lab/digest/display", Description: "返回 digest-me-ok 及 8 个 X-Expected-* 对照摘要头"},
			{Method: "GET", Path: "/api/lab/binary", Description: "返回 i mod 256 确定性字节流（1–1048576 字节）", QueryParams: []string{"bytes=512"}},
			{Method: "GET", Path: "/api/lab/derived", Description: "响应头 X-Key-Seed 经 SHA-256 派生 AES-256-CBC key"},
		},
		Params: map[string]any{"digest_body": DigestDisplayBody, "derived_seed": crypto.DerivedSeed, "derived_iv_utf8": crypto.IVASCII},
		Steps: []string{
			"digest/display：响应展示图 hash(body，不填 saveAs，hex/base64)，对照历史摘要与 X-Expected-* 头。",
			"binary：响应展示图 hash(body, sha256, hex) 写回 body，与 X-Lab-Body-Sha256 对照，检查台确认线上二进制直通。",
			"derived：hash(header X-Key-Seed, sha256, hex, saveAs=k) → decrypt(aes-256-cbc, key={{k}}, keyEncoding=hex)。",
		},
		Expected: []string{"历史展示体变为摘要或派生解密明文，而客户端收到的线上响应字节始终保持原文。"},
	},
	{
		ID: "s5", Name: "编解码矩阵与钩子链顺序",
		Summary:      "覆盖 11 种编解码（含压缩二进制、非 BMP unicode、base64url 填充）及 postReceive → preDisplay 与图内拓扑顺序。",
		Capabilities: []string{"11 种 codec", "压缩二进制", "unicode 代理对", "postReceive→preDisplay", "钩子启用互斥与图内顺序"},
		Endpoints: []EndpointMeta{
			{Method: "POST", Path: "/api/lab/codec/{codec}", Description: "编解码 dd-codec:<codec>:<message> 并回显", QueryParams: []string{"pad=0|1"}},
			{Method: "POST", Path: "/api/lab/layered", Description: "三层封装 base64url(AES-128-CBC(base64(JSON)))"},
		},
		Params: map[string]any{"codecs": []string{"base64", "base64url", "hex", "url", "html", "unicode", "gzip", "zlib", "deflate", "brotli", "zstd"}, "key_hex": crypto.Key128Hex, "iv_hex": crypto.IV16Hex},
		Steps: []string{
			"端点 A：请求/响应展示链 decode 解码为明文；拦截改 message 后 preSend encode 重编码。",
			"端点 B：postReceive=decode(base64url) → preDisplay=decrypt(raw→raw) → decode(base64)；颠倒顺序验证失败放行。",
			"钩子启用互斥：同一钩子全局只能启用一张图；多层封装放进一张启用图的节点拓扑里（如需对比两图，停用其一或分属不同钩子）。",
		},
		Expected: []string{"11 种 codec 全部往返通过；端点 B 仅在正确钩子与拓扑顺序下解出明文。"},
	},
	{
		ID: "s6", Name: "字段定位与多载体载荷",
		Summary:      "验证 jsonPointer / formField / header / urlQuery 四类定位读写、传输头写保护与 #fragment 剥离语义。",
		Capabilities: []string{"jsonPointer", "formField", "header", "urlQuery", "Host 写保护", "fragment 顺序"},
		Endpoints: []EndpointMeta{
			{Method: "POST", Path: "/api/lab/locate/json", Description: "解密 auth.grant 字段"},
			{Method: "POST", Path: "/api/lab/locate/form", Description: "解密表单 grant 字段"},
			{Method: "POST", Path: "/api/lab/locate/header", Description: "X-Grant 头明文/密文回显", QueryParams: []string{"enc=plain|cipher"}},
			{Method: "POST", Path: "/api/lab/locate/query", Description: "token 查询参数明文/密文回显", QueryParams: []string{"enc=plain|cipher", "page"}},
		},
		Params: map[string]any{"algorithm": "aes-128-cbc", "key_hex": crypto.Key128Hex, "iv_hex": crypto.IV16Hex},
		Steps: []string{
			"json/form：展示链 decrypt 定位 auth.grant / grant；拦截改明文后 preSend encrypt 写回。",
			"header/query（重放通道）：preSend decrypt 密文头/token → enc=plain；或 preSend encrypt 明文头/token → enc=cipher。",
			"传输头保护：preSend 图尝试 encrypt 目标 header Host / Content-Length → 节点报错整图 fail-open。",
		},
		Expected: []string{"四类载体均正确解出/回写；urlQuery 改写后查询串仍位于 #fragment 之前；Host 未被篡改。"},
	},
	{
		ID: "s7", Name: "变量提取五来源与模板组合",
		Summary:      "extract 的 header/json/form/query/body 五种来源、正则第 1 捕获组、template 拼接碎片密钥并供下游 decrypt 使用。",
		Capabilities: []string{"extract 五来源", "regex 第 1 捕获组", "{{var}} 作 key", "template 碎片拼接", "同图变量共享"},
		Endpoints: []EndpointMeta{
			{Method: "POST", Path: "/api/lab/vars/json", Description: "从 JSON key 提取密钥解 cipher"},
			{Method: "POST", Path: "/api/lab/vars/form", Description: "从表单 key 提取密钥解 cipher"},
			{Method: "GET", Path: "/api/lab/vars/query", Description: "从 URL token 提取密钥解 body", QueryParams: []string{"token=0123456789abcdef"}},
			{Method: "POST", Path: "/api/lab/vars/body", Description: "正则从 body 提取 token 解 cipher"},
			{Method: "GET", Path: "/api/lab/vars/fragmented", Description: "两段响应头碎片经 template 拼成完整密钥"},
		},
		Params: map[string]any{"key_utf8": crypto.Key128ASCII, "iv_utf8": crypto.IVASCII, "regex_body": `"token":"([0-9a-f]+)"`, "regex_tag": `k=([0-9a-f]+)`, "template": "{{p1}}{{p2}}"},
		Steps: []string{
			"分别在响应展示链用 json / form / query / body 提取密钥，再 decrypt 目标字段或 body。",
			"fragmented：extract(header X-Key-Part→p1) + extract(header X-Key-Tag, regex=k=([0-9a-f]+)→p2) → template({{p1}}{{p2}}→key) → decrypt。",
		},
		Expected: []string{"五端点均展示对应明文（json-source-ok / form-source-ok / query-source-ok / body-source-ok / fragmented-key-ok）；未定义变量或错误正则整图 fail-open。"},
	},
	{
		ID: "s8", Name: "Go 脚本节点（自定义算法）",
		Summary:      "提供需自定义算法才能通过的签名、XOR 混淆与 setVars 联动端点，验证 goScript 读写与失败放行。",
		Capabilities: []string{"goScript 改 body", "goScript 改 headers", "setVars 下游联动", "脚本错误/超时 fail-open"},
		Endpoints: []EndpointMeta{
			{Method: "POST", Path: "/api/lab/custom/sign", Description: "校验 X-Custom-Sign: SIG:<reverse(hex(SHA-256(salt+raw_body)))>"},
			{Method: "POST", Path: "/api/lab/custom/obfuscate", Description: "hex(XOR(JSON, lab-xor-key-2026)) 双向混淆"},
			{Method: "POST", Path: "/api/lab/custom/setvar", Description: "goScript 解析 X-Custom-Token setVars 供下游解密"},
		},
		Params: map[string]any{"sign_salt": crypto.SignSalt, "xor_key": crypto.XORKey, "setvar_plaintext": "setvar-ok-8"},
		Steps: []string{
			"sign：preSend goScript 读原始 body 计算签名并写 Headers[\"X-Custom-Sign\"]；改 body 后签名失效返回 400。",
			"obfuscate：preSend 明文 JSON→XOR→hex；preDisplay hex→XOR→明文 JSON，拦截编辑后重新混淆。",
			"setvar：preDisplay goScript 解析 X-Custom-Token 并 setVars{key:...} → decrypt({{key}})。",
		},
		Expected: []string{"三个端点均通过校验；脚本报错/超时整图 fail-open，检查台确认原始字节未被半改。"},
	},
	{
		ID: "s9", Name: "失败路径与对照组",
		Summary:      "四个恒 200 的故障素材端点与明文对照端点，用于验证图级原子 fail-open、开关/禁用与方向不匹配不误伤。",
		Capabilities: []string{"fail-open", "坏 base64 / 错 key / 缺 key / 错 IV", "明文对照", "开关与方向"},
		Endpoints: []EndpointMeta{
			{Method: "GET", Path: "/api/lab/fail/bad-cipher", Description: "非法 base64 密文体"},
			{Method: "GET", Path: "/api/lab/fail/wrong-key", Description: "响应头下发错误 key"},
			{Method: "GET", Path: "/api/lab/fail/no-key", Description: "缺失 X-Enc-Key 头"},
			{Method: "GET", Path: "/api/lab/fail/wrong-iv", Description: "响应头下发全 0 错误 IV"},
			{Method: "POST", Path: "/api/lab/plain/json", Description: "普通明文 JSON/文本回显对照组"},
		},
		Params: map[string]any{"wrong_key_hex": crypto.WrongKeyHex, "wrong_iv_hex": crypto.WrongIVHex},
		Steps: []string{
			"对四个 fail 端点套用 S1 响应展示解密图，观察历史显示原始报文并原样放行。",
			"对 plain/json 配置全局关闭、单图禁用、节点禁用或 request 方向图，确认不阻断、不变成 500。",
		},
		Expected: []string{"失败图改动全部放弃，检查台记录与未配图逐字节一致；明文对照组在任何配置下均正常 200。"},
	},
	{
		ID: "s10", Name: "重放通道、重定向与 URL/头改写",
		Summary:      "验证重放内核 preSend 无条件执行、postReceive→preDisplay 响应链、重定向多跳记录及 whoami 头/查询观测。",
		Capabilities: []string{"重放 preSend", "重定向链", "whoami 全量头", "debug listenLive", "direction=both"},
		Endpoints: []EndpointMeta{
			{Method: "GET", Path: "/api/lab/whoami", Description: "任意方法：回显 method/path/query/host/全量小写头/body 摘要"},
			{Method: "GET", Path: "/api/lab/redirect", Description: "302 自跳转 hops 次后落到 to（每跳独立记录）", QueryParams: []string{"to=/api/lab/whoami", "hops=0–6"}},
		},
		Params: map[string]any{"max_hops": 6, "sample_to": "/api/lab/whoami"},
		Steps: []string{
			"重放 S1：编辑器填明文 JSON + preSend encrypt + 响应展示 decrypt，无需拦截即加密发出并解密展示。",
			"重放 redirect?to=/api/lab/whoami&hops=2：跟随 3 次跳转，检查台可见 4 条记录；preSend urlQuery 改写在跳转前生效。",
			"在 S1/S7 图中加 debug(listenLive=true, label=...) 与 direction=both，经代理产生真实流量观察调试事件。",
		},
		Expected: []string{"重放请求以密文到达且成功解密；重定向链记录完整；whoami 准确反映改写后的头与查询串。"},
	},
	{
		ID: "s11", Name: "分支路由与报文改写",
		Summary:      "switch 分支命中、change 改写头/正文/查询、textTemplate 渲染、range 数值映射、httpResponse 改写与 timeRange 时间窗口的服务端取证。",
		Capabilities: []string{"switch 端口路由", "change set/delete/move", "range 0..10→0..100", "textTemplate 落正文", "httpResponse 改写", "timeRange 窗口"},
		Endpoints: []EndpointMeta{
			{Method: "POST", Path: "/api/lab/flow/route", Description: "按 body.kind 返回服务端视角的分支端口（0/1/otherwise）"},
			{Method: "POST", Path: "/api/lab/flow/rewrite", Description: "全量回显收到的头/正文/查询串（change 改写取证）"},
			{Method: "POST", Path: "/api/lab/flow/template", Description: "正文须 dd-template: 前缀（textTemplate 验证）"},
			{Method: "POST", Path: "/api/lab/flow/range", Description: "正文须 0..100 数字（range 验证）"},
			{Method: "GET", Path: "/api/lab/flow/response", Description: "返回标记响应供 httpResponse 节点改写（X-Rewrite-Me: yes）"},
			{Method: "GET", Path: "/api/lab/flow/time-gate", Description: "返回服务器时间要素（weekday/hhmm）辅助构造 timeRange 窗口"},
		},
		Params: map[string]any{"template_prefix": "dd-template:", "range_min_in": 0, "range_max_in": 10, "range_min_out": 0, "range_max_out": 100},
		Steps: []string{
			"route：httpIn/change 不改时响应 port 随 kind 变化；switch 按 kind 分支 + change 把 body.kind 改成 a 后，响应 port=0。",
			"rewrite：change set 头 X-Dd-Mark、改 jsonPointer body.v=1、delete 查询参数；检查台与响应回显应一致体现改写。",
			"template：textTemplate 渲染 dd-template:{{var}} 落正文 → 200；未渲染（字面 {{var}}）→ 400。",
			"range：range 0..10→0..100 落正文；5 → 200（value=50），15 或未映射 → 400 out_of_range。",
			"response：httpResponse 节点改写状态码/头/正文，客户端应看到改写后响应，检查台保留原始标记响应。",
		},
		Expected: []string{"改写后的报文经流水线送达服务端并产生对应分支/内容取证；未启用节点时端点返回各自 400 标记错误。"},
	},
	{
		ID: "s12", Name: "序列与解析",
		Summary:      "split/join 序列折叠往返与 json/xml/yaml/csv 解析节点的服务端校验；html 选择器提取素材页。",
		Capabilities: []string{"split array→join array", "json extract(token)", "xml toJson/fromJson", "yaml toJson", "csv parse", "html 选择器提取"},
		Endpoints: []EndpointMeta{
			{Method: "POST", Path: "/api/lab/seq/split-join", Description: "JSON 数组往返校验（count + items_sha256）"},
			{Method: "POST", Path: "/api/lab/parse/json", Description: "须含非空 token 的 JSON 对象（X-Expected-Token 回传）"},
			{Method: "POST", Path: "/api/lab/parse/xml", Description: "须 <user><name>..</name><tag>..</tag></user> XML"},
			{Method: "POST", Path: "/api/lab/parse/yaml", Description: "须含非空 token: 键的 YAML 文档"},
			{Method: "POST", Path: "/api/lab/parse/csv", Description: "须 name,age 表头的 CSV"},
			{Method: "GET", Path: "/api/lab/parse/html", Description: "确定性页面（li.item / a#link）供 html 提取"},
		},
		Params: map[string]any{"sample_array": []string{"alpha", "beta"}, "sample_token": "tok-2026", "sample_csv": "name,age\\n叮咚,3\\n小明,5"},
		Steps: []string{
			"split(array) → function（逐帧加工）→ join(array)：服务端 count 与 items_sha256 反映加工后的数组。",
			"parse/json：json extract(selector=token) 取回响应 token 后可再发验证；直接发明文对象 → 200，缺 token → 400。",
			"parse/xml：fromJson 把 JSON 转成 <user> XML 发送 → 200 回显结构；toJson 对照历史。",
			"parse/yaml / parse/csv：按格式发送样例 → 200 回显；格式错误 → 400。",
			"parse/html：GET 页面后用 html 节点（selector=li.item all）提取列表，对照历史提取结果。",
		},
		Expected: []string{"序列折叠与解析产物与服务端校验一致；失败时 400 标记错误且原始字节经检查台确认未被半改。"},
	},
	{
		ID: "s13", Name: "函数、网络与本地 IO",
		Summary:      "function 加工标记、httpRequest 回调端口判定、exec 输出回写与 fileRead 素材往返；副作用节点边界验证。",
		Capabilities: []string{"function dd-fn: 标记", "httpRequest 2xx/非 2xx", "exec stdoutTo=body", "fileRead dd-file: 素材", "副作用节点边界"},
		Endpoints: []EndpointMeta{
			{Method: "POST", Path: "/api/lab/fn/echo", Description: "正文须 dd-fn: 前缀（function 验证）"},
			{Method: "GET", Path: "/api/lab/net/callback", Description: "按 code 查询参数返回状态码与 token=cb-<code>（httpRequest 目标）", QueryParams: []string{"code=200|201|404"}},
			{Method: "POST", Path: "/api/lab/exec/echo", Description: "须 X-Exec-Marker: dd-exec 头，回显 body_sha256（exec 验证）"},
			{Method: "POST", Path: "/api/lab/file/roundtrip", Description: "正文须 dd-file: 前缀（fileRead 素材验证）"},
		},
		Params: map[string]any{"fn_prefix": "dd-fn:", "callback_token_pattern": "cb-<code>", "exec_marker": "dd-exec", "file_prefix": "dd-file:", "sample_file_content": "dd-file:pipeline-io-ok"},
		Steps: []string{
			"fn/echo：function handle 给正文包 dd-fn: 前缀发送 → 200；未加工 → 400。",
			"net/callback：httpRequest url=…/net/callback?code=201 → 端口 0（2xx），saveAs=tok + extractPointer=token 得 cb-201；code=404 → 端口 1。",
			"exec/echo：exec /bin/cat（stdin=body、stdoutTo=body）+ change 加 X-Exec-Marker 头 → 200 且 body_sha256 与发送一致。",
			"file/roundtrip：先把 dd-file:pipeline-io-ok 写入固定临时文件（文档约定路径），fileRead 读入正文发送 → 200。",
		},
		Expected: []string{"四个端点均通过校验；未启用对应节点时返回 400 标记错误；副作用节点（exec/httpRequest/file）行为与本机证据一致。"},
	},
	{
		ID: "s14", Name: "混合信封与同端点对称→非对称",
		Summary:      "原生混合信封（AES 报文体 + RSA-OAEP 封装密钥头，响应以 JSON 信封携带 headers.x-wrapped-key 与 body_text）与同端点请求对称/响应非对称的双向混合场景。",
		Capabilities: []string{"混合信封 X-Wrapped-Key", "AES-128-CBC 报文 + RSA-OAEP 密钥", "同端点请求 AES/响应 RSA·SM2", "响应信封 headers.x-wrapped-key + body_text"},
		Endpoints: []EndpointMeta{
			{Method: "POST", Path: "/api/lab/hybrid/envelope", Description: "原生混合信封：请求头 X-Wrapped-Key=Base64(RSA-OAEP-SHA256(16B AES密钥))，请求体=Base64(AES-128-CBC(JSON))；响应为 JSON 信封（headers.x-wrapped-key + body_text）"},
			{Method: "POST", Path: "/api/lab/mixed/sym-asym", Description: "同端点双向不同流派：请求体=AES-128-CBC 固定密钥密文 JSON；响应按 scheme 用 RSA/SM2 公钥加密", QueryParams: []string{"scheme=rsa-pkcs1|rsa-oaep-sha1|rsa-oaep-sha256|sm2", "enc=base64|hex", "order=c1c3c2|c1c2c3"}},
		},
		Params: map[string]any{
			"hybrid_path": "/api/lab/hybrid/envelope", "hybrid_key_header": "X-Wrapped-Key",
			"hybrid_key_scheme": "rsa-oaep-sha256", "hybrid_cipher": "aes-128-cbc",
			"hybrid_fields": "headers.x-wrapped-key + body_text", "hybrid_format": "hybrid-envelope-v1",
			"mixed_path": "/api/lab/mixed/sym-asym", "mixed_request_alg": "aes-128-cbc",
			"mixed_resp_schemes": crypto.EnvelopeSchemes, "sample_nonce": "nonce-20261218", "sample_voucher": "V-8801",
		},
		Steps: []string{
			"混合信封展示：启用示例 9B（或等价 postReceive 链）：RSA-OAEP-SHA256 私钥解 JSON 字段 headers.x-wrapped-key → extract 取密钥 k → AES-128-CBC 解字段 body_text。",
			"混合信封发送：启用示例 9A（preSend + 请求）重放明文到 /api/lab/hybrid/envelope；或直接用本卡片混合信封样例发送，检查台 validation.decrypted_text 为请求明文，响应 headers.x-wrapped-key 可解出 0123456789abcdef。",
			"同端点混合：启用示例 5（preDisplay + 双向门卫）：请求分支 AES-128-CBC 固定密钥解请求体；响应分支 RSA-PKCS1 私钥解响应体；请求/响应 URL 同为 /api/lab/mixed/sym-asym。",
			"同端点矩阵：切换 scheme=rsa-pkcs1|rsa-oaep-sha1|rsa-oaep-sha256|sm2、enc=base64|hex、SM2 order=c1c3c2|c1c2c3，用对应私钥解响应 JSON（含 nonce/voucher 与双方算法标识）。",
		},
		Expected: []string{
			"混合信封合法请求 200：响应 JSON 含 format=hybrid-envelope-v1、headers.x-wrapped-key、body_text；响应密钥解封为 0123456789abcdef，body_text 解出回显 JSON；缺头/坏 Base64/错密文/非 JSON 分别返回 400 missing_wrapped_key/invalid_wrapped_key/unwrap_failed|invalid_key/decrypt_failed/invalid_payload。",
			"同端点合法请求 200：请求明文 JSON 含 nonce（≥8 字符）与 voucher；响应经 scheme 公钥加密后可用对应私钥解出双方算法标识与回显；默认 rsa-pkcs1+base64 与示例 5 直接配对。",
			"异常输入（未知 scheme、非法编码/顺序、空体或坏密文、非法明文、过长响应明文）返回结构化 4xx JSON，不出现 5xx；检查台 validation 记录解密文本与算法标识。",
		},
	},
}

func List() []ScenarioMeta {
	out := make([]ScenarioMeta, len(catalog))
	copy(out, catalog)
	return out
}

func Get(id string) (ScenarioMeta, bool) {
	for _, s := range catalog {
		if s.ID == id {
			return s, true
		}
	}
	return ScenarioMeta{}, false
}

func AllEndpoints() []EndpointMeta {
	var out []EndpointMeta
	for _, s := range catalog {
		out = append(out, s.Endpoints...)
	}
	return out
}
