# Contributing

Contributions are welcome. Please open an issue to discuss significant changes before
sending a pull request.

## Development

```bash
go build ./...
go test ./...
go vet ./...
gofmt -l .
```

`gofmt -l .` must print nothing and `go vet ./...` must pass before a pull request.

## Structure

- `internal/sources` fetches subdomains from passive sources, one function per source.
- `internal/brute` holds the embedded wordlist and brute-force candidate generation.
- `internal/resolve` resolves names and detects wildcard records.
- `internal/enum` orchestrates discovery, resolution and filtering.

Add a passive source as a function in `internal/sources` and register it; the embedded
wordlist lives in `assets/wordlist.txt` and is compiled into `internal/brute/wordlist.go`.

## Scope

sprawl is for authorised security testing and research. Enumerate only domains you own or
are permitted to assess.
