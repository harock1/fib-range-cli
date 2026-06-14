package main

import (
	"bytes"
	"math/big"
	"strings"
	"testing"
)

func TestFibRangeStopsAtLimit(t *testing.T) {
	got := FibRange(100, big.NewInt(50))
	want := []string{"0", "1", "1", "2", "3", "5", "8", "13", "21", "34"}
	if len(got) != len(want) {
		t.Fatalf("expected %d values, got %d", len(want), len(got))
	}
	for i := range want {
		if got[i].String() != want[i] {
			t.Fatalf("value %d: expected %s, got %s", i, want[i], got[i])
		}
	}
}

func TestFibRangeLargeValues(t *testing.T) {
	limit, _ := new(big.Int).SetString("1000000000000000000000000000000", 10)
	got := FibRange(200, limit)
	if len(got) < 100 {
		t.Fatalf("expected many values, got %d", len(got))
	}
	last := got[len(got)-1]
	if last.Cmp(limit) > 0 {
		t.Fatalf("last value %s exceeds limit %s", last, limit)
	}
}

func TestParseOptionsSample(t *testing.T) {
	opts, err := parseOptions([]string{"100", "--limit", "50"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if opts.terms != 100 {
		t.Fatalf("expected 100 terms, got %d", opts.terms)
	}
	if opts.limit.String() != "50" {
		t.Fatalf("expected limit 50, got %s", opts.limit)
	}
}

func TestRunCSV(t *testing.T) {
	var out bytes.Buffer
	code := run([]string{"5", "--limit", "10", "--csv"}, &out, strings.NewReader(""))
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	want := "index,value\n0,0\n1,1\n2,1\n3,2\n4,3\n"
	if out.String() != want {
		t.Fatalf("unexpected csv output: %q", out.String())
	}
}

func TestRunStdin(t *testing.T) {
	var out bytes.Buffer
	code := run([]string{"--stdin", "--limit", "8"}, &out, strings.NewReader("6\n"))
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	want := "0\n1\n1\n2\n3\n5\n"
	if out.String() != want {
		t.Fatalf("unexpected output: %q", out.String())
	}
}

func TestScanTermsRejectsBadInput(t *testing.T) {
	if _, err := scanTerms(strings.NewReader("-1\n")); err == nil {
		t.Fatal("expected error for negative term count")
	}
}
