// Package resolver provides schema flattening for loader IR types.
// It resolves Ref fields in Schema values by looking up named schemas in the
// parent Spec, enabling callers to obtain a fully-inlined representation.
package resolver

import (
	"github.com/kuon/swagger-mcp/internal/loader"
)

// FlattenSchema returns a copy of schema with any top-level Ref resolved by
// looking up the name in spec.Schemas.  It recurses into Properties, Items,
// AllOf, AnyOf, and OneOf up to maxDepth levels to avoid infinite loops on
// self-referential schemas.
func FlattenSchema(spec *loader.Spec, schema *loader.Schema, maxDepth int) *loader.Schema {
	if schema == nil || maxDepth <= 0 {
		return schema
	}

	// If the schema is a pure $ref with no inlined data, resolve it.
	if schema.Ref != "" && isEmpty(schema) {
		name := refName(schema.Ref)
		if resolved, ok := spec.Schemas[name]; ok {
			return FlattenSchema(spec, resolved, maxDepth-1)
		}
	}

	// Deep-copy so we don't mutate the cached IR.
	out := *schema
	out.Ref = "" // strip ref from the flattened output

	if schema.Properties != nil {
		out.Properties = make(map[string]*loader.Schema, len(schema.Properties))
		for k, v := range schema.Properties {
			out.Properties[k] = FlattenSchema(spec, v, maxDepth-1)
		}
	}

	if schema.Items != nil {
		out.Items = FlattenSchema(spec, schema.Items, maxDepth-1)
	}

	if len(schema.AllOf) > 0 {
		out.AllOf = make([]*loader.Schema, len(schema.AllOf))
		for i, s := range schema.AllOf {
			out.AllOf[i] = FlattenSchema(spec, s, maxDepth-1)
		}
	}
	if len(schema.AnyOf) > 0 {
		out.AnyOf = make([]*loader.Schema, len(schema.AnyOf))
		for i, s := range schema.AnyOf {
			out.AnyOf[i] = FlattenSchema(spec, s, maxDepth-1)
		}
	}
	if len(schema.OneOf) > 0 {
		out.OneOf = make([]*loader.Schema, len(schema.OneOf))
		for i, s := range schema.OneOf {
			out.OneOf[i] = FlattenSchema(spec, s, maxDepth-1)
		}
	}

	return &out
}

// isEmpty reports whether schema has no data fields set (only Ref is set).
func isEmpty(s *loader.Schema) bool {
	return s.Type == "" &&
		s.Format == "" &&
		s.Description == "" &&
		len(s.Properties) == 0 &&
		s.Items == nil &&
		len(s.Required) == 0 &&
		len(s.Enum) == 0 &&
		len(s.AllOf) == 0 &&
		len(s.AnyOf) == 0 &&
		len(s.OneOf) == 0
}

// refName extracts the schema name from a $ref string such as
// "#/components/schemas/Pet" or "#/definitions/Pet".
func refName(ref string) string {
	for _, prefix := range []string{
		"#/components/schemas/",
		"#/definitions/",
	} {
		if len(ref) > len(prefix) && ref[:len(prefix)] == prefix {
			return ref[len(prefix):]
		}
	}
	// Fallback: return the last path segment.
	for i := len(ref) - 1; i >= 0; i-- {
		if ref[i] == '/' {
			return ref[i+1:]
		}
	}
	return ref
}
