# fib-range-cli

fib-range-cli prints Fibonacci numbers from 0 up to a value ceiling. It uses Go's math/big package, so the ceiling can be much larger than a machine integer. Output is plain values by default and CSV rows when you need an export.

## Quick start

Run the generator with a term budget and a value limit:

```sh
go run . 100 --limit 50
```

The command stops at the first value above 50:

```text
0
1
1
2
3
5
8
13
21
34
```

Install the CLI from source:

```sh
go install github.com/harock1/fib-range-cli@latest
```

## Options

| Argument or flag | Default | Meaning |
| --- | --- | --- |
| `terms` | `20` | Maximum number of values to consider |
| `--limit` | `100` | Largest value to print |
| `--csv` | off | Write `index,value` rows instead of one value per line |
| `--stdin` | off | Read the term count from the first line of stdin |

Examples:

```sh
go run . 20 --limit 1000
go run . 12 --limit 500 --csv
printf '12\n' | go run . --stdin --limit 500
```

## Output formats

Plain mode prints one decimal value per line. CSV mode writes a header and then one row per value:

```text
index,value
0,0
1,1
2,1
3,2
4,3
```

CSV output is written with `encoding/csv`, so values containing commas are quoted if the format is extended later.

## How it works

The range generator starts with 0 and 1. Each step appends the current value, computes the next pair, and checks the value ceiling before appending. A term count of zero produces no output. The `--stdin` path uses `bufio.Scanner` to read a single term count, which is handy for shell loops.

## Project layout

- `main.go` contains the CLI, input scanning, and CSV writer.
- `fib.go` contains the big-integer range generator.
- `fib_test.go` covers limits, CSV output, stdin mode, and invalid input.

## Development

Run the test suite and vet checks:

```sh
go test ./...
go vet ./...
```

The module has no external dependencies; the empty require block in `go.mod` is intentional.

## Limitations

The term count is a safety budget, not a promise to print that many values. Generation stops at the value ceiling first. Very large term counts can still allocate a large slice, so keep the count close to the number of values you actually need.
