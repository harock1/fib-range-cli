package main

import (
	"bufio"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math/big"
	"os"
	"strconv"
	"strings"
)

const usage = `Usage:
  fib [terms] [--limit max] [--csv] [--stdin]

Print Fibonacci values starting at 0. The optional positional argument
caps how many values are considered. --limit caps the value itself.

Examples:
  fib 100 --limit 50
  fib 20 --limit 1000 --csv
  printf '12\n' | fib --stdin --limit 500
`

var errHelp = errors.New("help requested")

type options struct {
	terms int
	limit *big.Int
	csv   bool
	stdin bool
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stdin))
}

func run(args []string, stdout io.Writer, stdin io.Reader) int {
	opts, err := parseOptions(args)
	if errors.Is(err, errHelp) {
		fmt.Fprint(stdout, usage)
		return 0
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "fib: %v\n", err)
		return 2
	}
	if opts.stdin {
		terms, err := scanTerms(stdin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "fib: %v\n", err)
			return 2
		}
		opts.terms = terms
	}
	values := FibRange(opts.terms, opts.limit)
	if opts.csv {
		if err := writeCSV(stdout, values); err != nil {
			fmt.Fprintf(os.Stderr, "fib: %v\n", err)
			return 1
		}
		return 0
	}
	for _, value := range values {
		fmt.Fprintln(stdout, value)
	}
	return 0
}

func parseOptions(args []string) (options, error) {
	opts := options{terms: 20, limit: big.NewInt(100)}
	seenTerms := false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-h" || arg == "--help":
			return opts, errHelp
		case arg == "--csv":
			opts.csv = true
		case arg == "--stdin":
			opts.stdin = true
		case arg == "--limit":
			if i+1 >= len(args) {
				return opts, errors.New("--limit needs a value")
			}
			i++
			limit, err := parseLimit(args[i])
			if err != nil {
				return opts, err
			}
			opts.limit = limit
		case strings.HasPrefix(arg, "--limit="):
			limit, err := parseLimit(strings.TrimPrefix(arg, "--limit="))
			if err != nil {
				return opts, err
			}
			opts.limit = limit
		case strings.HasPrefix(arg, "-"):
			return opts, fmt.Errorf("unknown flag %q", arg)
		default:
			if seenTerms {
				return opts, errors.New("only one term count is allowed")
			}
			terms, err := strconv.Atoi(arg)
			if err != nil || terms < 0 {
				return opts, errors.New("term count must be a non-negative integer")
			}
			opts.terms = terms
			seenTerms = true
		}
	}
	if opts.stdin && seenTerms {
		return opts, errors.New("use a term count or --stdin, not both")
	}
	return opts, nil
}

func parseLimit(raw string) (*big.Int, error) {
	limit, ok := new(big.Int).SetString(raw, 10)
	if !ok || limit.Sign() < 0 {
		return nil, errors.New("limit must be a non-negative integer")
	}
	return limit, nil
}

func scanTerms(r io.Reader) (int, error) {
	scanner := bufio.NewScanner(r)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return 0, err
		}
		return 0, errors.New("stdin is empty")
	}
	raw := strings.TrimSpace(scanner.Text())
	terms, err := strconv.Atoi(raw)
	if err != nil || terms < 0 {
		return 0, errors.New("stdin term count must be a non-negative integer")
	}
	return terms, nil
}

func writeCSV(w io.Writer, values []*big.Int) error {
	writer := csv.NewWriter(w)
	if err := writer.Write([]string{"index", "value"}); err != nil {
		return err
	}
	for i, value := range values {
		if err := writer.Write([]string{strconv.Itoa(i), value.String()}); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}
