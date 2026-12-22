# CLAUDE.md

Import @README.md

## Build & Test
```bash
make check              # deps download, gofmt -w (rewrites files), vet, lint, tests
go test ./...           # Run tests
go build .              # Build binary
```

## Project Notes
- GLEIF API integration for LEI lookups
- No authentication required for GLEIF public API
- Rate limiting handled internally
