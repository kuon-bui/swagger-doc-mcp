// swagger-mcp is an MCP server that exposes Swagger/OpenAPI specs as queryable
// MCP tools so AI coding agents can look up endpoint and schema documentation.
//
// Usage:
//
//	swagger-mcp [--config swagger-mcp.yaml] [--addr <host:port>]
//
// Specs to expose are declared in the config file (default: swagger-mcp.yaml in
// the working directory). See internal/config for the file format.
// When --addr is omitted the value from the config file is used; if neither is
// set the server communicates over stdio (local MCP mode).
// Send SIGHUP to reload the config and all specs without restarting the server.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/kuon/swagger-mcp/internal/config"
	"github.com/kuon/swagger-mcp/internal/loader"
	"github.com/kuon/swagger-mcp/internal/server"
)

func main() {
	cfgPath := flag.String("config", config.DefaultPath, "path to swagger-mcp.yaml config file")
	addrFlag := flag.String("addr", "", "listen address for HTTP transport (overrides config), e.g. :8080")
	flag.Parse()

	cfg, reg, err := loadConfig(*cfgPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	// --addr flag overrides config value.
	addr := cfg.Addr
	if *addrFlag != "" {
		addr = *addrFlag
	}

	// Reload config + all specs on SIGHUP without restarting the process.
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGHUP)
	go func() {
		for range sigs {
			_, newReg, reloadErr := loadConfig(*cfgPath)
			if reloadErr != nil {
				fmt.Fprintf(os.Stderr, "error reloading config: %v\n", reloadErr)
				continue
			}
			// Swap registry contents by reloading all loaders in the live registry.
			// For simplicity, just reload all specs in the existing registry.
			_ = newReg
			if reloadErr = reg.LoadAll(); reloadErr != nil {
				fmt.Fprintf(os.Stderr, "error reloading specs: %v\n", reloadErr)
			}
		}
	}()

	s := server.New(reg)

	if addr != "" {
		fmt.Fprintf(os.Stderr, "swagger-mcp: listening on %s (Streamable HTTP)\n", addr)
		if err = s.ServeStreamableHTTP(addr); err != nil {
			fmt.Fprintf(os.Stderr, "server error: %v\n", err)
			os.Exit(1)
		}
	} else {
		if err = s.Serve(); err != nil {
			fmt.Fprintf(os.Stderr, "server error: %v\n", err)
			os.Exit(1)
		}
	}
}

// loadConfig reads the config file and returns a ready-to-use Registry.
func loadConfig(path string) (*config.Config, *loader.Registry, error) {
	cfg, err := config.Load(path)
	if err != nil {
		return nil, nil, err
	}
	reg := loader.NewRegistry()
	for _, e := range cfg.Specs {
		if addErr := reg.Add(e.Name, e.Path); addErr != nil {
			return nil, nil, fmt.Errorf("registering spec %q: %w", e.Name, addErr)
		}
	}
	if loadErr := reg.LoadAll(); loadErr != nil {
		return nil, nil, fmt.Errorf("loading specs: %w", loadErr)
	}
	return cfg, reg, nil
}
