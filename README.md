# healthpoll-cli

Polls the HTTP health endpoints listed in an ini file and prints a compact
status table each round. One static binary, standard library only.

## Quick start

```
go build -o healthpoll .
./healthpoll endpoints.ini --interval 5s
```

Point it at a file like this:

```
[api]
url = http://127.0.0.1:8080/healthz
timeout = 1500ms

[edge]
url = http://127.0.0.1:9090/healthz
```

Clone it with `git clone https://github.com/usy-2009/healthpoll-cli` if you
want the source locally; `go build` works from any checkout.

## Options

| Flag | Default | Meaning |
| --- | --- | --- |
| `--interval` | `5s` | Pause between rounds; must be at least 1s |
| `--timeout` | `2s` | Per-request timeout used when a section has none |
| `--once` | `false` | Run a single round and exit |

Endpoint sections accept two keys: `url` (required) and `timeout` (optional,
Go duration). Lines starting with `#` or `;` are ignored, and an unknown key is
a configuration error rather than a silent skip.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Last round was fully healthy, or the run was interrupted cleanly |
| `1` | At least one endpoint was down in the last round |
| `2` | Bad flags or an unreadable endpoints file |

## Sample output

```
round 2024-05-06T09:12:44Z
ENDPOINT   STATUS   LATENCY   DETAIL
api        UP       11ms      http 200
edge       DOWN     2.001s    Get "http://127.0.0.1:9090/healthz": context deadline exceeded
1/2 healthy
```

Probes run concurrently, so one slow endpoint does not delay the others. Bodies
are drained up to 4 KiB and discarded; only the status code and latency matter.

## Tests

```
go test ./...
go vet ./...
```

MIT licensed.
