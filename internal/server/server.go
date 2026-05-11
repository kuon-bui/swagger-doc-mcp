// Package server implements the MCP server for swagger-mcp.
// It registers all MCP tools and wires them to the cached loader spec.
package server

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	mcpserver "github.com/mark3labs/mcp-go/server"

	"github.com/kuon/swagger-mcp/internal/loader"
)

// Server holds the MCP server and the spec loader.
type Server struct {
	registry *loader.Registry
	mcp      *mcpserver.MCPServer
	handlers map[string]mcpserver.ToolHandlerFunc
	log      *slog.Logger
}

// New creates a Server wired to the given registry and registers all MCP tools.
func New(reg *loader.Registry) *Server {
	s := &Server{
		registry: reg,
		mcp:      mcpserver.NewMCPServer("swagger-mcp", "1.0.0"),
		handlers: make(map[string]mcpserver.ToolHandlerFunc),
		log:      slog.New(slog.NewTextHandler(os.Stderr, nil)),
	}

	s.register(mcp.NewTool("list_specs",
		mcp.WithDescription("List all loaded API specs with their name, title, and version."),
	), s.handleListSpecs)

	s.register(mcp.NewTool("list_tags",
		mcp.WithDescription("List all tags defined in the API spec(s)."),
		mcp.WithString("spec",
			mcp.Description("Spec name (from list_specs) to restrict to a single backend. Omit to query all."),
		),
	), s.handleListTags)

	s.register(mcp.NewTool("list_paths",
		mcp.WithDescription("List all operation paths and HTTP methods in the API spec(s)."),
		mcp.WithString("spec",
			mcp.Description("Spec name (from list_specs) to restrict to a single backend. Omit to query all."),
		),
	), s.handleListPaths)

	s.register(mcp.NewTool("list_schemas",
		mcp.WithDescription("List all named component schemas in the API spec(s)."),
		mcp.WithString("spec",
			mcp.Description("Spec name (from list_specs) to restrict to a single backend. Omit to query all."),
		),
	), s.handleListSchemas)

	s.register(mcp.NewTool("get_operation",
		mcp.WithDescription("Get full details for a single API operation by HTTP method and path."),
		mcp.WithString("method",
			mcp.Required(),
			mcp.Description("HTTP method, e.g. GET, POST, PUT, DELETE (case-insensitive)."),
		),
		mcp.WithString("path",
			mcp.Required(),
			mcp.Description("API path, e.g. /pets or /pets/{id}."),
		),
		mcp.WithString("spec",
			mcp.Description("Spec name (from list_specs) to restrict to a single backend. Omit to search all."),
		),
	), s.handleGetOperation)

	s.register(mcp.NewTool("search_paths",
		mcp.WithDescription("Search operations by tag, HTTP method, or path substring. All filters are optional and combined with AND logic."),
		mcp.WithString("tag",
			mcp.Description("Filter by tag name (exact match, case-insensitive)."),
		),
		mcp.WithString("method",
			mcp.Description("Filter by HTTP method, e.g. GET (case-insensitive)."),
		),
		mcp.WithString("query",
			mcp.Description("Substring to match against path, summary, description, or operationId."),
		),
		mcp.WithString("spec",
			mcp.Description("Spec name (from list_specs) to restrict to a single backend. Omit to search all."),
		),
	), s.handleSearchPaths)

	s.register(mcp.NewTool("get_schema",
		mcp.WithDescription("Get a named schema from the API spec components, with $ref values resolved inline."),
		mcp.WithString("name",
			mcp.Required(),
			mcp.Description("Schema name as it appears in components/schemas, e.g. Pet."),
		),
		mcp.WithString("spec",
			mcp.Description("Spec name (from list_specs) to restrict to a single backend. Omit to search all."),
		),
	), s.handleGetSchema)

	return s
}

// register adds a tool to both the MCP server and the internal dispatch map.
// The handler is wrapped to emit a structured log line on every call.
func (s *Server) register(tool mcp.Tool, h mcpserver.ToolHandlerFunc) {
	name := tool.Name
	wrapped := func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		start := time.Now()
		s.log.Info("tool call", "tool", name, "args", req.GetArguments())
		result, err := h(ctx, req)
		dur := time.Since(start)
		if err != nil {
			s.log.Error("tool error", "tool", name, "error", err, "duration", dur)
		} else {
			s.log.Info("tool ok", "tool", name, "duration", dur)
		}
		return result, err
	}
	s.mcp.AddTool(tool, wrapped)
	s.handlers[name] = wrapped
}

// CallTool dispatches a tool call to the registered handler by name.
// It is intended for use in tests.
func (s *Server) CallTool(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	h, ok := s.handlers[req.Params.Name]
	if !ok {
		return nil, fmt.Errorf("unknown tool: %q", req.Params.Name)
	}
	return h(ctx, req)
}

// Serve starts the MCP server over stdio and blocks until it exits.
func (s *Server) Serve() error {
	return mcpserver.ServeStdio(s.mcp)
}

// ServeStreamableHTTP starts the MCP server over Streamable HTTP transport and
// listens on the given address (e.g. ":8080").  This allows remote MCP clients
// to connect via HTTP POST /mcp.
func (s *Server) ServeStreamableHTTP(addr string) error {
	hs := mcpserver.NewStreamableHTTPServer(s.mcp)
	return hs.Start(addr)
}
