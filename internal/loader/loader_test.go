package loader_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kuon/swagger-mcp/internal/loader"
)

func TestLoader_OpenAPI3(t *testing.T) {
	l := loader.New("testdata/petstore3.yaml")
	spec, err := l.Spec()
	require.NoError(t, err)
	require.NotNil(t, spec)

	assert.Equal(t, "Petstore", spec.Title)
	assert.Equal(t, "1.0.0", spec.Version)
	assert.Equal(t, []string{"https://petstore.example.com/v1"}, spec.Servers)

	// Tags
	require.Len(t, spec.Tags, 2)
	assert.Equal(t, "pets", spec.Tags[0].Name)

	// Operations: 3 paths defined
	require.Len(t, spec.Operations, 3)

	op := findOperation(spec, "GET", "/pets")
	require.NotNil(t, op, "GET /pets not found")
	assert.Equal(t, "listPets", op.OperationID)
	assert.Equal(t, "List all pets", op.Summary)
	assert.Contains(t, op.Tags, "pets")

	// Parameter
	require.Len(t, op.Parameters, 1)
	param := op.Parameters[0]
	assert.Equal(t, "limit", param.Name)
	assert.Equal(t, "query", param.In)
	assert.False(t, param.Required)

	// POST /pets has a request body
	postOp := findOperation(spec, "POST", "/pets")
	require.NotNil(t, postOp)
	require.NotNil(t, postOp.RequestBody)
	assert.True(t, postOp.RequestBody.Required)
	_, hasJSON := postOp.RequestBody.Content["application/json"]
	assert.True(t, hasJSON)

	// Schemas
	pet, ok := spec.Schemas["Pet"]
	require.True(t, ok, "Pet schema not found")
	assert.Equal(t, "object", pet.Type)
	assert.Contains(t, pet.Required, "id")
	assert.Contains(t, pet.Required, "name")
	require.Contains(t, pet.Properties, "id")
	assert.Equal(t, "integer", pet.Properties["id"].Type)
}

func TestLoader_OpenAPI2(t *testing.T) {
	l := loader.New("testdata/petstore2.yaml")
	spec, err := l.Spec()
	require.NoError(t, err)
	require.NotNil(t, spec)

	assert.Equal(t, "Petstore", spec.Title)
	assert.Equal(t, "1.0.0", spec.Version)

	// Should have operations
	assert.NotEmpty(t, spec.Operations)

	// GET /pets should exist
	op := findOperation(spec, "GET", "/pets")
	require.NotNil(t, op, "GET /pets not found")
	assert.Equal(t, "listPets", op.OperationID)

	// POST /pets body parameter should be lifted to RequestBody
	postOp := findOperation(spec, "POST", "/pets")
	require.NotNil(t, postOp)
	require.NotNil(t, postOp.RequestBody, "OpenAPI 2 body param should become RequestBody")
}

func TestLoader_SpecCached(t *testing.T) {
	l := loader.New("testdata/petstore3.yaml")

	spec1, err := l.Spec()
	require.NoError(t, err)

	spec2, err := l.Spec()
	require.NoError(t, err)

	assert.Same(t, spec1, spec2, "Spec should return the same cached pointer")
}

func TestLoader_Reload(t *testing.T) {
	l := loader.New("testdata/petstore3.yaml")

	spec1, err := l.Spec()
	require.NoError(t, err)

	require.NoError(t, l.Load())

	spec2, err := l.Spec()
	require.NoError(t, err)

	// After reload the pointer should be different (new parse)
	assert.NotSame(t, spec1, spec2)
	assert.Equal(t, spec1.Title, spec2.Title)
}

func TestLoader_MissingFile(t *testing.T) {
	l := loader.New("testdata/does_not_exist.yaml")
	_, err := l.Spec()
	require.Error(t, err)
	assert.True(t, strings.Contains(err.Error(), "loader:"))
}

// findOperation is a helper that locates an operation by method and path.
func findOperation(spec *loader.Spec, method, path string) *loader.Operation {
	for _, op := range spec.Operations {
		if strings.EqualFold(op.Method, method) && op.Path == path {
			return op
		}
	}
	return nil
}
