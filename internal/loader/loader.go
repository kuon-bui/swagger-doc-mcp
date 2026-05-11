package loader

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/getkin/kin-openapi/openapi2"
	"github.com/getkin/kin-openapi/openapi2conv"
	"github.com/getkin/kin-openapi/openapi3"
	"gopkg.in/yaml.v3"
)

// Loader holds a lazily-parsed and cached normalised OpenAPI spec.
// It is safe for concurrent use.
type Loader struct {
	mu   sync.RWMutex
	path string
	spec *Spec
}

// New creates a Loader for the OpenAPI spec at path.
// The spec is not parsed until the first call to Spec or Load.
func New(path string) *Loader {
	return &Loader{path: path}
}

// Load parses the spec file and replaces the cached result.
// It is safe to call concurrently with Spec.
func (l *Loader) Load() error {
	spec, err := parseFile(l.path)
	if err != nil {
		return fmt.Errorf("loader: %w", err)
	}
	l.mu.Lock()
	l.spec = spec
	l.mu.Unlock()
	return nil
}

// Spec returns the cached spec, loading it on first access.
func (l *Loader) Spec() (*Spec, error) {
	l.mu.RLock()
	cached := l.spec
	l.mu.RUnlock()

	if cached != nil {
		return cached, nil
	}

	if err := l.Load(); err != nil {
		return nil, err
	}

	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.spec, nil
}

// parseFile reads the file at path, detects the spec version, and returns a
// normalised Spec.
func parseFile(path string) (*Spec, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading file: %w", err)
	}

	version, err := detectVersion(data)
	if err != nil {
		return nil, err
	}

	var doc *openapi3.T
	if version == 2 {
		doc, err = loadV2(data)
	} else {
		doc, err = loadV3(path)
	}
	if err != nil {
		return nil, err
	}

	return normalize(doc), nil
}

// detectVersion inspects the raw spec bytes and returns 2 for OpenAPI 2.x or 3
// for OpenAPI 3.x.
func detectVersion(data []byte) (int, error) {
	var raw struct {
		Swagger string `json:"swagger" yaml:"swagger"`
		OpenAPI string `json:"openapi" yaml:"openapi"`
	}
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return 0, fmt.Errorf("detecting spec version: %w", err)
	}
	if strings.HasPrefix(raw.Swagger, "2") {
		return 2, nil
	}
	if strings.HasPrefix(raw.OpenAPI, "3") {
		return 3, nil
	}
	return 0, fmt.Errorf("unrecognised spec version (swagger=%q openapi=%q)", raw.Swagger, raw.OpenAPI)
}

// loadV2 parses an OpenAPI 2 (Swagger) spec and converts it to an openapi3.T.
func loadV2(data []byte) (*openapi3.T, error) {
	// openapi2.T uses json tags; convert YAML to JSON for reliable parsing.
	var raw any
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parsing OpenAPI 2 YAML: %w", err)
	}
	jsonData, err := json.Marshal(raw)
	if err != nil {
		return nil, fmt.Errorf("re-encoding OpenAPI 2 as JSON: %w", err)
	}

	var v2doc openapi2.T
	if err := json.Unmarshal(jsonData, &v2doc); err != nil {
		return nil, fmt.Errorf("parsing OpenAPI 2 spec: %w", err)
	}

	doc, err := openapi2conv.ToV3(&v2doc)
	if err != nil {
		return nil, fmt.Errorf("converting OpenAPI 2 to 3: %w", err)
	}
	return doc, nil
}

// loadV3 parses an OpenAPI 3 spec from the file at path.
func loadV3(path string) (*openapi3.T, error) {
	l := openapi3.NewLoader()
	l.IsExternalRefsAllowed = true

	doc, err := l.LoadFromFile(path)
	if err != nil {
		return nil, fmt.Errorf("parsing OpenAPI 3 spec: %w", err)
	}
	return doc, nil
}
