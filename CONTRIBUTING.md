# Contributing

Contributions are welcome! Here's how to help:

## Report Issues

Open a GitHub issue for bugs or feature requests.

## Submit PRs

1. Fork the repo
2. Create a branch: `git checkout -b feature/my-feature`
3. Make changes, run tests: `go test ./...`
4. Push and open a PR

## Code Style

- Follow standard Go formatting (`gofmt`)
- Keep it simple — no unnecessary abstractions
- Test coverage for new parsers or pricing logic

## Add a Model

Edit `internal/pricing/pricing.go` and add an entry to `priceTable` and `ModelFromString`.

## Add a Tool

1. Add a `Tool` constant in `pkg/types/types.go`
2. Add a log source in `internal/discover/discover.go`
3. Write a parser in `internal/parse/parse.go`
4. Register the parser in `parsers` map
5. Add it to `README.md` supported tools table