// Package loader parses and normalises OpenAPI 2 and 3 specifications into a
// version-agnostic intermediate representation (IR).
package loader

// Spec is the normalised intermediate representation of a parsed OpenAPI spec.
type Spec struct {
	Title      string             `json:"title"`
	Version    string             `json:"version"`
	Servers    []string           `json:"servers,omitempty"`
	Tags       []Tag              `json:"tags,omitempty"`
	Operations []*Operation       `json:"operations,omitempty"`
	Schemas    map[string]*Schema `json:"schemas,omitempty"`
}

// Tag represents an API tag that groups related operations.
type Tag struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

// Operation represents a single API endpoint identified by a path and HTTP method.
type Operation struct {
	OperationID string               `json:"operationId,omitempty"`
	Path        string               `json:"path"`
	Method      string               `json:"method"`
	Summary     string               `json:"summary,omitempty"`
	Description string               `json:"description,omitempty"`
	Tags        []string             `json:"tags,omitempty"`
	Parameters  []*Parameter         `json:"parameters,omitempty"`
	RequestBody *RequestBody         `json:"requestBody,omitempty"`
	Responses   map[string]*Response `json:"responses,omitempty"`
}

// Parameter is a path, query, header, or cookie parameter.
type Parameter struct {
	Name        string  `json:"name"`
	In          string  `json:"in"` // path, query, header, cookie
	Description string  `json:"description,omitempty"`
	Required    bool    `json:"required,omitempty"`
	Schema      *Schema `json:"schema,omitempty"`
}

// RequestBody describes the body of an API request.
type RequestBody struct {
	Description string                `json:"description,omitempty"`
	Required    bool                  `json:"required,omitempty"`
	Content     map[string]*MediaType `json:"content,omitempty"` // keyed by content-type (e.g. "application/json")
}

// MediaType links a content-type string to its schema.
type MediaType struct {
	Schema *Schema `json:"schema,omitempty"`
}

// Response describes a single HTTP response for an operation.
type Response struct {
	Description string                `json:"description,omitempty"`
	Content     map[string]*MediaType `json:"content,omitempty"` // keyed by content-type
}

// Schema is a normalised JSON Schema fragment derived from the spec.
type Schema struct {
	// Ref is the original $ref path when this schema was a reference,
	// e.g. "#/components/schemas/Pet". The resolved fields are always populated.
	Ref         string             `json:"$ref,omitempty"`
	Type        string             `json:"type,omitempty"`
	Format      string             `json:"format,omitempty"`
	Description string             `json:"description,omitempty"`
	Properties  map[string]*Schema `json:"properties,omitempty"`
	Items       *Schema            `json:"items,omitempty"` // element schema for array types
	Required    []string           `json:"required,omitempty"`
	Enum        []any              `json:"enum,omitempty"`
	Example     any                `json:"example,omitempty"`
	AllOf       []*Schema          `json:"allOf,omitempty"`
	AnyOf       []*Schema          `json:"anyOf,omitempty"`
	OneOf       []*Schema          `json:"oneOf,omitempty"`
	Nullable    bool               `json:"nullable,omitempty"`
}
