package server_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kuon/swagger-mcp/internal/loader"
	"github.com/kuon/swagger-mcp/internal/server"
)

const petstore3Path = "../loader/testdata/petstore3.yaml"

// newTestServer creates a Server backed by the petstore3 fixture.
func newTestServer(t *testing.T) *server.Server {
	t.Helper()
	reg := loader.NewRegistry()
	require.NoError(t, reg.Add("petstore3", petstore3Path))
	require.NoError(t, reg.LoadAll())
	return server.New(reg)
}

// callTool invokes the named tool on srv and returns the parsed text result.
func callTool(t *testing.T, srv *server.Server, name string, args map[string]any) string {
	t.Helper()
	req := mcp.CallToolRequest{}
	req.Params.Name = name
	req.Params.Arguments = args
	result, err := srv.CallTool(context.Background(), req)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.NotEmpty(t, result.Content)
	text, ok := result.Content[0].(mcp.TextContent)
	require.True(t, ok, "expected TextContent")
	return text.Text
}

func TestHandleListSpecs(t *testing.T) {
	srv := newTestServer(t)
	out := callTool(t, srv, "list_specs", nil)

	var specs []map[string]any
	require.NoError(t, json.Unmarshal([]byte(out), &specs))
	require.Len(t, specs, 1)
	assert.Equal(t, "petstore3", specs[0]["name"])
}

func TestHandleListTags(t *testing.T) {
	srv := newTestServer(t)
	out := callTool(t, srv, "list_tags", nil)

	var tags []map[string]any
	require.NoError(t, json.Unmarshal([]byte(out), &tags))
	require.NotEmpty(t, tags)

	names := make([]string, 0, len(tags))
	for _, tag := range tags {
		names = append(names, tag["name"].(string))
	}
	assert.Contains(t, names, "pets")
}

func TestHandleListPaths(t *testing.T) {
	srv := newTestServer(t)
	out := callTool(t, srv, "list_paths", nil)

	var paths []map[string]any
	require.NoError(t, json.Unmarshal([]byte(out), &paths))
	require.NotEmpty(t, paths)

	found := false
	for _, p := range paths {
		if p["path"] == "/pets" && p["method"] == "GET" {
			found = true
			break
		}
	}
	assert.True(t, found, "GET /pets should be listed")
}

func TestHandleListSchemas(t *testing.T) {
	srv := newTestServer(t)
	out := callTool(t, srv, "list_schemas", nil)

	var entries []map[string]any
	require.NoError(t, json.Unmarshal([]byte(out), &entries))
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e["name"].(string))
	}
	assert.Contains(t, names, "Pet")
	assert.Contains(t, names, "NewPet")
}

func TestHandleGetOperation_Found(t *testing.T) {
	srv := newTestServer(t)
	out := callTool(t, srv, "get_operation", map[string]any{
		"method": "GET",
		"path":   "/pets",
	})

	var op map[string]any
	require.NoError(t, json.Unmarshal([]byte(out), &op))
	assert.Equal(t, "listPets", op["operationId"])
	assert.Equal(t, "List all pets", op["summary"])
}

func TestHandleGetOperation_NotFound(t *testing.T) {
	srv := newTestServer(t)
	out := callTool(t, srv, "get_operation", map[string]any{
		"method": "DELETE",
		"path":   "/nonexistent",
	})

	var msg map[string]any
	require.NoError(t, json.Unmarshal([]byte(out), &msg))
	assert.Contains(t, msg["message"], "no operation found")
}

func TestHandleGetOperation_MissingParam(t *testing.T) {
	srv := newTestServer(t)
	req := mcp.CallToolRequest{}
	req.Params.Name = "get_operation"
	req.Params.Arguments = map[string]any{"method": "GET"} // missing path
	_, err := srv.CallTool(context.Background(), req)
	require.Error(t, err)
}

func TestHandleSearchPaths_ByTag(t *testing.T) {
	srv := newTestServer(t)
	out := callTool(t, srv, "search_paths", map[string]any{"tag": "pets"})

	var ops []map[string]any
	require.NoError(t, json.Unmarshal([]byte(out), &ops))
	assert.NotEmpty(t, ops)
	for _, op := range ops {
		tags := op["tags"]
		assert.NotNil(t, tags, "all results should have tags")
	}
}

func TestHandleSearchPaths_ByMethod(t *testing.T) {
	srv := newTestServer(t)
	out := callTool(t, srv, "search_paths", map[string]any{"method": "POST"})

	var ops []map[string]any
	require.NoError(t, json.Unmarshal([]byte(out), &ops))
	require.NotEmpty(t, ops)
	for _, op := range ops {
		assert.Equal(t, "POST", op["method"])
	}
}

func TestHandleSearchPaths_ByQuery(t *testing.T) {
	srv := newTestServer(t)
	out := callTool(t, srv, "search_paths", map[string]any{"query": "list"})

	var ops []map[string]any
	require.NoError(t, json.Unmarshal([]byte(out), &ops))
	assert.NotEmpty(t, ops)
}

func TestHandleSearchPaths_NoMatch(t *testing.T) {
	srv := newTestServer(t)
	out := callTool(t, srv, "search_paths", map[string]any{"query": "zzznomatch"})

	var ops []map[string]any
	require.NoError(t, json.Unmarshal([]byte(out), &ops))
	assert.Empty(t, ops)
}

func TestHandleGetSchema_Found(t *testing.T) {
	srv := newTestServer(t)
	out := callTool(t, srv, "get_schema", map[string]any{"name": "Pet"})

	var schema map[string]any
	require.NoError(t, json.Unmarshal([]byte(out), &schema))
	assert.Equal(t, "object", schema["type"])
	assert.NotNil(t, schema["properties"])
}

func TestHandleGetSchema_NotFound(t *testing.T) {
	srv := newTestServer(t)
	out := callTool(t, srv, "get_schema", map[string]any{"name": "Unknown"})

	var msg map[string]any
	require.NoError(t, json.Unmarshal([]byte(out), &msg))
	assert.Contains(t, msg["message"], "not found")
}
