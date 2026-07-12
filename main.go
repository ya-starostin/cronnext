package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

type options struct {
	expression string
	count      int
	from       time.Time
	url        string
	jsonOut    bool
}

var errHelp = fmt.Errorf("help requested")

const usageText = `usage: cronnext EXPR [--count N] [--from RFC3339] [--url URL] [--json]

EXPR is a five-field cron expression: minute hour day-of-month month day-of-week.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	opts, err := parseArgs(args)
	if err == errHelp {
		fmt.Fprint(stdout, usageText)
		return 0
	}
	if err != nil {
		fmt.Fprintln(stderr, "cronnext:", err)
		return 2
	}
	expr := opts.expression
	if opts.url != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		expr, err = fetchExpression(ctx, opts.url)
		if err != nil {
			fmt.Fprintln(stderr, "cronnext:", err)
			return 1
		}
	}
	sched, err := parseSchedule(expr)
	if err != nil {
		fmt.Fprintln(stderr, "cronnext:", err)
		return 1
	}
	runs, err := sched.nextRuns(opts.from, opts.count)
	if err != nil {
		fmt.Fprintln(stderr, "cronnext:", err)
		return 1
	}
	if opts.jsonOut {
		out := struct {
			Expression string   `json:"expression"`
			From       string   `json:"from"`
			Runs       []string `json:"runs"`
		}{Expression: expr, From: opts.from.Format(time.RFC3339)}
		for _, t := range runs {
			out.Runs = append(out.Runs, t.Format(time.RFC3339))
		}
		if err := json.NewEncoder(stdout).Encode(out); err != nil {
			fmt.Fprintln(stderr, "cronnext:", err)
			return 1
		}
		return 0
	}
	for _, t := range runs {
		fmt.Fprintln(stdout, t.Format("2006-01-02 15:04:05 -0700"))
	}
	return 0
}

func parseArgs(args []string) (options, error) {
	opts := options{count: 5, from: time.Now()}
	var expr []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--help" || a == "-h":
			return opts, errHelp
		case a == "--json":
			opts.jsonOut = true
		case a == "--count" || strings.HasPrefix(a, "--count="):
			val, next, err := flagValue(args, i, "--count")
			if err != nil {
				return opts, err
			}
			i = next
			n, err := strconv.Atoi(val)
			if err != nil || n <= 0 {
				return opts, fmt.Errorf("--count must be positive")
			}
			opts.count = n
		case a == "--from" || strings.HasPrefix(a, "--from="):
			val, next, err := flagValue(args, i, "--from")
			if err != nil {
				return opts, err
			}
			i = next
			t, err := time.Parse(time.RFC3339, val)
			if err != nil {
				return opts, fmt.Errorf("--from must be RFC3339: %w", err)
			}
			opts.from = t
		case a == "--url" || strings.HasPrefix(a, "--url="):
			val, next, err := flagValue(args, i, "--url")
			if err != nil {
				return opts, err
			}
			i = next
			opts.url = val
		case strings.HasPrefix(a, "-"):
			return opts, fmt.Errorf("unknown flag %s", a)
		default:
			expr = append(expr, a)
		}
	}
	if opts.url != "" {
		if len(expr) > 0 {
			return opts, fmt.Errorf("provide an expression or --url, not both")
		}
		return opts, nil
	}
	if len(expr) != 1 {
		return opts, fmt.Errorf("usage: cronnext EXPR [--count N] [--from RFC3339] [--url URL] [--json]")
	}
	opts.expression = expr[0]
	return opts, nil
}

func flagValue(args []string, i int, name string) (string, int, error) {
	a := args[i]
	if strings.HasPrefix(a, name+"=") {
		return strings.TrimPrefix(a, name+"="), i, nil
	}
	if i+1 >= len(args) {
		return "", i, fmt.Errorf("%s requires a value", name)
	}
	return args[i+1], i + 1, nil
}
