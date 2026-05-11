---
description: >
  Use when writing, editing, or reviewing code in internal/loader/. Covers OpenAPI normalisation
  rules, spec-version handling, and the intermediate representation (IR) conventions for this package.
applyTo: "internal/loader/**"
---

# OpenAPI Loader Conventions

## Intermediate Representation (IR)

The loader's job is to **normalise** both OpenAPI 2 (Swagger) and OpenAPI 3 specs into a
single IR. Callers must never inspect raw `kin-openapi` structs directly; always use the
normalised IR types exported from this package.

- Prefer IR field names that match OpenAPI 3 semantics (e.g. `RequestBody`, not `Body`).
- Parameters in OpenAPI 2 `body` position must be lifted into `RequestBody` during normalisation.
- `$ref` values must be resolved by the **resolver** package before being stored in the IR;
  the loader should never return unresolved `$ref` strings.

## Spec Version Differences to Handle

| Concern | OpenAPI 2 | OpenAPI 3 |
|---------|-----------|-----------|
| Request body | `parameters[in=body]` | `requestBody` |
| `basePath` | `host` + `basePath` + `schemes` | `servers[].url` |
| `produces`/`consumes` | top-level arrays | per-operation `content` map |
| Security definitions | `securityDefinitions` | `components.securitySchemes` |

## Parsing Rules

- Use `github.com/getkin/kin-openapi` — do **not** write a custom YAML/JSON unmarshaller.
- Detect spec version by checking `swagger: "2.0"` vs `openapi: "3.x.y"` in the raw document.
- Accept both `.json` and `.yaml` / `.yml` file extensions.
- Spec loading is **lazy**: parse once on first access, cache the result, reload on SIGHUP.

## Error Handling

- Return structured `error` values; use `fmt.Errorf("loader: %w", err)` wrapping.
- Never use `log.Fatal` or `panic` — surface errors to the caller.
- Validation errors from `kin-openapi` should be wrapped, not swallowed.

## Testing

- Place fixtures in `internal/loader/testdata/`.
- Provide at least one OpenAPI 2 and one OpenAPI 3 fixture.
- Test that the normalised IR fields match expected values, not that the raw struct parses.
