# rescache

Directory backed cache for HTTP JSON responses. A request string is hashed
with SHA-256 and the body lands in `index.json` inside the cache directory.
Entries carry an expiry stamp and vanish once the TTL passes.

## Quick start

```sh
go build -o rescach .
printf '%s' '{"items":[{"id":7}]}' | ./rescach --dir /tmp/rescach --ttl 10m put "GET /v1/items?page=2"
./rescach --dir /tmp/rescach --ttl 10m get "GET /v1/items?page=2"
```

Build from a clone at `https://github.com/rishankov/rescache` if you
prefer working against the source tree.

## Flags

| flag | default | notes |
| --- | --- | --- |
| `--dir` | `cache` | directory holding `index.json`, created when missing |
| `--ttl` | `10m` | lifetime stamped on write, must be positive |

## Commands

| command | argument | behaviour |
| --- | --- | --- |
| `put` | request key | reads the body from stdin (4 MiB cap) and stores it |
| `get` | request key | prints the body, fails when expired or absent |
| `list` | none | tab separated digest, expiry, and key |
| `prune` | none | drops expired entries and prints the count |
| `purge` | none | empties the index |

## Sample run

```
$ ./rescach --dir /tmp/rescach --ttl 10m list
3f9a1c0d2b7e4411	2024-05-02T18:41:07Z	GET /v1/items?page=2
$ ./rescach --dir /tmp/rescach --ttl 10m get "GET /v1/items?page=2"
{"items":[{"id":7}]}
$ ./rescach --dir /tmp/rescach --ttl 10m get "GET /v1/missing"
rescach: cache: key not found
```

## Exit codes

`0` on success, `1` for flag, IO, or lookup failures.

## Tests

```sh
go test ./...
```
