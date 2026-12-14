package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestParseOptionsRejectsBadLimits(t *testing.T) {
	cases := []string{"-1", "abc", ""}
	for _, raw := range cases {
		if _, err := parseOptions([]string{"--limit", raw}); err == nil {
			t.Fatalf("expected error for limit %q", raw)
		}
	}
}

func TestRunRejectsBadStdin(t *testing.T) {
	var out bytes.Buffer
	code := run([]string{"--stdin"}, &out, strings.NewReader("nope\n"))
	if code != 2 {
		t.Fatalf("expected exit code 2, got %d", code)
	}
}
