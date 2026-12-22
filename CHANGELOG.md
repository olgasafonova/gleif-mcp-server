# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Changed
- The server instructions list all 12 tools. `batch_lei_lookup`, `get_reporting_exceptions`, `get_lei_issuer` and `list_lei_issuers` were missing from the quick reference.
- `list_lei_issuers` description no longer promises "all issuers". It states the `limit` default of 100, the `truncated` flag, and the fields GLEIF's issuer list carries (ID, LEI, name, website).

### Fixed
- All 12 tools now send `openWorldHint: true` explicitly. The 0.7.0 entry listed OpenWorldHint, but `buildTool` never emitted it. A new test asserts the annotations clients receive from `tools/list`.

## [1.0.0] - 2026-11-14

The first major version. The tool set is unchanged at 12 tools, but three changes break existing callers, so under Article XIV of CONSTITUTION.md this cannot ship as a minor release.

### Upgrade notes (breaking)
- `search_by_bic` and `search_by_isin` return six-field records under `results`, where they returned full LEI records under `records`. Call `lei_lookup` for the full record.
- Tool errors are plain text, not a JSON object with `error`, `code`, `message` and `retryable`.
- Arguments a tool does not declare are refused instead of ignored.

### Added
- All 12 tools now publish an `outputSchema` and return `structuredContent` alongside the text result. Tools are registered through the go-sdk generic `mcp.AddTool[Args, Result]` with typed argument and result structs; previously no tool had an output schema.
- `list_lei_issuers`: optional `limit` argument (1-1000, default 100). The result gains `total` (issuers available) and `truncated` (set when the list was cut at `limit`). The tool previously returned every issuer with no cap.
- `tools/list` and `server/discover` responses advertise a one hour cache TTL (`ttlMs: 3600000`). The go-sdk leaves `ttlMs` at 0, which the MCP 2026-07-28 revision defines as immediately stale, so a compliant client re-fetched the 12-tool list on every turn.
- Support for MCP protocol revision 2026-07-28, including the `server/discover` request, through go-sdk v1.7.0. Clients on 2025-11-25 negotiate that revision as before.

### Changed
- **Breaking:** `search_by_bic` and `search_by_isin` return trimmed records under `results` (`lei`, `legalName`, `country`, `city`, `status`, `regStatus`), the same shape `search_entity` uses. They previously returned full LEI records under `records`. Call `lei_lookup` with the returned LEI for the full record.
- **Breaking:** tool errors are plain text. The JSON error object with `error`, `code`, `message` and `retryable` fields is no longer produced. An error raised by a tool is prefixed with the tool name (`lei_lookup: invalid LEI: ...`). An argument error is reported by the SDK before the tool runs (`validating "arguments": ...`). A panic in a handler returns `internal error (correlation_id=...)`; the panic value and stack are logged on the server only.
- Input schemas are derived from the typed argument structs. Required arguments are still enforced by the schema. Pattern, length and range constraints are no longer published as schema keywords; the server validates or clamps those values itself and the argument descriptions state the bounds.
- **Breaking:** unknown arguments are refused. Every input schema now sets `additionalProperties: false`, so a call that passes an argument the tool does not declare fails with `unexpected additional properties`. 0.9.0 ignored such arguments.
- Release binaries and the Docker build stage are compiled with Go 1.26 (was 1.25).
- Bumped `github.com/modelcontextprotocol/go-sdk` from v1.6.0 to v1.8.0, plus `golang.org/x/sync` and `golang.org/x/time` updates.
- Internal: refactors in the cache, handlers and request retry code, added and split tests, a standalone lint workflow, and CI maintenance. No behaviour change intended.

### Fixed
- `autocomplete`: the primary `/autocompletions` path now works at all. The client omitted the `field` parameter the endpoint requires, so every call 400'd and silently served fuzzy-search results reshaped as suggestions — materially different output (a live comparison of GLEIF's two completion endpoints shows zero top-10 overlap: prefix completions vs typo-tolerant near-misses). The request now sends `field=fulltext`, and the response decode was rewritten against the real wire shape (`attributes.value`, LEI under `relationships.lei-records.data.id`) — the old flat decode was imagined, never captured, and had never been exercised. The test fixture is now captured from the live endpoint, and a test pins the required parameter into the request.
- `autocomplete`: the `limit` schema and the client clamp now agree. The schema promised 1-50 while the client clamped anything above 20 down to 10, so an agent asking for 50 silently got 10. The GLEIF `/autocompletions` endpoint serves at most 10 suggestions and ignores `page[size]` (verified against the live API), so the honest contract is 1-10: the schema now says 1-10 and the clamp caps at the bound (`gleif.AutocompleteMaxLimit`), never below it. A test pins the schema bound to the client constant so they cannot drift apart again.
- Released binaries now self-report the real release version instead of a frozen literal. `ServerVersion` is a package-level `var` (default `dev`) stamped at build time via `-ldflags "-X main.ServerVersion=X.Y.Z"` in release.yml, docker.yml (Dockerfile `VERSION` build arg), and the Makefile; previously the const `0.7.0` shipped in v0.9.0 binaries. The GLEIF API `User-Agent` header derives from the same variable through `Config.UserAgent` instead of the frozen `gleif-mcp-server/0.2.0`. The Makefile's old `-X main.Version`/`-X main.BuildTime` flags pointed at symbols that do not exist and were silently dropped.
- `search_by_country`: the description no longer claims the tool is paginated. It has no `page` argument; the description now says to raise `limit` (max 100) instead.
- `make install` copies the binary to `$(go env GOPATH)/bin`. With `GOPATH` unset in the shell the target previously resolved to `/bin/` and failed.

