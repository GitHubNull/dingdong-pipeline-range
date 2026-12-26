package cli

import (
	"reflect"
	"testing"
)

func TestIsCLIInvocation(t *testing.T) {
	if IsCLIInvocation(nil) {
		t.Fatal("empty args must be serve mode")
	}
	if IsCLIInvocation([]string{"--host", "127.0.0.1"}) {
		t.Fatal("server flag must be serve mode")
	}
	if IsCLIInvocation([]string{"--cli", "on"}) {
		t.Fatal("server cli flag must be serve mode")
	}
	for _, args := range [][]string{
		{"status"},
		{"--endpoint", "http://127.0.0.1:18090", "status"},
		{"-e", "http://127.0.0.1:18090", "status"},
		{"--pretty", "status"},
		{"--token", "abc", "status"},
		{"--token-file", "/tmp/token", "doctor"},
		{"--timeout-ms", "5000", "status"},
	} {
		if !IsCLIInvocation(args) {
			t.Errorf("IsCLIInvocation(%v) = false, want true", args)
		}
	}
}

func TestNormalizeArgs(t *testing.T) {
	cases := []struct {
		args []string
		want []string
	}{
		{[]string{"status", "--endpoint", "http://x"}, []string{"status", "--endpoint", "http://x"}},
		{[]string{"--endpoint", "http://x", "status"}, []string{"status", "--endpoint", "http://x"}},
		{[]string{"-e", "http://x", "--pretty", "status"}, []string{"status", "-e", "http://x", "--pretty"}},
		{[]string{"--token=abc", "doctor"}, []string{"doctor", "--token=abc"}},
		{[]string{"--endpoint", "http://x"}, []string{"--endpoint", "http://x"}},
		{[]string{"--host", "127.0.0.1"}, []string{"--host", "127.0.0.1"}},
	}
	for _, tc := range cases {
		if got := NormalizeArgs(tc.args); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("NormalizeArgs(%v)=%v, want %v", tc.args, got, tc.want)
		}
	}
}
