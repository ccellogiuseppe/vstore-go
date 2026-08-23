# vstore-go

A small file-backed vector store for cosine similarity over short float vectors. It is intentionally dependency-free and keeps one JSON document per database.

## Quick start

Install from the module path:

```sh
go install github.com/ccellogiuseppe/vstore-go@latest
```

Create two vectors from webhook payload fingerprints:

```sh
echo '[1.0, 0.0, 0.0]' > retry.json
echo '[0.9, 0.1, 0.0]' > timeout.json
vstore put retry retry.json
vstore put timeout timeout.json
```

Query the nearest entries:

```sh
echo '[1.0, 0.0, 0.0]' > probe.json
vstore query probe.json -k 2
```

Sample output:

```text
1.000000	retry
0.993884	timeout
```

## Commands

| Command | Purpose |
| --- | --- |
| `vstore put <id> <vector.json>` | Add or replace one vector. |
| `vstore query <vector.json> [-k n]` | Return the top `n` cosine matches, default 5. |
| `vstore list` | Print stored identifiers in sorted order. |

The database defaults to `vstore.json`. Pass `--db <path>` before the command to use another file.

## Query behavior

Cosine scores are in `[-1, 1]`. Results are sorted by descending score, then by identifier when scores tie. A query skips stored vectors whose dimension differs from the query vector.

## Vector format

A vector file is a JSON array of finite numbers. Empty vectors, zero-norm vectors, and vectors longer than 4096 dimensions are rejected. Entries with a different dimension are skipped during query.

## Storage notes

The store is a single JSON object with an `entries` map. Writes go to a temporary file in the same directory and are renamed into place. This gives atomic replacement on POSIX filesystems but is not a multi-writer database.

## Exit status

The command exits 0 on success and 1 when parsing, storage, or validation fails.

## Development

```sh
go test ./...
go vet ./...
gofmt -l .
```

The implementation uses only the Go standard library. There is no network service and no external database.
