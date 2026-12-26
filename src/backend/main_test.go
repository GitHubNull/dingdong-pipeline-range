package main

import "testing"

func TestIsServeInvocation(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want bool
	}{
		{"no args", nil, true},
		{"serve", []string{"serve", "--port", "18090"}, true},
		{"server flags", []string{"--host", "127.0.0.1", "--port", "18090"}, true},
		{"server cli flags", []string{"--cli", "on", "--cli-remote"}, true},
		{"subcommand", []string{"status"}, false},
		{"subcommand with flags", []string{"status", "--endpoint", "http://127.0.0.1:18090"}, false},
		{"leading endpoint", []string{"--endpoint", "http://127.0.0.1:18090", "status"}, false},
		{"leading short endpoint", []string{"-e", "http://127.0.0.1:18090", "status"}, false},
		{"leading pretty", []string{"--pretty", "status"}, false},
		{"leading token", []string{"--token", "abc", "status"}, false},
		{"leading token-file", []string{"--token-file", "/tmp/t", "doctor"}, false},
		{"leading timeout", []string{"--timeout-ms", "5000", "status"}, false},
	}
	for _, tc := range cases {
		if got := isServeInvocation(tc.args); got != tc.want {
			t.Errorf("%s: isServeInvocation(%v)=%v, want %v", tc.name, tc.args, got, tc.want)
		}
	}
}
