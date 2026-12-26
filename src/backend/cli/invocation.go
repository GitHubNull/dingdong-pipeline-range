package cli

import "strings"

// IsCLIInvocation reports whether args should be handled by the CLI client.
func IsCLIInvocation(args []string) bool {
	if len(args) == 0 {
		return false
	}
	first := args[0]
	if isKnownCommand(first) {
		return true
	}
	return isCLIGlobalFlagToken(first)
}

func isKnownCommand(cmd string) bool {
	switch cmd {
	case "info", "sample", "send", "records", "record", "records_reset", "logs",
		"status", "invoke", "token", "doctor", "help":
		return true
	}
	return false
}

func isCLIGlobalFlagToken(arg string) bool {
	if len(arg) < 2 || arg[0] != '-' {
		return false
	}
	name := strings.TrimLeft(arg, "-")
	if idx := strings.IndexByte(name, '='); idx >= 0 {
		name = name[:idx]
	}
	switch name {
	case "endpoint", "e", "token", "token-file", "pretty", "timeout-ms":
		return true
	}
	return false
}

func flagTakesValue(name string) bool {
	return name != "pretty"
}

// NormalizeArgs moves leading CLI global flags after the subcommand so that
// both `range --endpoint URL status` and `range status --endpoint URL` work.
func NormalizeArgs(args []string) []string {
	if len(args) == 0 || isKnownCommand(args[0]) {
		return args
	}
	var prefix []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			return args
		}
		if isKnownCommand(arg) {
			out := make([]string, 0, len(args))
			out = append(out, arg)
			out = append(out, prefix...)
			out = append(out, args[i+1:]...)
			return out
		}
		if !isCLIGlobalFlagToken(arg) {
			return args
		}
		name := strings.TrimLeft(arg, "-")
		hasEq := false
		if idx := strings.IndexByte(name, '='); idx >= 0 {
			name = name[:idx]
			hasEq = true
		}
		prefix = append(prefix, arg)
		if !hasEq && flagTakesValue(name) {
			if i+1 >= len(args) {
				return args
			}
			prefix = append(prefix, args[i+1])
			i++
		}
	}
	return args
}
