# cronnext

`cronnext` computes the next run times for a five-field cron expression. The implementation is a small Go command that uses only the standard library and treats the supplied instant as exclusive: the first candidate is the next whole minute after `--from`.

The planner is intended for checking schedules before deployment, for generating sample run windows in tests, and for inspecting expressions that are hard to read by hand.

## Quick start

```sh
go build -o cronnext github.com/ya-starostin/cronnext
./cronnext '0,15,30,45 * * * *' --count 5
```

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `--count N` | `5` | Number of run times to print. Must be positive. |
| `--from RFC3339` | current time | Lower bound; the first result is strictly after this instant. |
| `--url URL` | unset | Fetch the expression text from an HTTP endpoint instead of a positional argument. |
| `--json` | off | Emit one JSON object with the expression, lower bound, and run times. |
| `--help` | off | Print usage and exit. |

Positional argument: one five-field expression in the order minute, hour, day of month, month, day of week. The parser accepts `*`, lists, ranges, and step values such as `*/15` or `1-5/2`.

Day-of-month and day-of-week follow the traditional OR rule when both fields are restricted.

## Sample input and output

```text
$ ./cronnext '0,15,30,45 * * * *' --count 5 --from 2024-01-01T00:07:00Z
2024-01-01 00:15:00 +0000
2024-01-01 00:30:00 +0000
2024-01-01 00:45:00 +0000
2024-01-01 01:00:00 +0000
2024-01-01 01:15:00 +0000
```

JSON output uses the same timestamps in RFC3339 form:

```sh
./cronnext '*/20 * * * *' --count 2 --json
```

## Exit codes

| Code | Condition |
| --- | --- |
| `0` | Run times printed or help displayed. |
| `1` | Expression, fetch, or schedule computation failed. |
| `2` | Invalid command-line arguments. |

## Tests

```sh
go test ./...
```

The tests cover list parsing, the day-of-month/day-of-week rule, and retrieval of an expression from a local HTTP test server.

## Limitations

Month and weekday names are not accepted; use numeric values. The search window is bounded to ten years, which is enough for ordinary schedules but rejects impossible dates such as 31 February.

## License

MIT. See `LICENSE`.
