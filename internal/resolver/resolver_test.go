package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kuon/swagger-mcp/internal/loader"
	"github.com/kuon/swagger-mcp/internal/resolver"
)

func TestFlattenSchema_DirectSchema(t *testing.T) {
	spec := &loader.Spec{
		Schemas: map[string]*loader.Schema{},
	}
	schema := &loader.Schema{
		Type: "object",
		Properties: map[string]*loader.Schema{
			"id":   {Type: "integer"},
			"name": {Type: "string"},
		},
		Required: []string{"id", "name"},
	}

	result := resolver.FlattenSchema(spec, schema, 5)
	require.NotNil(t, result)
	assert.Equal(t, "object", result.Type)
	assert.Contains(t, result.Properties, "id")
	assert.Contains(t, result.Properties, "name")
	assert.Equal(t, []string{"id", "name"}, result.Required)
}

func TestFlattenSchema_ResolveRef(t *testing.T) {
	petSchema := &loader.Schema{
		Type: "object",
		Properties: map[string]*loader.Schema{
			"id":   {Type: "integer"},
			"name": {Type: "string"},
		},
	}
	spec := &loader.Spec{
		Schemas: map[string]*loader.Schema{
			"Pet": petSchema,
		},
	}

	// A pure-ref schema (only Ref set, no other fields)
	refSchema := &loader.Schema{
		Ref: "#/components/schemas/Pet",
	}

	result := resolver.FlattenSchema(spec, refSchema, 5)
	require.NotNil(t, result)
	assert.Equal(t, "object", result.Type)
	assert.Contains(t, result.Properties, "id")
}

func TestFlattenSchema_RefNotFound(t *testing.T) {
	spec := &loader.Spec{
		Schemas: map[string]*loader.Schema{},
	}
	refSchema := &loader.Schema{
		Ref: "#/components/schemas/Unknown",
	}

	// Should return the ref schema unchanged (no panic)
	result := resolver.FlattenSchema(spec, refSchema, 5)
	require.NotNil(t, result)
}

func TestFlattenSchema_MaxDepthGuard(t *testing.T) {
	spec := &loader.Spec{
		Schemas: map[string]*loader.Schema{},
	}
	schema := &loader.Schema{
		Type: "string",
	}
	// depth=0 should return schema unchanged
	result := resolver.FlattenSchema(spec, schema, 0)
	assert.Equal(t, schema, result)
}

func TestFlattenSchema_NilInput(t *testing.T) {
	spec := &loader.Spec{}
	result := resolver.FlattenSchema(spec, nil, 5)
	assert.Nil(t, result)
}

func TestFlattenSchema_StripsRef(t *testing.T) {
	spec := &loader.Spec{
		Schemas: map[string]*loader.Schema{
			"Pet": {Type: "object"},
		},
	}
	// Schema with ref BUT also has data fields (not pure ref)
	schema := &loader.Schema{
		Ref:  "#/components/schemas/Pet",
		Type: "object",
		Properties: map[string]*loader.Schema{
			"id": {Type: "integer"},
		},
	}

	result := resolver.FlattenSchema(spec, schema, 5)
	require.NotNil(t, result)
	// Ref should be stripped in the flattened output
	assert.Equal(t, "", result.Ref)
}