### Security
- Docker image: the runtime base moves from alpine 3.20, which is past end of life, to alpine 3.24, and `ca-certificates` is reinstalled on every image build instead of being served from a cached build layer. The eMudhra intermediate CA keys leaked on 19-10-2026 and Alpine published `ca-certificates` 20261020-r0 the next day. Images published before this release predate that package and keep the old certificate bundle; pull the `1.0.0` or `latest` image to get the current one.

## [0.9.0] - 2026-05-10

### Changed
- Internal refactor: domain identifier types (`LEI`, `BIC`, `ISIN`, `Country`, `IssuerID`) with `Parse*` constructors at the MCP boundary. Client method signatures now take typed values instead of raw strings; format validation lives in the type system. Public API of `internal/gleif` package is unchanged for MCP callers (tool surface identical) but Go-package consumers will see typed parameters.
- Internal refactor: `client.go` split into `client.go` (HTTP plumbing), `client_lookup.go`, `client_search.go`, `client_relationships.go`, `client_validate.go` by concern. Plus decomposed complex methods (`doRequest`, `Autocomplete`, `GetRelationships`, `GetBatchLEI`) into single-responsibility helpers and replaced the 13-arm handler `switch` with a map dispatch. Result: every source file scores at Green (≥9.0) or Optimal (10.0) on CodeScene Code Health.
- Bumped `github.com/modelcontextprotocol/go-sdk` to v1.6.0.

### Fixed
- API client refuses all redirects via `CheckRedirect` returning `http.ErrUseLastResponse`. The GLEIF API does not redirect under normal operation; without this guard, a misconfigured `BaseURL` or a wiki/proxy returning `Location: http://169.254.169.254/...` would pivot a lookup into a fetch against cloud metadata or other link-local internal services, with the body landing in the agent context. (security)
- LEI record cache no longer returns aliased pointers. Previously `SetLEI` stored the caller's pointer as-is and `GetLEI` handed the same pointer to every cache-hit caller; any future handler mutating a returned field (redaction, normalization, locale fix-ups) would silently corrupt cached state for every other concurrent caller. Cache now deep-copies on both store and retrieval. (correctness)
- `GetLEI` cold-path fetches now collapse via `singleflight.Group`. Previously, N concurrent callers asking for the same uncached LEI each consumed a slot in the shared rate limiter (50 rpm, burst 10), trivially draining it; now one leader does the upstream round-trip and followers receive the leader's result. Closes the rate-limit-amplification surface that made the (now-fixed) 24-hour validation cache poison reachable from a single client. (security)

## [0.8.0] - 2026-05-03

### Fixed
- `validate_lei`: only cache definitive 404 responses; transient upstream errors (5xx, timeout, rate-limit retry exhaustion) no longer poison the 24-hour validation cache. Previously a single concurrent client saturating the rate limiter could mark a targeted LEI as `Valid=false` for the rest of the day. (security)
- `get_lei_issuer`: validate `issuer_id` against `^[A-Z0-9]{4,32}$` and `url.PathEscape` before URL interpolation; closes a path-traversal pivot from `/lei-issuers/` to other GLEIF endpoints. Tool spec gains `Pattern`, `MinLength=4`, `MaxLength=32` so the MCP framework rejects malformed IDs client-side too. (security)
- ISIN, BIC, and country tool inputs now validated as full-regex matches (length-only checks were insufficient); `search_by_isin` routes input through `url.Values.Encode()` instead of raw `fmt.Sprintf`, closing a parameter-smuggling vector. (security)
- API error responses no longer echo raw 4xx response body verbatim to MCP callers; replaces with `http.StatusText`. Restores compliance with hard gate HG-2 (no raw response body in errors). (security)

## [0.7.0] - 2026-03-03

### Added
- FAILS WHEN clauses in tool descriptions for LLM error recovery
- Panic recovery and ToolAnnotations (ReadOnlyHint, OpenWorldHint) in handler wrapper
- Feedback link in format validation errors
- ToolSpec validation tests and fix for missing USE WHEN clause
- golangci-lint config with gosec security linter

### Changed
- Bumped go-sdk from 1.2.0 to 1.3.1 (security patch)
- Reframed README pitch and added causal feedback templates

### Fixed
- Suppress pre-initialize `notifications/tools/list_changed` from go-sdk, preventing intermittent connection failures when many MCP servers start simultaneously
