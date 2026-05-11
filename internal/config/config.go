// Package config loads the swagger-mcp configuration file.
//
// The default config file is swagger-mcp.yaml in the current working directory.
// An alternative path can be supplied via the --config flag in main.
//
// Example config file:
//
//	addr: ":8888"
//	specs:
//	  - name: main
//	    path: ./swagger.json
//	  - name: users
//	    path: ./users-api.yaml
package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// DefaultPath is the config file name looked up in the working directory.
const DefaultPath = "swagger-mcp.yaml"

// Config holds the top-level server configuration.
type Config struct {
	// Addr is the optional HTTP listen address (e.g. ":8080").
	// Leave empty for stdio (local MCP) mode.
	Addr string `yaml:"addr"`

	// Specs lists the OpenAPI/Swagger spec files to expose.
	Specs []SpecEntry `yaml:"specs"`
}

// SpecEntry maps a friendly name to a spec file path.
type SpecEntry struct {
	Name string `yaml:"name"`
	Path string `yaml:"path"`
}

// Load reads and parses the config file at path.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config %q: %w", path, err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config %q: %w", path, err)
	}
	if len(cfg.Specs) == 0 {
		return nil, fmt.Errorf("config %q: no specs defined under \"specs:\"", path)
	}
	for i, e := range cfg.Specs {
		if e.Path == "" {
			return nil, fmt.Errorf("config %q: spec[%d] missing \"path\"", path, i)
		}
		if e.Name == "" {
			return nil, fmt.Errorf("config %q: spec[%d] missing \"name\"", path, i)
		}
	}
	return &cfg, nil
}
