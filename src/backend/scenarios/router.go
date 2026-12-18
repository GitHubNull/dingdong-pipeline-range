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
