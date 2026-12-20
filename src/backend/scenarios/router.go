package scenarios

import (
	"strings"
)

type route struct {
	method   string
	prefix   string
	exact    bool
	scenario string
	handler  Handler
}

var routes = []route{
	{method: "POST", prefix: "/api/lab/secret/settlement", exact: true, scenario: "s1", handler: Settlement},
	{method: "POST", prefix: "/api/lab/cipher/", scenario: "s2", handler: Cipher},
	{method: "POST", prefix: "/api/lab/envelope/", scenario: "s3", handler: Envelope},
	{method: "GET", prefix: "/api/lab/digest/display", exact: true, scenario: "s4", handler: DigestDisplay},
	{method: "GET", prefix: "/api/lab/binary", exact: true, scenario: "s4", handler: Binary},
	{method: "GET", prefix: "/api/lab/derived", exact: true, scenario: "s4", handler: Derived},
	{method: "POST", prefix: "/api/lab/codec/", scenario: "s5", handler: Codec},
	{method: "POST", prefix: "/api/lab/layered", exact: true, scenario: "s5", handler: Layered},
	{method: "POST", prefix: "/api/lab/locate/json", exact: true, scenario: "s6", handler: LocateJSON},
	{method: "POST", prefix: "/api/lab/locate/form", exact: true, scenario: "s6", handler: LocateForm},
	{method: "POST", prefix: "/api/lab/locate/header", exact: true, scenario: "s6", handler: LocateHeader},
	{method: "POST", prefix: "/api/lab/locate/query", exact: true, scenario: "s6", handler: LocateQuery},
	{method: "POST", prefix: "/api/lab/vars/json", exact: true, scenario: "s7", handler: VarsJSON},
	{method: "POST", prefix: "/api/lab/vars/form", exact: true, scenario: "s7", handler: VarsForm},
	{method: "GET", prefix: "/api/lab/vars/query", exact: true, scenario: "s7", handler: VarsQuery},
	{method: "POST", prefix: "/api/lab/vars/body", exact: true, scenario: "s7", handler: VarsBody},
	{method: "GET", prefix: "/api/lab/vars/fragmented", exact: true, scenario: "s7", handler: VarsFragmented},
	{method: "POST", prefix: "/api/lab/custom/sign", exact: true, scenario: "s8", handler: CustomSign},
	{method: "POST", prefix: "/api/lab/custom/obfuscate", exact: true, scenario: "s8", handler: CustomObfuscate},
	{method: "POST", prefix: "/api/lab/custom/setvar", exact: true, scenario: "s8", handler: CustomSetvar},
	{method: "GET", prefix: "/api/lab/fail/", scenario: "s9", handler: FailCase},
	{method: "POST", prefix: "/api/lab/plain/json", exact: true, scenario: "s9", handler: PlainJSON},
	{method: "*", prefix: "/api/lab/whoami", exact: true, scenario: "s10", handler: Whoami},
	{method: "GET", prefix: "/api/lab/redirect", exact: true, scenario: "s10", handler: Redirect},
	{method: "POST", prefix: "/api/lab/flow/route", exact: true, scenario: "s11", handler: FlowRoute},
	{method: "POST", prefix: "/api/lab/flow/rewrite", exact: true, scenario: "s11", handler: FlowRewrite},
	{method: "POST", prefix: "/api/lab/flow/template", exact: true, scenario: "s11", handler: FlowTemplate},
	{method: "POST", prefix: "/api/lab/flow/range", exact: true, scenario: "s11", handler: FlowRange},
	{method: "*", prefix: "/api/lab/flow/response", exact: true, scenario: "s11", handler: FlowResponse},
	{method: "GET", prefix: "/api/lab/flow/time-gate", exact: true, scenario: "s11", handler: FlowTimeGate},
	{method: "POST", prefix: "/api/lab/seq/split-join", exact: true, scenario: "s12", handler: SeqSplitJoin},
	{method: "POST", prefix: "/api/lab/parse/json", exact: true, scenario: "s12", handler: ParseJSON},
	{method: "POST", prefix: "/api/lab/parse/xml", exact: true, scenario: "s12", handler: ParseXML},
	{method: "POST", prefix: "/api/lab/parse/yaml", exact: true, scenario: "s12", handler: ParseYAML},
	{method: "POST", prefix: "/api/lab/parse/csv", exact: true, scenario: "s12", handler: ParseCSV},
	{method: "GET", prefix: "/api/lab/parse/html", exact: true, scenario: "s12", handler: ParseHTML},
	{method: "POST", prefix: "/api/lab/fn/echo", exact: true, scenario: "s13", handler: FnEcho},
	{method: "*", prefix: "/api/lab/net/callback", exact: true, scenario: "s13", handler: NetCallback},
	{method: "POST", prefix: "/api/lab/exec/echo", exact: true, scenario: "s13", handler: ExecEcho},
	{method: "POST", prefix: "/api/lab/file/roundtrip", exact: true, scenario: "s13", handler: FileRoundtrip},
	{method: "POST", prefix: "/api/lab/hybrid/envelope", exact: true, scenario: "s14", handler: HybridEnvelope},
	{method: "POST", prefix: "/api/lab/mixed/sym-asym", exact: true, scenario: "s14", handler: MixedSymAsym},
}

// Match resolves an inbound business request to its scenario and handler.
// Returns scenario="", handler=nil when no route matches.
func Match(method, path string) (string, Handler) {
	pathMatched := false
	for _, r := range routes {
		matched := false
		if r.exact {
			matched = path == r.prefix
		} else {
			matched = strings.HasPrefix(path, r.prefix) && len(path) > len(r.prefix)
		}
		if !matched {
			continue
		}
		pathMatched = true
		if r.method == "*" || r.method == method {
			return r.scenario, r.handler
		}
	}
	if pathMatched {
		return "", nil
	}
	return "", nil
}

func IsKnownBusinessPath(path string) bool {
	for _, r := range routes {
		if r.exact && path == r.prefix {
			return true
		}
		if !r.exact && strings.HasPrefix(path, r.prefix) && len(path) > len(r.prefix) {
			return true
		}
	}
	return false
}
