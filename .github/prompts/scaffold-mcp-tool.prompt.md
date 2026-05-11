---
name: scaffold-mcp-tool
description: "Scaffold a new MCP tool handler in swagger-mcp following project conventions. Generates the tool definition, input schema, handler function, and server registration."
argument-hint: "<tool-name> <one-line description>"
agent: "agent"
---

Generate a new MCP tool handler for this project.

## Inputs (extract from the argument or ask if missing)

- **Tool name** — `snake_case`, e.g. `get_operation`, `search_paths`
- **Description** — one sentence shown to the AI agent using the tool
- **Input parameters** — name, JSON Schema type, required/optional, description for each

## What to Generate

### 1. Handler file — `internal/server/<tool_name>.go`

```go
package server

import (
    "context"
    "fmt"

    "github.com/mark3labs/mcp-go/mcp"
    "github.com/mark3labs/mcp-go/server"
)

// <ToolName>Handler handles the <tool_name> MCP tool.
func <ToolName>Handler(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
    // 1. Extract & validate inputs from req.Params.Arguments
    // 2. Query the cached spec via the loader (pure read, no side effects)
    // 3. Return mcp.NewToolResultText(...) or a structured error
}
```

Rules:
- Handler must be **pure**: only reads from the cached spec; no writes, no I/O.
- Extract all inputs with typed helpers (`mcp.ParseString`, `mcp.ParseBool`, etc.).
- Return `fmt.Errorf("...")` for user-visible errors; never `log.Fatal`.
- All exported symbols need a doc comment.

### 2. Tool definition — add to `internal/server/server.go`

Register the tool with `s.AddTool(...)` in the server's `New` or `Register` function:

```go
s.AddTool(
    mcp.NewTool("<tool_name>",
        mcp.WithDescription("<description>"),
        mcp.WithString("<param>", mcp.Required(), mcp.Description("<desc>")),
        // add more params as needed
    ),
    <ToolName>Handler,
)
```

### 3. Test file — `internal/server/<tool_name>_test.go`

- Use `testify/assert` and `testify/require`.
- Load a small fixture spec from `testdata/` (create it if it does not exist).
- Test at least: happy path, missing required param, param that produces no results.

## Constraints

- Module path: `github.com/kuon/swagger-mcp`
- MCP SDK: `github.com/mark3labs/mcp-go`
- Tool names: `snake_case` only
- Do **not** add `log.Fatal` or global state
- Run `go build ./...` and `golangci-lint run` after generating; fix any issues before finishing
