# swagger-mcp — Agent Instructions

## Project Purpose

**swagger-mcp** is a [Model Context Protocol (MCP)](https://modelcontextprotocol.io/) server that reads
Swagger / OpenAPI specification files (JSON or YAML) and exposes their content as MCP tools and
resources so AI coding agents can query live API documentation at development time.

Primary use cases:
- Look up endpoint details, request/response schemas, and authentication requirements
- Resolve `$ref` references within a spec
- Search operations by tag, path, or HTTP method

## Architecture

```
cmd/swagger-mcp/main.go   — entry point, wires server + loader
internal/loader/           — parses & normalises OpenAPI 2 / 3 specs
internal/server/           — MCP server, tool and resource definitions
internal/resolver/         — $ref dereferencing and schema flattening
```

- **Loader** is spec-version-agnostic; callers receive a normalised intermediate representation.
- **Server** registers MCP tools; each tool maps 1-to-1 to a query type (lookup, search, schema).
- Tests live next to the package they test (`*_test.go`), using `testify`.

## Language & Tooling

- **Go 1.23+** — use `go.mod` module path `github.com/kuon/swagger-mcp`
- MCP SDK: `github.com/mark3labs/mcp-go`
- OpenAPI parsing: `github.com/getkin/kin-openapi` (supports OpenAPI 2 & 3)
- Linter: `golangci-lint v2` — config at `.golangci.yml`; run before committing

## Build & Test

```sh
go build ./...           # compile
go test ./...            # run all tests
golangci-lint run        # lint (requires golangci-lint v2)
```

## MCP Tools

| Tool | Description | Required params |
|------|-------------|-----------------|
| `list_tags` | All tags in the spec | — |
| `list_paths` | All operation paths + methods | — |
| `list_schemas` | All named component schemas | — |
| `get_operation` | Full details for one operation | `method`, `path` |
| `search_paths` | Filter operations by tag/method/query | any (AND-combined) |
| `get_schema` | Schema with `$ref` flattened inline | `name` |

- MCP tool names use `snake_case` (e.g. `get_operation`, `search_paths`).
- All public types and functions must have a doc comment.
- Return structured errors; never use `log.Fatal` outside of `main`.
- Spec loading is lazy: parse once, cache in memory, reload on SIGHUP.
- Tool handlers must be pure (no side effects beyond reading cached spec).

## Pitfalls

- `golangci-lint v2` requires `version: "2"` at the top of `.golangci.yml`; formatter linters go under `formatters.enable`.
- OpenAPI 2 (Swagger) `$ref` resolution differs from OpenAPI 3 — use the normalised IR, not the raw parsed struct.
