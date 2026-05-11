---
name: swagger-api-lookup
description: >
  Query the running swagger-mcp MCP server for API documentation. Use when: looking up an
  endpoint, finding request/response schemas, resolving $ref definitions, searching operations by
  tag or path, understanding authentication, or generating code that calls a documented API.
argument-hint: "<endpoint path or operation keyword>"
---

# Swagger API Lookup

## When to Use

- You need details about a specific REST endpoint (path, method, parameters, responses)
- You want to understand the request/response schema before writing client or server code
- You need to find all operations for a given tag or resource type
- You want to resolve a `$ref` schema to its full definition

## Procedure

1. **Identify the query type** from the user's request:
   | Goal | MCP Tool |
   |------|----------|
   | Single operation details | `get_operation` |
   | Search by path/tag/method | `search_paths` |
   | Full schema for a type | `get_schema` |
   | List all tags | `list_tags` |
   | List all paths | `list_paths` |

2. **Call the MCP tool** with the relevant parameters (path, method, tag, schema name).

3. **Present results** in context: show the HTTP method + path, summary, parameters table,
   and a condensed request/response schema. Do not dump the raw JSON unless asked.

4. **Generate code** (if requested) using the schema details. Match the language the user
   is working in and import only what the schema requires.

## Notes

- The server must be running (`go run ./cmd/swagger-mcp`) and the spec file loaded before tools
  are available.
- `$ref` values are automatically resolved by the server; you always receive the full schema.
- For OpenAPI 2 specs loaded via the server, field names are normalised to OpenAPI 3 conventions
  (e.g. `requestBody` instead of `body` parameter).
