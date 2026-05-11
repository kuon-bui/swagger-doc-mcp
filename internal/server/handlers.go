package server

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"

	"github.com/kuon/swagger-mcp/internal/loader"
	"github.com/kuon/swagger-mcp/internal/resolver"
)

// specsForRequest returns the (name → *Spec) map to operate on.
// If args["spec"] is non-empty, only that spec is returned.
// Otherwise all loaded specs are returned.
func (s *Server) specsForRequest(args map[string]any) (map[string]*loader.Spec, error) {
	if name, _ := args["spec"].(string); name != "" {
		l, ok := s.registry.Get(name)
		if !ok {
			return nil, fmt.Errorf("spec %q not found; use list_specs to see available specs", name)
		}
		spec, err := l.Spec()
		if err != nil {
			return nil, fmt.Errorf("loading spec %q: %w", name, err)
		}
		return map[string]*loader.Spec{name: spec}, nil
	}
	return s.registry.Specs()
}

// handleListSpecs returns all registered specs with name, title, and version.
func (s *Server) handleListSpecs(_ context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	type entry struct {
		Name    string `json:"name"`
		Title   string `json:"title,omitempty"`
		Version string `json:"version,omitempty"`
	}
	names := s.registry.Names()
	results := make([]entry, 0, len(names))
	for _, name := range names {
		l, _ := s.registry.Get(name)
		spec, err := l.Spec()
		if err != nil {
			results = append(results, entry{Name: name})
			continue
		}
		results = append(results, entry{Name: name, Title: spec.Title, Version: spec.Version})
	}
	return jsonResult(results)
}

// handleListTags returns all tags across the requested spec(s).
func (s *Server) handleListTags(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	specs, err := s.specsForRequest(req.GetArguments())
	if err != nil {
		return nil, err
	}
	type entry struct {
		Spec        string `json:"spec"`
		Name        string `json:"name"`
		Description string `json:"description,omitempty"`
	}
	var results []entry
	for _, name := range sortedKeys(specs) {
		for _, t := range specs[name].Tags {
			results = append(results, entry{Spec: name, Name: t.Name, Description: t.Description})
		}
	}
	if results == nil {
		results = []entry{}
	}
	return jsonResult(results)
}

// handleListPaths returns a summary of every operation across the requested spec(s).
func (s *Server) handleListPaths(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	specs, err := s.specsForRequest(req.GetArguments())
	if err != nil {
		return nil, err
	}
	type entry struct {
		Spec        string   `json:"spec"`
		Method      string   `json:"method"`
		Path        string   `json:"path"`
		OperationID string   `json:"operationId,omitempty"`
		Summary     string   `json:"summary,omitempty"`
		Tags        []string `json:"tags,omitempty"`
	}
	var results []entry
	for _, name := range sortedKeys(specs) {
		for _, op := range specs[name].Operations {
			results = append(results, entry{
				Spec:        name,
				Method:      op.Method,
				Path:        op.Path,
				OperationID: op.OperationID,
				Summary:     op.Summary,
				Tags:        op.Tags,
			})
		}
	}
	if results == nil {
		results = []entry{}
	}
	return jsonResult(results)
}

// handleListSchemas returns all named schema entries across the requested spec(s).
func (s *Server) handleListSchemas(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	specs, err := s.specsForRequest(req.GetArguments())
	if err != nil {
		return nil, err
	}
	type entry struct {
		Spec string `json:"spec"`
		Name string `json:"name"`
	}
	var results []entry
	for _, name := range sortedKeys(specs) {
		for schemaName := range specs[name].Schemas {
			results = append(results, entry{Spec: name, Name: schemaName})
		}
	}
	if results == nil {
		results = []entry{}
	}
	return jsonResult(results)
}

// handleGetOperation returns full details for a single operation identified by method+path.
// Searches all specs (or the named spec) and returns the first match.
func (s *Server) handleGetOperation(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args := req.GetArguments()
	method, err := requireString(args, "method")
	if err != nil {
		return nil, err
	}
	path, err := requireString(args, "path")
	if err != nil {
		return nil, err
	}
	specs, err := s.specsForRequest(args)
	if err != nil {
		return nil, err
	}

	type result struct {
		Spec        string                      `json:"spec"`
		Path        string                      `json:"path"`
		Method      string                      `json:"method"`
		OperationID string                      `json:"operationId,omitempty"`
		Summary     string                      `json:"summary,omitempty"`
		Description string                      `json:"description,omitempty"`
		Tags        []string                    `json:"tags,omitempty"`
		Parameters  []*loader.Parameter         `json:"parameters,omitempty"`
		RequestBody *loader.RequestBody         `json:"requestBody,omitempty"`
		Responses   map[string]*loader.Response `json:"responses,omitempty"`
	}

	methodUp := strings.ToUpper(method)
	for _, name := range sortedKeys(specs) {
		for _, op := range specs[name].Operations {
			if strings.ToUpper(op.Method) == methodUp && op.Path == path {
				return jsonResult(result{
					Spec:        name,
					Path:        op.Path,
					Method:      op.Method,
					OperationID: op.OperationID,
					Summary:     op.Summary,
					Description: op.Description,
					Tags:        op.Tags,
					Parameters:  op.Parameters,
					RequestBody: op.RequestBody,
					Responses:   op.Responses,
				})
			}
		}
	}
	return jsonResult(map[string]string{
		"message": fmt.Sprintf("no operation found for %s %s", methodUp, path),
	})
}

