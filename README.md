# GhostOps

GhostOps is a Go command-line tool for analyzing application log files. It reads logs line by line, counts entries by severity and service, and groups incidents detected by predefined rules. It prints a terminal report and can also export the results as JSON.

## Quick start

Requires Go 1.23 or later.

```sh
git clone https://github.com/samanskh/ghostops.git
cd ghostops
go run . sample.log
go run . sample.log -o report.json
```

To build a binary, run `go build .` from the repository root.

```text
Usage: ghostops <log-file> [-o <report.json>]
```

The report is always printed on a successful run. Use `-o` to also write JSON to a file. Invalid usage exits with code 2. File and reporting failures exit with code 1.

## Example output

The included [sample log](sample.log) contains 6,000 lines. This excerpt shows the line totals and one incident group from the terminal report.

```text
Valid lines: 5532
Malformed lines: 468
```

```text
  DB_POOL_EXHAUSTED | auth-service | CRITICAL | entries: 52 | most common: FATAL
    2026-10-01T00:52:07Z to 2026-10-06T18:49:45Z
```

See the [full example JSON report](output.json). Its `IncidentStats` object is keyed by incident type and then by service.

## Input format

Each line starts with an RFC 3339 timestamp, a severity, and a service name, separated by spaces. The remainder of the line is the message.

```text
2026-10-02T12:20:47Z FATAL user-service Database connection pool exhausted and crashed system
```

- Supported levels are `INFO`, `WARN`, `ERROR`, and `FATAL`. The parser also accepts wrapped levels such as `**ERROR**` and reports them as their plain equivalents.
- Service names start with a lowercase letter, contain lowercase letters, digits, or hyphens, and end in `-service`. Messages must contain non-whitespace text.
- Malformed lines are counted and skipped. A line with multiple invalid fields increments each relevant field count.

## Incident detection

Each [rule](shared/shared.go) defines a minimum log level and a set of keywords. For example, a line at `ERROR` or `FATAL` matches `DB_POOL_EXHAUSTED` when its message contains the words `database`, `connection`, `pool`, and `exhausted`. Matching is case-insensitive, and punctuation such as commas or periods separates words. The first matching rule in the rule list wins.

Each incident group includes the rule's severity, the count of matching entries, the breakdown by log level, and the earliest and latest timestamps in UTC. If two log levels tie for most common in the terminal report, the higher level wins.

## Design and testing

The `read` package scans the file and passes each line to a `LineAnalyzer`. The `parser` validates the line, `analyze` updates the counters and incident groups, and the reporting packages render the result. GhostOps uses the Go standard library.

The scanner reads the file in one pass and keeps aggregate counts for services and incident groups in memory. The scanner buffer is capped at 10 MiB. A line that exceeds the scanner's limit stops the run with a read error.

```sh
go test ./...
go vet ./...
```

Originally built as a Go bootcamp project.