// handleSearchPaths filters operations by tag, method, and/or query string.
func (s *Server) handleSearchPaths(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args := req.GetArguments()
	tag, _ := args["tag"].(string)
	method, _ := args["method"].(string)
	query, _ := args["query"].(string)

	specs, err := s.specsForRequest(args)
	if err != nil {
		return nil, err
	}

	type entry struct {
		Spec        string   `json:"spec"`
		Method      string   `json:"method"`
		Path        string   `json:"path"`
		OperationID string   `json:"operationId,omitempty"`
		Summary     string   `json:"summary,omitempty"`
		Description string   `json:"description,omitempty"`
		Tags        []string `json:"tags,omitempty"`
	}

	methodUp := strings.ToUpper(method)
	tagLow := strings.ToLower(tag)
	queryLow := strings.ToLower(query)

	var results []entry
	for _, name := range sortedKeys(specs) {
		for _, op := range specs[name].Operations {
			if methodUp != "" && strings.ToUpper(op.Method) != methodUp {
				continue
			}
			if tagLow != "" && !containsTagLower(op.Tags, tagLow) {
				continue
			}
			if queryLow != "" && !operationMatchesQuery(op, queryLow) {
				continue
			}
			results = append(results, entry{
				Spec:        name,
				Method:      op.Method,
				Path:        op.Path,
				OperationID: op.OperationID,
				Summary:     op.Summary,
				Description: op.Description,
				Tags:        op.Tags,
			})
		}
	}
	if results == nil {
		results = []entry{}
	}
	return jsonResult(results)
}

// handleGetSchema returns a named schema with $ref values resolved inline.
// Searches all specs (or the named spec) and returns the first match.
func (s *Server) handleGetSchema(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args := req.GetArguments()
	name, err := requireString(args, "name")
	if err != nil {
		return nil, err
	}
	specs, err := s.specsForRequest(args)
	if err != nil {
		return nil, err
	}

	type schemaResult struct {
		Spec string `json:"spec"`
		*loader.Schema
	}

	for _, specName := range sortedKeys(specs) {
		spec := specs[specName]
		schema, ok := spec.Schemas[name]
		if !ok {
			continue
		}
		const maxDepth = 10
		flattened := resolver.FlattenSchema(spec, schema, maxDepth)
		return jsonResult(schemaResult{Spec: specName, Schema: flattened})
	}
	return jsonResult(map[string]string{
		"message": fmt.Sprintf("schema %q not found in any loaded spec", name),
	})
}

// --- helpers ---

// jsonResult serialises v as indented JSON and returns it as a text tool result.
func jsonResult(v any) (*mcp.CallToolResult, error) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encoding result: %w", err)
	}
	return mcp.NewToolResultText(string(data)), nil
}

// requireString extracts a required string argument from args.
func requireString(args map[string]any, key string) (string, error) {
	val, ok := args[key]
	if !ok {
		return "", fmt.Errorf("missing required argument %q", key)
	}
	s, ok := val.(string)
	if !ok {
		return "", fmt.Errorf("argument %q must be a string, got %T", key, val)
	}
	if s == "" {
		return "", fmt.Errorf("argument %q must not be empty", key)
	}
	return s, nil
}

// containsTagLower reports whether lowercased op tags include tagLow.
func containsTagLower(tags []string, tagLow string) bool {
	for _, t := range tags {
		if strings.ToLower(t) == tagLow {
			return true
		}
	}
	return false
}

// operationMatchesQuery reports whether any text field of op contains queryLow.
func operationMatchesQuery(op *loader.Operation, queryLow string) bool {
	fields := []string{
		op.Path, op.OperationID, op.Summary, op.Description,
	}
	for _, f := range fields {
		if strings.Contains(strings.ToLower(f), queryLow) {
			return true
		}
	}
	for _, t := range op.Tags {
		if strings.Contains(strings.ToLower(t), queryLow) {
			return true
		}
	}
	return false
}

// sortedKeys returns the keys of m in sorted order for deterministic iteration.
func sortedKeys(m map[string]*loader.Spec) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	// inline sort to avoid importing sort in every caller
	for i := 1; i < len(keys); i++ {
		for j := i; j > 0 && keys[j] < keys[j-1]; j-- {
			keys[j], keys[j-1] = keys[j-1], keys[j]
		}
	}
	return keys
}
